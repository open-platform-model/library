package registrytest_test

import (
	"context"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"cuelang.org/go/mod/modconfig"
	"cuelang.org/go/mod/modfile"
	"cuelang.org/go/mod/module"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/schema"
)

// TestDefaultCoreVersion_IsTheDefaultSchemaRelease pins the schema-dispatch
// scenario "Served fixtures pin the default release": every render fixture
// under testdata/render declares the release schema.DefaultSchemaModule pins
// (registrytest.DefaultCoreVersion is derived from it) in its cue.mod, under
// the key of core major 1. Those
// trees are pinned as text, so a default move re-pins them by hand or by the
// cascade, and this walk is the guard on that re-pin. A fixture pinning
// another core would be served against a default kernel that was never
// verified on it; the platformmodule build canary catches only the default
// running ahead of the fixtures, so the reverse drift is asserted here.
func TestDefaultCoreVersion_IsTheDefaultSchemaRelease(t *testing.T) {
	root := filepath.Join(schematest.LibraryRoot(t), "testdata", "render")
	coreDep := regexp.MustCompile(`(?s)"opmodel\.dev/core@v1":\s*\{\s*v:\s*"([^"]+)"`)
	var seen int
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != "module.cue" || filepath.Base(filepath.Dir(path)) != "cue.mod" {
			return nil
		}
		seen++
		src, err := os.ReadFile(path)
		require.NoError(t, err)
		m := coreDep.FindSubmatch(src)
		require.NotNil(t, m, "%s declares no opmodel.dev/core@v1 dependency", path)
		rel, _ := filepath.Rel(root, path)
		assert.Equal(t, schema.DefaultSchemaVersion(), string(m[1]),
			"testdata/render/%s pins a core release the default kernel was not verified against", rel)
		return nil
	})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, seen, 13, "the render fixture set carries at least thirteen cue.mod files")
}

// TestNewStatusRegistry_AnswersEveryRequestWithItsStatus pins the helper the
// fetch-classification tests drive: every path gets the status, with an OCI
// error code where the status has one.
func TestNewStatusRegistry_AnswersEveryRequestWithItsStatus(t *testing.T) {
	for status, code := range map[int]string{401: "UNAUTHORIZED", 403: "DENIED", 404: "NAME_UNKNOWN", 429: "TOOMANYREQUESTS", 503: ""} {
		reg := registrytest.NewStatusRegistry(t, status)
		require.True(t, strings.HasSuffix(reg, "+insecure"), "the mapping is insecure: %s", reg)
		resp, err := http.Get("http://" + strings.TrimSuffix(reg, "+insecure") + "/v2/any/manifests/v0.0.1")
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, resp.Body.Close())
		require.NoError(t, err)
		assert.Equal(t, status, resp.StatusCode)
		if code == "" {
			assert.Empty(t, body, "a %d carries no OCI error body", status)
		} else {
			assert.Contains(t, string(body), `"code":"`+code+`"`)
		}
	}
}

// TestNewRegistryFromDirWithCoreTwoCopy_ServesTheCopyOnCoreTwo pins the helper
// the core-major tests serve their catalogs through: the committed catalog
// stays on core 1, and the copy, at the path and version the test names, has
// opmodel.dev/core@v2 in its module file and in its import (and no core 1).
func TestNewRegistryFromDirWithCoreTwoCopy_ServesTheCopyOnCoreTwo(t *testing.T) {
	const prefix = "testing.opmodel.dev/library-render"
	from := registrytest.Coordinate{Path: prefix + "/cat", Version: "0.1.0"}
	cases := map[string]registrytest.Coordinate{
		"same path, new version": {Path: prefix + "/cat", Version: "0.3.0"},
		"new path":               {Path: prefix + "/catv2", Version: "0.1.0"},
	}
	for name, to := range cases {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(schematest.LibraryRoot(t), "testdata", "render", "registry")
			mapping := registrytest.NewRegistryFromDirWithCoreTwoCopy(t, dir, prefix, from, to)

			reg, err := modconfig.NewRegistry(&modconfig.Config{CUERegistry: mapping, Env: os.Environ()})
			require.NoError(t, err)
			ctx := context.Background()
			fetch := func(c registrytest.Coordinate) (*modfile.File, string) {
				mv := module.MustNewVersion(c.Path+"@v"+strings.SplitN(c.Version, ".", 2)[0], "v"+c.Version)
				loc, err := reg.Fetch(ctx, mv)
				require.NoErrorf(t, err, "fetching %s", mv)
				modSrc, err := fs.ReadFile(loc.FS, filepath.ToSlash(filepath.Join(loc.Dir, "cue.mod", "module.cue")))
				require.NoError(t, err)
				mf, err := modfile.Parse(modSrc, "module.cue")
				require.NoError(t, err)
				catSrc, err := fs.ReadFile(loc.FS, filepath.ToSlash(filepath.Join(loc.Dir, "catalog.cue")))
				require.NoError(t, err)
				return mf, string(catSrc)
			}

			origMod, origCat := fetch(from)
			assert.Contains(t, origMod.Deps, "opmodel.dev/core@v1", "the committed catalog stays on core 1")
			assert.NotContains(t, origMod.Deps, "opmodel.dev/core@v2")
			assert.Contains(t, origCat, `"opmodel.dev/core@v1"`)

			copyMod, copyCat := fetch(to)
			require.Contains(t, copyMod.Deps, "opmodel.dev/core@v2", "the copy pins core 2 in its module file")
			assert.True(t, strings.HasPrefix(copyMod.Deps["opmodel.dev/core@v2"].Version, "v2."),
				"the core 2 pin is a v2 release, got %q", copyMod.Deps["opmodel.dev/core@v2"].Version)
			assert.NotContains(t, copyMod.Deps, "opmodel.dev/core@v1", "the copy keeps no core 1 pin")
			assert.Contains(t, copyCat, `"opmodel.dev/core@v2"`, "the copy imports core 2")
			assert.NotContains(t, copyCat, "opmodel.dev/core@v1", "the copy imports no core 1")
			assert.Equal(t, to.Path+"@v0", copyMod.QualifiedModule(), "the copy declares the path the test named")
		})
	}
}

// TestUnreachableRegistry_RefusesTheConnection pins that the returned address
// refuses a connection rather than answering.
func TestUnreachableRegistry_RefusesTheConnection(t *testing.T) {
	reg := registrytest.UnreachableRegistry(t)
	require.True(t, strings.HasSuffix(reg, "+insecure"))
	_, err := net.Dial("tcp", strings.TrimSuffix(reg, "+insecure"))
	require.Error(t, err, "nothing listens on the reserved port")
}
