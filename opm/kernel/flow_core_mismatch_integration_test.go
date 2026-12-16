package kernel_test

import (
	"context"
	"path/filepath"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/kernel"
)

// flowCueVersion returns the running cuelang.org/go module version.
func flowCueVersion() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range bi.Deps {
			if dep.Path == "cuelang.org/go" {
				return dep.Version
			}
		}
	}
	return "(unknown version)"
}

// TestFlow_WebApp_OnOpmPlatform_PublishedCatalogOnCore2 pins the scenario "The
// published catalog on core 2 gives the mismatch error on a core 1 platform":
// the web_app fixture rendered against a platform on the core major of the
// kernel that pins the published catalog opmodel.dev/catalogs/opm@v4 at 4.8.0,
// which is built on core 2. The platform is written with the kernel's helper
// into a folder of the test; the catalog and both cores resolve from the public
// registry.
//
// Skips under -short or when GHCR is unreachable; OPM_FLOW_TEST_FORCE=1 turns
// the skip into a hard failure.
func TestFlow_WebApp_OnOpmPlatform_PublishedCatalogOnCore2(t *testing.T) {
	if testing.Short() {
		t.Skip("flow integration test pulls the catalog + core schema from GHCR; skipping under -short")
	}
	skipUnlessRegistry(t)

	const (
		catalog        = "opmodel.dev/catalogs/opm@v4"
		catalogVersion = "4.8.0"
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
		Name: "flow-core-mismatch", Type: "kubernetes", ModulePath: "opmodel.dev/platforms/flow-core-mismatch@v0",
		Entries: entries, Deps: deps,
	})
	require.NoError(t, err)
	platDir := filepath.Join(t.TempDir(), "platform")
	require.NoError(t, files.WriteTo(platDir))

	k := kernel.New(kernel.WithRegistry(registry))
	plat, err := k.AcquirePlatformFromDir(ctx, platDir)
	require.NoError(t, err, "acquiring the platform that pins the published catalog")
	inst, err := k.AcquireInstanceFromDir(ctx, filepath.Join(repoLibraryRoot(t), "testdata", "modules", "web_app", "instance"))
	require.NoError(t, err)

	res, err := k.Render(ctx, kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "opm-test"})

	if err == nil {
		t.Fatalf("the render of the web_app fixture against the published catalog %s at %s on core 1 gave %d objects and no error.\n"+
			"cuelang.org/go %s now renders the published case: the core major mismatch error no longer covers it; weigh that error again.",
			catalog, catalogVersion, len(res.Compiled), flowCueVersion())
	}
	var mm *oerrors.CatalogCoreMismatchError
	require.ErrorAs(t, err, &mm, "the render fails with the core major mismatch error")
	assert.Equal(t, catalog, mm.Catalog)
	assert.Equal(t, catalogVersion, mm.CatalogVersion)
	assert.Equal(t, "opmodel.dev/core@v1", mm.PlatformCore)
	assert.Equal(t, []string{"opmodel.dev/core@v2"}, mm.CatalogCore)
	assert.Equal(t, "flow-core-mismatch", mm.Platform)
}
