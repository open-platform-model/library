package kernel_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/kernel"
)

// failingRegistry answers one request the way kind names.
func failingRegistry(kind string, done <-chan struct{}, w http.ResponseWriter, r *http.Request) {
	answer := func(status int, code, message string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = fmt.Fprintf(w, `{"errors":[{"code":%q,"message":%q}]}`, code, message)
	}
	switch kind {
	case "400":
		w.WriteHeader(400)
	case "401":
		answer(401, "UNAUTHORIZED", "no")
	case "403":
		answer(403, "DENIED", "denied")
	case "403 with a rate limit text":
		answer(403, "DENIED", "You have exceeded a secondary rate limit")
	case "404":
		answer(404, "NAME_UNKNOWN", "unknown")
	case "429":
		answer(429, "TOOMANYREQUESTS", "slow down")
	case "500":
		w.WriteHeader(500)
	case "503":
		w.WriteHeader(503)
	case "cut connection":
		if conn, _, err := w.(http.Hijacker).Hijack(); err == nil {
			_ = conn.Close()
		}
	case "silent":
		select {
		case <-r.Context().Done():
		case <-done:
		}
	case "cut answer":
		// The registry sends the start of a longer answer and hangs up.
		w.Header().Set("Content-Type", "application/vnd.oci.image.manifest.v1+json")
		w.Header().Set("Content-Length", "400")
		w.WriteHeader(200)
		_, _ = fmt.Fprint(w, `{"schemaVersion":2,`)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		panic(http.ErrAbortHandler)
	case "web page":
		// A login page of a proxy or a captive portal.
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprint(w, "<html>log in to the wifi</html>")
	case "damaged":
		w.Header().Set("Content-Type", "application/vnd.oci.image.manifest.v1+json")
		_, _ = fmt.Fprint(w, "garbage")
	}
}

// Every way a registry can fail gives one sentence that follows the failure,
// for a module fetched by itself, a dependency and an import of a values file,
// and whether the first request fails or a later one. Only an absent module is
// called absent, and no failure reads as a package that cannot be found.
func TestExplain_RegistryFailures(t *testing.T) {
	path := registrytest.UniquePath(t, "modules") + "/dep"
	served := registrytest.NewModuleRegistry(t, []registrytest.ModuleFixture{{
		Path: path, Version: "0.0.1", File: registrytest.BuildModuleFile("dep", "dep", path+"@v0", ""),
	}}, nil)
	var host string
	for _, m := range strings.Split(served, ",") {
		if h, ok := strings.CutPrefix(m, "test.example="); ok {
			host = strings.TrimSuffix(h, "+insecure")
		}
	}
	target, err := url.Parse("http://" + host)
	require.NoError(t, err)
	proxy := httputil.NewSingleHostReverseProxy(target)

	transport := http.DefaultTransport
	short := transport.(*http.Transport).Clone()
	short.ResponseHeaderTimeout = 300 * time.Millisecond
	http.DefaultTransport = short
	t.Cleanup(func() { http.DefaultTransport = transport })

	what := path + "@v0.0.1"
	var (
		limited = "the registry limits the number of requests, so " + what + " could not be fetched: try again later"
		refused = "the registry refused access to " + what
		absent  = what + " is not in the registry"
		either  = absent + ", or access to it is refused"
		silent  = "the registry did not answer for " + what + " (timed out)"
		closed  = "the registry did not answer for " + what + " (the connection was closed)"
		damaged = "the registry sent a damaged answer for " + what + ": try again later"
		page    = "the registry sent a web page instead of " + what + ": check the registry address and the network, then try again"
	)
	failed := func(status int) string {
		return fmt.Sprintf("the registry failed to serve %s (status %d): try again later", what, status)
	}

	invalid := what + " could not be fetched from the registry (status 400)"

	for _, tc := range []struct {
		kind string
		// first is for a failed first request, later for a failed download
		// after the registry answered.
		first, later string
	}{
		{"400", invalid, invalid},
		{"401", refused, refused},
		// CUE reports a refused or absent tag lookup alike, with no status
		// and no text of the answer.
		{"403", either, refused},
		{"403 with a rate limit text", either, limited},
		{"404", either, absent},
		{"429", limited, limited},
		{"500", failed(500), failed(500)},
		{"503", failed(503), failed(503)},
		{"cut connection", closed, closed},
		{"silent", silent, silent},
		{"damaged", damaged, damaged},
		{"cut answer", closed, closed},
		{"web page", page, damaged},
	} {
		for _, stage := range []string{"first", "later"} {
			t.Run(tc.kind+", "+stage+" request", func(t *testing.T) {
				done := make(chan struct{})
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if stage == "first" || strings.Contains(r.URL.Path, "/blobs/") {
						failingRegistry(tc.kind, done, w, r)
						return
					}
					proxy.ServeHTTP(w, r)
				}))
				t.Cleanup(func() { close(done); srv.CloseClientConnections(); srv.Close() })
				want := tc.first
				if stage == "later" {
					want = tc.later
				}
				assertRegistryVerbs(t, "test.example="+strings.TrimPrefix(srv.URL, "http://")+"+insecure", path, want)
			})
		}
	}
}

