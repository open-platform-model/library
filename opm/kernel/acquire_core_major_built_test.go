package kernel_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/platform"
)

// The tests of this file pin the refusal of Kernel.AcquirePlatformFromDir for
// a platform that builds. The committed fixture catalog is on core 1, the
// core of the default kernel. The in-process registry serves its copy on core
// 2, or on a stand-in core 0 whose files are those of the kernel's core
// release, at a new version of the same path. Both copies build on a platform
// on core 1, since the shapes of the #Catalog they meet agree.
const (
	coreMajorOnCore0  = "0.4.0"
	coreMajorCoreZero = "opmodel.dev/core@v0"

	coreMajorAltPath    = renderPrefix + "/alt"
	coreMajorAltKey     = coreMajorAltPath + "@v0"
	coreMajorAltOnCore2 = "0.2.0"
)

// builtOnCoreCopy serves the committed fixture registry and the copy of the
// fixture catalog on core 2, or on the stand-in core 0 when zero is set, at
// version, and acquires a platform on core 1 that registers that copy as one
// enabled entry.
func builtOnCoreCopy(t *testing.T, name string, zero bool, version string) (plat *platform.Platform, modulePath string, err error) {
	t.Helper()
	from := registrytest.Coordinate{Path: coreMajorCatPath, Version: coreMajorOnCore1}
	to := registrytest.Coordinate{Path: coreMajorCatPath, Version: version}
	var mapping string
	if zero {
		mapping = registrytest.NewRegistryFromDirWithCoreZeroCopy(t, renderFixtureDir(t, "registry"), renderPrefix, from, to)
	} else {
		mapping = registrytest.NewRegistryFromDirWithCoreTwoCopy(t, renderFixtureDir(t, "registry"), renderPrefix, from, to)
	}
	plat, _, modulePath, err = acquireCoreMajorPlatform(t, mapping, name,
		platformmodule.Entry{Path: coreMajorCatKey, Version: version, Enable: true})
	return plat, modulePath, err
}

// platformModuleOnCoreTwo writes, by hand, a platform package whose own
// module imports opmodel.dev/core@v2 and which registers the committed
// fixture catalog on core 1 as one enabled entry, and acquires it with a
// default kernel. It returns the result of the acquire and the module path
// of the platform module.
func platformModuleOnCoreTwo(t *testing.T, name string) (plat *platform.Platform, modulePath string, err error) {
	t.Helper()
	mapping := registrytest.NewRegistryFromDir(t, renderFixtureDir(t, "registry"), renderPrefix)
	modulePath = "opmodel.dev/platforms/" + name + "@v0"
	platDir := filepath.Join(t.TempDir(), "platform")
	writeFiles(t, platDir, map[string]string{
		"cue.mod/module.cue": `module: "` + modulePath + `"
language: {
	version: "v0.17.0"
}
deps: {
	"opmodel.dev/core@v1": {
		v: "` + modversion.Canonical(registrytest.DefaultCoreVersion) + `"
	}
	"opmodel.dev/core@v2": {
		v: "` + registrytest.CoreTwoRelease + `"
	}
	"` + coreMajorCatKey + `": {
		v: "v` + coreMajorOnCore1 + `"
	}
}
`,
		"platform.cue": `package platform

import (
	core "opmodel.dev/core@v2"
	cat0 "` + coreMajorCatKey + `"
)

core.#Platform

metadata: name: "` + name + `"
type: "kubernetes"

#registry: {
	"` + coreMajorCatKey + `": {
		enable:   true
		version:  "` + coreMajorOnCore1 + `"
		#catalog: cat0
	}
}
`,
	})
	plat, err = kernel.New(kernel.WithRegistry(mapping)).AcquirePlatformFromDir(context.Background(), platDir)
	return plat, modulePath, err
}

// altCatalogTree returns a registry folder that holds the committed fixture
// registry and, beside it, the fixture catalog as a second catalog `alt` on
// core 1: the same files with every identity under `alt` in place of `cat`,
// so that the two catalogs list no contract key in common and a platform can
// import both.
func altCatalogTree(t *testing.T) string {
	t.Helper()
	src := renderFixtureDir(t, "registry")
	dst := t.TempDir()
	copyTree(t, src, dst)
	catDir := filepath.Join(src, "testing.opmodel.dev_library-render_cat_v0.1.0")
	require.NoError(t, filepath.WalkDir(catDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(catDir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		moved := strings.ReplaceAll(string(data), renderPrefix+"/cat", renderPrefix+"/alt")
		moved = strings.ReplaceAll(moved, "package cat\n", "package alt\n")
		out := filepath.Join(dst, "testing.opmodel.dev_library-render_alt_v0.1.0", rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(out), 0o755))
		return os.WriteFile(out, []byte(moved), 0o644)
	}))
	return dst
}

