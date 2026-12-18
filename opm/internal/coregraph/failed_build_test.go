package coregraph_test

import (
	"context"
	"path/filepath"
	"testing"

	"cuelang.org/go/cue/build"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/coregraph"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
)

// failedPlatformInstance writes a platform module on core 1 that registers
// the core 2 copy of a fixture catalog, which carries a field that the
// platform's #Catalog refuses, and loads its package. It returns the loaded
// instance, whose build fails, and the module path of the platform module.
func failedPlatformInstance(t *testing.T, name string) (*build.Instance, string) {
	t.Helper()
	from := registrytest.Coordinate{Path: fixturePrefix + "/cat", Version: catOnCore1}
	tree := registrytest.MisfitCatalogTree(t, filepath.Join(schematest.LibraryRoot(t), "testdata", "render", "registry"), from)
	mapping := registrytest.NewRegistryFromDirWithCoreTwoCopy(t, tree, fixturePrefix, from,
		registrytest.Coordinate{Path: fixturePrefix + "/cat", Version: catOnCore2})
	ctx := context.Background()

	src, err := platformmodule.NewRegistry(platformmodule.RegistryConfig{Registry: mapping})
	require.NoError(t, err)
	entries := []platformmodule.Entry{{Path: fixtureCat, Version: catOnCore2, Enable: true}}
	deps, err := platformmodule.Closure(ctx, src, platformmodule.Roots(entries))
	require.NoError(t, err)
	modulePath := "opmodel.dev/platforms/" + name + "@v0"
	files, err := platformmodule.Generate(platformmodule.Input{
		Name: name, Type: "kubernetes", ModulePath: modulePath, Entries: entries, Deps: deps,
	})
	require.NoError(t, err)
	platDir := filepath.Join(t.TempDir(), "platform")
	require.NoError(t, files.WriteTo(platDir))

	insts := load.Instances([]string{"."}, &load.Config{Dir: platDir})
	require.Len(t, insts, 1)
	require.NoError(t, insts[0].Err, "the platform package loads")
	buildErr := cuecontext.New().BuildInstance(insts[0]).Err()
	require.Error(t, buildErr, "the platform package does not build")
	require.Contains(t, buildErr.Error(), "field not allowed", "the platform's #Catalog refuses the field of the catalog")
	return insts[0], modulePath
}

func TestInstanceImports_PlatformPackageThatDoesNotBuild(t *testing.T) {
	// Scenario: A platform package that does not build
	// Fails when: the read gives no answer for the loaded instance of a package whose build failed, or gives another core than opmodel.dev/core@v1 for the platform module or opmodel.dev/core@v2 for the catalog module.
	inst, modulePath := failedPlatformInstance(t, "misfit")

	root, byModule, ok := coregraph.InstanceImports(inst)

	require.True(t, ok, "the loaded instance of a failed build carries its load graph")
	assert.Equal(t, modulePath, root, "the root is the module path of the platform module")
	assert.Equal(t, []string{"opmodel.dev/core@v1"}, byModule[modulePath], "the platform module imports core 1")
	assert.Equal(t, []string{"opmodel.dev/core@v2"}, byModule[fixtureCat], "the catalog module imports core 2")
}
