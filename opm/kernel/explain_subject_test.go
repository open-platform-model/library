package kernel_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/mod/modconfig"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/kernel"
)

// Every acquire verb whose fetch fails names the module that failed: the one
// it was asked for, or the dependency the fetch was made for.
func TestExplain_EveryAcquireVerbNamesTheModule(t *testing.T) {
	base := registrytest.UniquePath(t, "modules")
	dep, modPath, catPath := base+"/dep", base+"/app", base+"/cat"
	served := registrytest.NewModuleRegistry(t,
		[]registrytest.ModuleFixture{
			{Path: dep, Version: "0.0.1", File: registrytest.BuildModuleFile("dep", "dep", dep+"@v0", "")},
			{
				Path: modPath, Version: "0.0.1", Deps: map[string]string{dep + "@v0": "0.0.1"},
				File: registrytest.BuildModuleFile("app", "app", modPath+"@v0", dep+"@v0"),
			},
		},
		[]registrytest.CatalogFixture{{
			Path: catPath, Version: "0.1.0", Deps: map[string]string{dep + "@v0": "0.0.1"},
			Body: registrytest.BuildCatalog(catPath, "0.1.0"),
		}})
	var host string
	for _, m := range strings.Split(served, ",") {
		if h, ok := strings.CutPrefix(m, "test.example="); ok {
			host = strings.TrimSuffix(h, "+insecure")
		}
	}
	target, err := url.Parse("http://" + host)
	require.NoError(t, err)
	proxy := httputil.NewSingleHostReverseProxy(target)
	// The registry serves every module but the dependency.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/dep/") {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	ctx := context.Background()
	k := kernel.New(kernel.WithRegistry(strings.Replace(served, host, strings.TrimPrefix(srv.URL, "http://"), 1)))

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "cue.mod", "module.cue"),
		"module: \"fetch.example/app@v0\"\nlanguage: version: \"v0.17.0\"\ndeps: \""+dep+"@v0\": v: \"v0.0.1\"\n")
	writeFile(t, filepath.Join(dir, "app.cue"), "package app\n\nimport d \""+dep+"@v0:dep\"\n\nx: d.kind\n")
	values := mustSource(t, k, "/values/a.cue", "a: 1")

	want := "the registry limits the number of requests, so " + dep + "@v0.0.1 could not be fetched: try again later"
	for verb, call := range map[string]func() error{
		"module from registry": func() error {
			_, err := k.AcquireModuleFromRegistry(ctx, modPath+"@v0", "0.0.1")
			return err
		},
		"catalog from registry": func() error {
			_, err := k.AcquireCatalogFromRegistry(ctx, catPath+"@v0", "0.1.0")
			return err
		},
		"module from a directory":   func() error { _, err := k.AcquireModuleFromDir(ctx, dir); return err },
		"catalog from a directory":  func() error { _, err := k.AcquireCatalogFromDir(ctx, dir); return err },
		"platform from a directory": func() error { _, err := k.AcquirePlatformFromDir(ctx, dir); return err },
		"instance from a directory": func() error { _, err := k.AcquireInstanceFromDir(ctx, dir); return err },
		"instance with values":      func() error { _, err := k.AcquireInstanceFromDir(ctx, dir, values); return err },
	} {
		freshCache(t)
		err := call()
		require.Error(t, err, verb)
		assert.Equal(t, want, oerrors.Explain(err).String(), "%s: %v", verb, err)
	}
}

// The closure of a platform module names the dependency it could not read.
func TestExplain_ClosureNamesTheModule(t *testing.T) {
	dep := registrytest.UniquePath(t, "modules") + "/dep"
	reg, err := modconfig.NewRegistry(&modconfig.Config{Env: []string{
		"CUE_REGISTRY=" + registrytest.NewStatusRegistry(t, http.StatusTooManyRequests),
		"CUE_CACHE_DIR=" + schematest.IsolatedCacheDir(t),
	}})
	require.NoError(t, err)
	_, err = platformmodule.Closure(context.Background(), reg, []platformmodule.Dep{{Path: dep + "@v0", Version: "v0.0.1"}})
	require.Error(t, err)
	assert.Equal(t,
		"the registry limits the number of requests, so "+dep+"@v0.0.1 could not be fetched: try again later",
		oerrors.Explain(err).String())
}
