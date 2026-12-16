package coregraph_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/coregraph"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/kernel"
)

const (
	// The spelling fixture catalogs, served from testdata/render/registry_spellings
	// at the repo root, a tree of their own that the release cascade re-pins
	// with the other render trees:
	// catq writes its core import as "opmodel.dev/core@v1:core". A catalog
	// that writes core with no major does not load as a dependency on CUE
	// 0.17.1 ("no dependency found for package"), so the no-major spelling is
	// covered in the platform module only.
	fixtureCatQ = fixturePrefix + "/catq@v0"

	// platformCoreImport is the import line the generated platform module
	// carries for core.
	platformCoreImport = `core "opmodel.dev/core@v1"`
)

// spellingPlatform writes a platform module for the catalogs at entries into
// a folder of the test, lets the platform module spell its core import as
// coreSpelling (the generated "opmodel.dev/core@v1" when it is empty), and
// returns the package value the kernel's loader builds from it with the
// module path of the platform. The module file keeps its generated form: a
// spelling with no major resolves without a default marker, because the
// module file pins one major of core. The in-process registry serves the tree
// under registryDir.
func spellingPlatform(t *testing.T, registryDir, name, coreSpelling string, entries ...platformmodule.Entry) (value cue.Value, modulePath string) {
	t.Helper()
	mapping := registrytest.NewRegistryFromDir(t, registryDir, fixturePrefix)
	ctx := context.Background()

	src, err := platformmodule.NewRegistry(platformmodule.RegistryConfig{Registry: mapping})
	require.NoError(t, err)
	deps, err := platformmodule.Closure(ctx, src, platformmodule.Roots(entries))
	require.NoError(t, err)
	modulePath = "opmodel.dev/platforms/" + name + "@v0"
	files, err := platformmodule.Generate(platformmodule.Input{
		Name: name, Type: "kubernetes", ModulePath: modulePath, Entries: entries, Deps: deps,
	})
	require.NoError(t, err)
	platDir := filepath.Join(t.TempDir(), "platform")
	require.NoError(t, files.WriteTo(platDir))

	if coreSpelling != "" {
		platFile := filepath.Join(platDir, platformmodule.PlatformFileName)
		data, err := os.ReadFile(platFile)
		require.NoError(t, err)
		require.Contains(t, string(data), platformCoreImport, "the generated platform file imports core in the known form")
		spelled := strings.Replace(string(data), platformCoreImport, `core "`+coreSpelling+`"`, 1)
		require.NoError(t, os.WriteFile(platFile, []byte(spelled), 0o644))
	}

	plat, err := kernel.New(kernel.WithRegistry(mapping)).AcquirePlatformFromDir(ctx, platDir)
	require.NoError(t, err, "the kernel's loader builds the platform package")
	return plat.Package, modulePath
}

func spellingRegistryDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(schematest.LibraryRoot(t), "testdata", "render", "registry_spellings")
}

// TestImports_TheSpellingOfACoreImportDoesNotChangeTheRead pins the scenario
// "The spelling of a core import does not change the read": a module that
// imports core 1 as "opmodel.dev/core@v1:core", "opmodel.dev/core@v1",
// "opmodel.dev/core:core" or "opmodel.dev/core" gives exactly
// opmodel.dev/core@v1 whichever spelling it writes.
func TestImports_TheSpellingOfACoreImportDoesNotChangeTheRead(t *testing.T) {
	// The "major, no qualifier" case is a guard: the read already gives the
	// resolved form for it and keeps doing so.
	cases := []struct {
		name     string
		spelling string
	}{
		{"major and qualifier", "opmodel.dev/core@v1:core"},
		{"major, no qualifier", "opmodel.dev/core@v1"},
		{"no major, qualifier", "opmodel.dev/core:core"},
		{"no major, no qualifier", "opmodel.dev/core"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join(schematest.LibraryRoot(t), "testdata", "render", "registry")
			entries := []platformmodule.Entry{{Path: fixtureCat, Version: catOnCore1, Enable: true}}
			pkg, modulePath := spellingPlatform(t, dir, "spelled", c.spelling, entries...)

			root, byModule, ok := coregraph.Imports(pkg)

			requireLoadGraph(t, schematest.CueRelease(t), root, byModule, ok)
			assert.Equal(t, modulePath, root, "the root is the module path of the platform module")
			assert.Equal(t, []string{"opmodel.dev/core@v1"}, byModule[modulePath],
				"the platform module writes %q and the read gives the resolved core module", c.spelling)
		})
	}
}

// TestImports_ACatalogSpellingCoreAnotherWayGivesTheSamePath pins the same
// scenario across two modules: a platform module that writes
// "opmodel.dev/core@v1" and a catalog module that writes another spelling
// give the same core path, so a platform and a catalog on one core major do
// not look like a mismatch.
func TestImports_ACatalogSpellingCoreAnotherWayGivesTheSamePath(t *testing.T) {
	entries := []platformmodule.Entry{{Path: fixtureCatQ, Version: "0.1.0", Enable: true}}
	pkg, modulePath := spellingPlatform(t, spellingRegistryDir(t), "two", "", entries...)

	root, byModule, ok := coregraph.Imports(pkg)

	requireLoadGraph(t, schematest.CueRelease(t), root, byModule, ok)
	assert.Equal(t, modulePath, root, "the root is the module path of the platform module")
	assert.Equal(t, []string{"opmodel.dev/core@v1"}, byModule[modulePath], "the platform module imports core 1")
	assert.Equal(t, []string{"opmodel.dev/core@v1"}, byModule[fixtureCatQ], "the catalog module gives the same core path")
}
