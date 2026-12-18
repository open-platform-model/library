package kernel_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/kernel"
)

// The published catalog opmodel.dev/catalogs/opm@v4 at 4.8.0 is built on
// core 2. A platform on the core major of the kernel that pins it is written
// with the kernel's helper into a folder of the test; the catalog and both
// cores resolve from the public registry.
//
// The name keeps the prefix that `task cue:test:flow` selects. Skips under
// -short or when GHCR is unreachable; OPM_FLOW_TEST_FORCE=1 turns the skip
// into a hard failure.
func TestFlow_WebApp_OnOpmPlatform_PublishedCatalogOnCore2(t *testing.T) {
	// Scenario: The published catalog on core 2 is refused on a core 1 platform
	// Fails when: AcquirePlatformFromDir gives a platform for the core 1 platform that pins the published catalog 4.8.0, or an error with no *CoreMajorMismatchError, or one that does not name opmodel.dev/catalogs/opm@v4, the version 4.8.0 and opmodel.dev/core@v2.
	if testing.Short() {
		t.Skip("flow integration test pulls the catalog + core schema from GHCR; skipping under -short")
	}
	skipUnlessRegistry(t)

	const (
		catalog        = "opmodel.dev/catalogs/opm@v4"
		catalogVersion = "4.8.0"
		modulePath     = "opmodel.dev/platforms/flow-core-mismatch@v0"
	)
	registry := flowRegistry()
	t.Setenv("CUE_REGISTRY", registry)
	ctx := context.Background()

	entries := []platformmodule.Entry{{Path: catalog, Version: catalogVersion, Enable: true}}
	src, err := platformmodule.NewRegistry(platformmodule.RegistryConfig{Registry: registry})
	require.NoError(t, err)
	deps, err := platformmodule.Closure(ctx, src, platformmodule.Roots(entries))
	require.NoError(t, err, "resolving the published catalog %s at %s", catalog, catalogVersion)
	files, err := platformmodule.Generate(platformmodule.Input{
		Name: "flow-core-mismatch", Type: "kubernetes", ModulePath: modulePath,
		Entries: entries, Deps: deps,
	})
	require.NoError(t, err)
	platDir := filepath.Join(t.TempDir(), "platform")
	require.NoError(t, files.WriteTo(platDir))

	plat, err := kernel.New(kernel.WithRegistry(registry)).AcquirePlatformFromDir(ctx, platDir)

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err, "the platform that pins the published catalog on core 2 is refused")
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the acquire fails with the core major error")
	assert.Equal(t, modulePath, mm.Platform)
	assert.Equal(t, "opmodel.dev/core@v1", mm.KernelCore)
	require.Len(t, mm.Modules, 1, "only the catalog is on another core major")
	assert.Equal(t, catalog, mm.Modules[0].Module)
	assert.Equal(t, catalogVersion, mm.Modules[0].Version)
	assert.Equal(t, []string{"opmodel.dev/core@v2"}, mm.Modules[0].Cores)
}