// enabledOnCoreOneAndAltOnCoreTwo serves the fixture catalog on core 1 and
// the copy on core 2 of the second catalog `alt`, and acquires a platform on
// core 1 that registers the first as enabled and the copy with the given
// enable flag.
func enabledOnCoreOneAndAltOnCoreTwo(t *testing.T, name string, altEnabled bool) (*platform.Platform, error) {
	t.Helper()
	mapping := registrytest.NewRegistryFromDirWithCoreTwoCopy(t, altCatalogTree(t), renderPrefix,
		registrytest.Coordinate{Path: coreMajorAltPath, Version: coreMajorOnCore1},
		registrytest.Coordinate{Path: coreMajorAltPath, Version: coreMajorAltOnCore2})
	plat, _, _, err := acquireCoreMajorPlatform(t, mapping, name,
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore1, Enable: true},
		platformmodule.Entry{Path: coreMajorAltKey, Version: coreMajorAltOnCore2, Enable: altEnabled})
	return plat, err
}

func TestAcquirePlatformFromDir_EnabledCatalogOnHigherCoreMajorIsRefused(t *testing.T) {
	// Scenario: An enabled catalog on a higher core major is refused
	// Fails when: a platform on core 1 that builds with one enabled catalog on core 2 gives a platform, or an error with no *CoreMajorMismatchError, or one that does not name the catalog module with its major, its version 0.3.0, opmodel.dev/core@v2 as its core and opmodel.dev/core@v1 as the core of the kernel.
	plat, modulePath, err := builtOnCoreCopy(t, "core-major-higher", false, coreMajorOnCore2)

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err)
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the error holds the core major error")
	assert.Equal(t, modulePath, mm.Platform, "it names the platform module")
	assert.Equal(t, coreMajorKernel, mm.KernelCore, "it names the core of the kernel")
	assert.Equal(t, []oerrors.CoreMajorModule{
		{Module: coreMajorCatKey, Version: coreMajorOnCore2, Cores: []string{coreMajorCoreTwo}},
	}, mm.Modules, "it names the catalog module with its major, its version and its core, and nothing else")
}

func TestAcquirePlatformFromDir_EnabledCatalogOnLowerCoreMajorIsRefused(t *testing.T) {
	// Scenario: An enabled catalog on a lower core major is refused
	// Fails when: a platform on core 1 that builds with one enabled catalog on core 0 gives a platform, or an error with no *CoreMajorMismatchError, or one that does not name opmodel.dev/core@v0 as the core of the catalog.
	plat, modulePath, err := builtOnCoreCopy(t, "core-major-lower", true, coreMajorOnCore0)

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err)
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the error holds the core major error")
	assert.Equal(t, modulePath, mm.Platform, "it names the platform module")
	assert.Equal(t, coreMajorKernel, mm.KernelCore, "it names the core of the kernel")
	assert.Equal(t, []oerrors.CoreMajorModule{
		{Module: coreMajorCatKey, Version: coreMajorOnCore0, Cores: []string{coreMajorCoreZero}},
	}, mm.Modules, "it names the catalog module with opmodel.dev/core@v0 as its core")
}

func TestAcquirePlatformFromDir_PlatformModuleOnAnotherCoreMajorIsRefused(t *testing.T) {
	// Scenario: A platform module on another core major is refused
	// Fails when: a platform that builds and whose own module imports opmodel.dev/core@v2 gives a platform, or an error with no *CoreMajorMismatchError, or one that does not name the platform module with opmodel.dev/core@v2 as its core, or names its catalog on core 1 as well.
	plat, modulePath, err := platformModuleOnCoreTwo(t, "core-major-platform-two")

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err)
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the error holds the core major error")
	assert.Equal(t, modulePath, mm.Platform, "it names the platform module")
	assert.Equal(t, coreMajorKernel, mm.KernelCore, "it names the core of the kernel")
	assert.Equal(t, []oerrors.CoreMajorModule{
		{Module: modulePath, Version: "", Cores: []string{coreMajorCoreTwo}},
	}, mm.Modules, "it names the platform module with core 2, and not the catalog on core 1")
	assert.Contains(t, err.Error(), "platform module "+modulePath, "the message names the platform module as such")
}