// assertRegistryVerbs fetches path at v0.0.1 as a module, as a dependency and
// as an import of a values file, and checks the one sentence of each.
func assertRegistryVerbs(t *testing.T, registry, path, want string) {
	t.Helper()
	ctx := context.Background()
	k := kernel.New(kernel.WithRegistry(registry))

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "cue.mod", "module.cue"),
		"module: \"fetch.example/app@v0\"\nlanguage: version: \"v0.17.0\"\ndeps: \""+path+"@v0\": v: \"v0.0.1\"\n")
	writeFile(t, filepath.Join(dir, "app.cue"), "package app\n\nimport d \""+path+"@v0:dep\"\n\nkind: \"Module\"\nx: d.kind\n")
	values := filepath.Join(dir, "vals", "v.cue")
	writeFile(t, values, "package vals\n\nimport d \""+path+"@v0:dep\"\n\nvalues: x: d.kind\n")

	for name, verb := range map[string]func() error{
		"module": func() error {
			_, err := k.AcquireModuleFromRegistry(ctx, path+"@v0", "v0.0.1")
			return err
		},
		"dependency": func() error {
			_, err := k.AcquireModuleFromDir(ctx, dir)
			return err
		},
		"values import": func() error {
			src, err := k.LoadSourceFromFile(values)
			if err != nil {
				return err
			}
			return k.ValidateConfigDetailed(cuecontext.New().CompileString("{x: string}"), []kernel.Source{src})
		},
	} {
		freshCache(t)
		err := verb()
		require.Error(t, err, name)
		got := oerrors.Explain(err).Findings
		require.Len(t, got, 1, "%s: %v", name, err)
		assert.Equal(t, oerrors.FindingRegistry, got[0].Kind, name)
		assert.Equal(t, want, got[0].Message, "%s: %v", name, err)
	}
}

// A certificate that is not trusted is said to be that, for every way a fetch
// can be asked for.
func TestExplain_UntrustedCertificate(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	path := registrytest.UniquePath(t, "modules") + "/dep"
	assertRegistryVerbs(t, "test.example="+strings.TrimPrefix(srv.URL, "https://")+"+secure", path,
		"the certificate of the registry is not trusted, so "+path+"@v0.0.1 could not be fetched (x509: certificate signed by unknown authority)")
}

// A module that another dependency of the build fails to give is named as the
// registry's failure, and never as an import path that is wrong: CUE reports
// every failure of the module graph at the import it met first.
func TestExplain_RegistryFailureInTheModuleGraph(t *testing.T) {
	base := registrytest.UniquePath(t, "modules")
	good, bad := base+"/good", base+"/bad"
	served := registrytest.NewModuleRegistry(t, []registrytest.ModuleFixture{
		{Path: good, Version: "0.0.1", File: registrytest.BuildModuleFile("good", "good", good+"@v0", "")},
		{Path: bad, Version: "0.0.1", File: registrytest.BuildModuleFile("bad", "bad", bad+"@v0", "")},
	}, nil)
	var host string
	for _, m := range strings.Split(served, ",") {
		if h, ok := strings.CutPrefix(m, "test.example="); ok {
			host = strings.TrimSuffix(h, "+insecure")
		}
	}
	target, err := url.Parse("http://" + host)
	require.NoError(t, err)
	proxy := httputil.NewSingleHostReverseProxy(target)

	what := bad + "@v0.0.1"
	closed := "the registry did not answer for " + what + " (the connection was closed)"
	damaged := "the registry sent a damaged answer for " + what + ": try again later"
	page := "the registry sent a web page instead of " + what + ": check the registry address and the network, then try again"

	for _, tc := range []struct {
		kind, stage, want string
		transient         bool
	}{
		{"cut connection", "manifests", closed, true},
		{"cut connection", "blobs", closed, true},
		{"cut answer", "manifests", closed, true},
		{"cut answer", "blobs", closed, true},
		{"web page", "manifests", page, false},
		{"web page", "blobs", damaged, false},
		{"damaged", "manifests", damaged, false},
	} {
		t.Run(tc.kind+", "+tc.stage, func(t *testing.T) {
			done := make(chan struct{})
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, "/bad/"+tc.stage) {
					failingRegistry(tc.kind, done, w, r)
					return
				}
				proxy.ServeHTTP(w, r)
			}))
			t.Cleanup(func() { close(done); srv.CloseClientConnections(); srv.Close() })

			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "cue.mod", "module.cue"),
				"module: \"fetch.example/app@v0\"\nlanguage: version: \"v0.17.0\"\n"+
					"deps: {\""+good+"@v0\": v: \"v0.0.1\", \""+bad+"@v0\": v: \"v0.0.1\"}\n")
			writeFile(t, filepath.Join(dir, "app.cue"), "package app\n\nimport d \""+good+"@v0:good\"\n\nkind: \"Module\"\nx: d.kind\n")

			freshCache(t)
			k := kernel.New(kernel.WithRegistry("test.example=" + strings.TrimPrefix(srv.URL, "http://") + "+insecure"))
			_, err := k.AcquireModuleFromDir(context.Background(), dir)
			require.Error(t, err)
			got := oerrors.Explain(err).Findings
			require.Len(t, got, 1, "%v", err)
			assert.Equal(t, oerrors.FindingRegistry, got[0].Kind, "%v", err)
			assert.Equal(t, tc.want, got[0].Message, "%v", err)
			assert.Equal(t, tc.transient, errors.Is(err, oerrors.ErrTransient), "%v", err)
		})
	}
}
