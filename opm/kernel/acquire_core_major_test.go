package kernel_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/platform"
)

// The tests of this file pin the refusal of Kernel.AcquirePlatformFromDir for
// a platform whose build fails. The committed fixture catalog gets a field
// that no core #Catalog declares (registrytest.MisfitCatalogTree), so a
// platform that registers it does not build. Its copy on core 2 carries the
// same field. The kernel is the default kernel, on opmodel.dev/core@v1.
const (
	coreMajorCatPath = renderPrefix + "/cat"
	coreMajorCatKey  = coreMajorCatPath + "@v0"
	coreMajorOnCore1 = "0.1.0"
	coreMajorOnCore2 = "0.3.0"
	coreMajorKernel  = "opmodel.dev/core@v1"
	coreMajorCoreTwo = "opmodel.dev/core@v2"
)

// acquireCoreMajorPlatform writes a platform named name, which registers the
// entries, with the kernel's helper into a folder of the test, and acquires
// it from there with a default kernel wired to mapping. It returns the result
// of the acquire, the folder of the platform package and the module path of
// the platform module.
func acquireCoreMajorPlatform(t *testing.T, mapping, name string, entries ...platformmodule.Entry) (plat *platform.Platform, platDir, modulePath string, err error) {
	t.Helper()
	ctx := context.Background()
	src, gerr := platformmodule.NewRegistry(platformmodule.RegistryConfig{Registry: mapping})
	require.NoError(t, gerr)
	deps, gerr := platformmodule.Closure(ctx, src, platformmodule.Roots(entries))
	require.NoError(t, gerr)
	modulePath = "opmodel.dev/platforms/" + name + "@v0"
	files, gerr := platformmodule.Generate(platformmodule.Input{
		Name: name, Type: "kubernetes", ModulePath: modulePath, Entries: entries, Deps: deps,
	})
	require.NoError(t, gerr)
	platDir = filepath.Join(t.TempDir(), "platform")
	require.NoError(t, files.WriteTo(platDir))

	plat, err = kernel.New(kernel.WithRegistry(mapping)).AcquirePlatformFromDir(ctx, platDir)
	return plat, platDir, modulePath, err
}

// misfitTree returns the committed fixture registry with the misfit field in
// the fixture catalog at its build on core 1.
func misfitTree(t *testing.T) string {
	t.Helper()
	return registrytest.MisfitCatalogTree(t, renderFixtureDir(t, "registry"),
		registrytest.Coordinate{Path: coreMajorCatPath, Version: coreMajorOnCore1})
}

// misfitOnCoreTwo serves the misfit fixture catalog's copy on core 2 at
// coreMajorOnCore2, and acquires a platform on core 1 that registers it with
// the given enable flag.
func misfitOnCoreTwo(t *testing.T, name string, enable bool) (plat *platform.Platform, platDir, modulePath string, err error) {
	t.Helper()
	mapping := registrytest.NewRegistryFromDirWithCoreTwoCopy(t, misfitTree(t), renderPrefix,
		registrytest.Coordinate{Path: coreMajorCatPath, Version: coreMajorOnCore1},
		registrytest.Coordinate{Path: coreMajorCatPath, Version: coreMajorOnCore2})
	return acquireCoreMajorPlatform(t, mapping, name,
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore2, Enable: enable})
}

func TestAcquirePlatformFromDir_FailedBuildOnCatalogOfAnotherCoreMajorNamesBothMajors(t *testing.T) {
	// Scenario: A failed build on a catalog of another core major names both majors
	// Fails when: a platform on core 1 whose catalog on core 2 makes the build fail gives a platform, or an error with no *CoreMajorMismatchError, or one that leaves out the catalog, either core, or the build error as its cause.
	plat, platDir, modulePath, err := misfitOnCoreTwo(t, "core-major-failed", true)

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err)
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the error holds the core major error")
	assert.Equal(t, modulePath, mm.Platform, "it names the platform module")
	assert.Equal(t, coreMajorKernel, mm.KernelCore, "it names the core of the kernel")
	require.Len(t, mm.Modules, 1, "only the catalog is on another core major; the platform module is on the kernel's")
	assert.Equal(t, coreMajorCatKey, mm.Modules[0].Module, "it names the catalog module with its major")
	assert.Equal(t, []string{coreMajorCoreTwo}, mm.Modules[0].Cores, "it names the core of the catalog")

	cause := errors.Unwrap(mm)
	require.NotNil(t, cause, "errors.Unwrap gives the build error")
	var nested *oerrors.CoreMajorMismatchError
	assert.False(t, errors.As(cause, &nested), "the cause is the build error, not a second core major error")
	assert.Contains(t, cause.Error(), platDir, "the build error names the platform package")
	assert.Contains(t, cause.Error(), registrytest.MisfitField, "the build error holds the CUE error on the refused field")
	assert.Contains(t, cause.Error(), "field not allowed", "the build error holds the CUE error")
}