func TestAcquirePlatformFromDir_DisabledCatalogOnAnotherCoreMajorIsNotRefused(t *testing.T) {
	// Scenario: A disabled catalog on another core major is not refused
	// Fails when: a platform on core 1 with one enabled catalog on core 1 and one disabled catalog on core 2 is refused, or comes back with no platform.
	// Guard: the acquire of today accepts this platform, and the check must keep it so.
	plat, err := enabledOnCoreOneAndAltOnCoreTwo(t, "core-major-disabled", false)

	require.NoError(t, err, "a disabled entry does not count")
	require.NotNil(t, plat, "the platform comes back")
	assert.Equal(t, "core-major-disabled", plat.Metadata.Name)
}

func TestAcquirePlatformFromDir_EnabledSecondCatalogOnAnotherCoreMajorIsRefused(t *testing.T) {
	// Scenario: A disabled catalog on another core major is not refused
	// Fails when: the same platform with its catalog on core 2 enabled is accepted, so the guard above would pass for any reason, not because the entry is disabled.
	plat, err := enabledOnCoreOneAndAltOnCoreTwo(t, "core-major-enabled-alt", true)

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err)
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the error holds the core major error")
	assert.Equal(t, []oerrors.CoreMajorModule{
		{Module: coreMajorAltKey, Version: coreMajorAltOnCore2, Cores: []string{coreMajorCoreTwo}},
	}, mm.Modules, "only the enabled catalog on core 2 is named")
}

func TestAcquirePlatformFromDir_RefusalOfPlatformThatBuildsHoldsNoCause(t *testing.T) {
	// Scenario: A refusal of a platform that builds holds no cause
	// Fails when: the refusal of a platform that builds is no *CoreMajorMismatchError, or its Cause is not nil (for example a build error of a platform that did not build after all).
	cases := map[string]func(t *testing.T) (*platform.Platform, error){
		"catalog on core 2": func(t *testing.T) (*platform.Platform, error) {
			plat, _, err := builtOnCoreCopy(t, "core-major-cause-higher", false, coreMajorOnCore2)
			return plat, err
		},
		"catalog on core 0": func(t *testing.T) (*platform.Platform, error) {
			plat, _, err := builtOnCoreCopy(t, "core-major-cause-lower", true, coreMajorOnCore0)
			return plat, err
		},
		"platform module on core 2": func(t *testing.T) (*platform.Platform, error) {
			plat, _, err := platformModuleOnCoreTwo(t, "core-major-cause-platform")
			return plat, err
		},
	}
	for name, acquire := range cases {
		t.Run(name, func(t *testing.T) {
			plat, err := acquire(t)

			assert.Nil(t, plat, "no platform comes back")
			require.Error(t, err)
			var mm *oerrors.CoreMajorMismatchError
			require.ErrorAs(t, err, &mm, "the error holds the core major error")
			assert.Nil(t, mm.Cause, "a platform that builds gives no cause")
		})
	}
}

func TestAcquirePlatformFromDir_KernelThatCannotResolveItsCoreReleaseRefuses(t *testing.T) {
	// Scenario: A kernel that cannot resolve its core release refuses the platform
	// Fails when: a Kernel whose unpinned schema loader cannot resolve its core release returns a platform that builds, or an error that does not hold the resolution error.
	// Guard: acquire refuses such a platform today, and the change must keep it.
	mapping := registrytest.NewRegistryFromDir(t, renderFixtureDir(t, "registry"), renderPrefix)
	_, platDir, _, err := acquireCoreMajorPlatform(t, mapping, "core-major-unresolved-acquire",
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore1, Enable: true})
	require.NoError(t, err, "the platform builds and a kernel that resolves its core acquires it")
	k := kernel.New(kernel.WithRegistry(mapping), kernel.WithSchemaLoader(unresolvableCoreLoader{}))

	plat, err := k.AcquirePlatformFromDir(context.Background(), platDir)

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err)
	assert.ErrorIs(t, err, errCoreUnresolvable, "the error holds the resolution error")
}