func TestAcquirePlatformFromDir_FailedBuildOnDisabledCatalogOfAnotherCoreMajorIsRefused(t *testing.T) {
	// Scenario: A failed build on a catalog of another core major names both majors
	// Fails when: a disabled entry on core 2 that makes the build fail is left out of the check, although the enable field is not known before the build and every module of the load graph counts.
	plat, _, _, err := misfitOnCoreTwo(t, "core-major-failed-disabled", false)

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err)
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the error holds the core major error")
	require.Len(t, mm.Modules, 1)
	assert.Equal(t, coreMajorCatKey, mm.Modules[0].Module)
	assert.Equal(t, []string{coreMajorCoreTwo}, mm.Modules[0].Cores)
	assert.NotNil(t, errors.Unwrap(mm), "the build error is the cause")
}

func TestAcquirePlatformFromDir_ModuleEntryNamesThePinOfThePlatform(t *testing.T) {
	// Scenario: A module entry names the pin of the platform
	// Fails when: the entry of the catalog does not hold the version 0.3.0 that cue.mod/module.cue of the platform pins, or its Cores holds more or other than opmodel.dev/core@v2.
	_, _, _, err := misfitOnCoreTwo(t, "core-major-pin", true)

	require.Error(t, err)
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the error holds the core major error")
	assert.Equal(t, []oerrors.CoreMajorModule{
		{Module: coreMajorCatKey, Version: "0.3.0", Cores: []string{coreMajorCoreTwo}},
	}, mm.Modules)
}

func TestAcquirePlatformFromDir_FailedBuildOnOneCoreMajorKeepsItsError(t *testing.T) {
	// Scenario: A failed build on one core major keeps its error
	// Fails when: a platform whose modules are all on core 1 and whose build fails is reported as a core major mismatch, or its error no longer names the platform package or holds the CUE error.
	mapping := registrytest.NewRegistryFromDir(t, misfitTree(t), renderPrefix)

	plat, platDir, _, err := acquireCoreMajorPlatform(t, mapping, "core-major-one",
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore1, Enable: true})

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err)
	assert.Contains(t, err.Error(), platDir, "the error names the platform package that failed to build")
	assert.Contains(t, err.Error(), "field not allowed", "the error holds the CUE error")
	var mm *oerrors.CoreMajorMismatchError
	assert.False(t, errors.As(err, &mm), "no core major error, since every module is on the kernel's core")
}

func TestAcquirePlatformFromDir_FailedBuildOnKernelWithUnknownCoreReleaseKeepsItsBuildError(t *testing.T) {
	// Scenario: A failed build on a kernel with an unknown core release keeps its build error
	// Fails when: a Kernel whose unpinned schema loader cannot resolve its core release, acquiring a platform whose catalog on core 2 makes the build fail, gives a platform, a *CoreMajorMismatchError, or an error that does not name the platform package or hold the CUE error (for example the resolution error in its place).
	// Guard: acquire keeps the build error today, and the change must keep it.
	mapping := registrytest.NewRegistryFromDirWithCoreTwoCopy(t, misfitTree(t), renderPrefix,
		registrytest.Coordinate{Path: coreMajorCatPath, Version: coreMajorOnCore1},
		registrytest.Coordinate{Path: coreMajorCatPath, Version: coreMajorOnCore2})
	_, platDir, _, err := acquireCoreMajorPlatform(t, mapping, "core-major-failed-unresolved",
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore2, Enable: true})
	require.Error(t, err, "the platform does not build")
	k := kernel.New(kernel.WithRegistry(mapping), kernel.WithSchemaLoader(unresolvableCoreLoader{}))

	plat, err := k.AcquirePlatformFromDir(context.Background(), platDir)

	assert.Nil(t, plat, "no platform comes back")
	require.Error(t, err)
	assert.Contains(t, err.Error(), platDir, "the error names the platform package that failed to build")
	assert.Contains(t, err.Error(), registrytest.MisfitField, "the error holds the CUE error on the refused field")
	assert.Contains(t, err.Error(), "field not allowed", "the error holds the CUE error")
	var mm *oerrors.CoreMajorMismatchError
	assert.False(t, errors.As(err, &mm), "no core major error, since the kernel's core major cannot be read")
}
