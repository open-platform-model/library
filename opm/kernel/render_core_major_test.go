package kernel_test

import (
	"context"
	"errors"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/loader"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/module"
	"github.com/open-platform-model/library/opm/platform"
)

// handBuiltOnCoreTwo serves the fixture catalog's copy on core 2 and writes a
// platform on core 1 that registers it as one enabled entry. Acquire refuses
// that platform, so the helper builds it by hand: it loads and builds the
// package with the kernel's loader, shape gate included, constructs it with
// NewPlatformFromValue, and sets its Source in on-disk mode, as
// AcquirePlatformFromDir would stamp it. It returns the platform, the kernel
// wired to the registry and the module path of the platform module.
func handBuiltOnCoreTwo(t *testing.T, name string) (*platform.Platform, *kernel.Kernel, string) {
	t.Helper()
	mapping := registrytest.NewRegistryFromDirWithCoreTwoCopy(t, renderFixtureDir(t, "registry"), renderPrefix,
		registrytest.Coordinate{Path: coreMajorCatPath, Version: coreMajorOnCore1},
		registrytest.Coordinate{Path: coreMajorCatPath, Version: coreMajorOnCore2})
	_, platDir, modulePath, err := acquireCoreMajorPlatform(t, mapping, name,
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore2, Enable: true})
	var refused *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &refused, "acquire refuses the platform, so only a hand-set source reaches Render")

	src := &module.Source{Root: platDir}
	val, err := loader.LoadDir(cuecontext.New(), src, loader.Options{}, loader.PlatformSpec)
	require.NoError(t, err, "the platform package builds with the catalog on core 2")
	plat, err := platform.NewPlatformFromValue(val)
	require.NoError(t, err, "the platform is constructed from the built value")
	plat.Source = src
	return plat, kernel.New(kernel.WithRegistry(mapping)), modulePath
}

func TestRender_HandSetSourceOnAnotherCoreMajorIsRefused(t *testing.T) {
	// Scenario: A platform with a hand-set source on another core major is refused by Render
	// Fails when: Render stages, builds or renders a hand-built platform whose enabled catalog imports opmodel.dev/core@v2, or refuses it with an error that is not "render refused before staging: <CoreMajorMismatchError>", that names another module, version or core, that holds a cause, or that comes with a result.
	plat, k, modulePath := handBuiltOnCoreTwo(t, "core-major-hand-set")
	inst := acquireRenderInstance(t, k, "instance")
	root := privateTempDir(t)

	res, err := k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})

	require.Error(t, err)
	assert.Nil(t, res, "a refused render gives no result")
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the refusal holds the core major error, got: %v", err)
	assert.Equal(t, modulePath, mm.Platform)
	assert.Equal(t, coreMajorKernel, mm.KernelCore)
	assert.Equal(t, []oerrors.CoreMajorModule{
		{Module: coreMajorCatKey, Version: coreMajorOnCore2, Cores: []string{coreMajorCoreTwo}},
	}, mm.Modules)
	assert.NoError(t, mm.Cause, "a platform that builds is refused with no cause")
	assert.Equal(t, "render refused before staging: "+mm.Error(), err.Error())
	var rerr *kernel.RenderError
	assert.False(t, errors.As(err, &rerr), "the check refuses before the build, not through the gate")
	assertNoStagingFile(t, root)
}

func TestRender_AcquiredPlatformOnTheKernelsCoreMajorRenders(t *testing.T) {
	// Scenario: A platform on the kernel's core major renders
	// Fails when: Render refuses, or renders other objects than the fixture instance gives, for an acquired platform whose module and enabled catalog import opmodel.dev/core@v1, the core of the kernel.
	// Guard: Render renders this platform today, and the core major check must keep it.
	mapping := registrytest.NewRegistryFromDir(t, renderFixtureDir(t, "registry"), renderPrefix)
	plat, _, _, err := acquireCoreMajorPlatform(t, mapping, "core-major-renders",
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore1, Enable: true})
	require.NoError(t, err, "a platform on the kernel's core is acquired")
	k := kernel.New(kernel.WithRegistry(mapping))
	inst := acquireRenderInstance(t, k, "instance")

	res, err := k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})

	require.NoError(t, err)
	require.NotNil(t, res)
	assert.ElementsMatch(t, []string{
		"config/ConfigMap/app",
		"web/Deployment/web-demo-web",
		"web/Service/web-demo-web",
	}, compiledSummary(t, res.Compiled))
}

func TestRender_MissingValueOnTheKernelsCoreMajorStaysTransformError(t *testing.T) {
	// Scenario: A missing value on the kernel's core major stays a transform error
	// Fails when: a pair on a platform whose module and one enabled catalog are on the kernel's core, and whose output never becomes concrete, gives no *RenderError, no *TransformError of that pair, or an error that holds a *CoreMajorMismatchError.
	// Guard: the render of today gives the transform error, and the change must keep it.
	mapping := registrytest.NewRegistryFromDir(t, renderFixtureDir(t, "registry"), renderPrefix)
	plat, _, _, err := acquireCoreMajorPlatform(t, mapping, "core-major-render",
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore1, Enable: true})
	require.NoError(t, err, "a platform on the kernel's core is acquired")
	k := kernel.New(kernel.WithRegistry(mapping))
	inst := acquireRenderInstance(t, k, "scenarios", "incomplete")

	_, err = k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})

	require.Error(t, err)
	var rerr *kernel.RenderError
	require.ErrorAs(t, err, &rerr, "the failed render is a RenderError")
	var terr *oerrors.TransformError
	require.ErrorAs(t, err, &terr, "the cause holds the transform error of the pair")
	assert.Equal(t, "hole", terr.Component)
	assert.Equal(t, coreMajorCatPath+"/transformers/incomplete-transformer@"+coreMajorOnCore1, terr.Transformer)
	var mm *oerrors.CoreMajorMismatchError
	assert.False(t, errors.As(err, &mm), "the render holds no core major error")
}

func TestRender_ReadsTheCoreImportsRecordedAtConstruction(t *testing.T) {
	// Scenario: Render reads the core imports recorded at construction
	// Fails when: Render reads the load graph of the platform's Package when it runs, so a platform constructed from a loaded package whose enabled catalog imports opmodel.dev/core@v2, and whose Package is then replaced by a value with no load graph, is not refused with a *CoreMajorMismatchError that names the catalog module and opmodel.dev/core@v2.
	plat, k, _ := handBuiltOnCoreTwo(t, "core-major-recorded")
	inst := acquireRenderInstance(t, k, "instance")
	// Replace Package after construction with a value that carries no load
	// graph, so only the record taken at construction can name the catalog.
	plat.Package = cuecontext.New().CompileString(`kind: "Platform"
metadata: name: "core-major-recorded"
type: "kubernetes"
`)
	require.NoError(t, plat.Package.Err())

	res, err := k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})

	require.Error(t, err, "the recorded catalog on core 2 is refused")
	assert.Nil(t, res, "a refused render gives no result")
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the refusal holds the core major error, got: %v", err)
	assert.Equal(t, []oerrors.CoreMajorModule{
		{Module: coreMajorCatKey, Version: coreMajorOnCore2, Cores: []string{coreMajorCoreTwo}},
	}, mm.Modules, "it names the catalog module with opmodel.dev/core@v2")
}

// unresolvableCoreLoader is a schema loader that pins no exact release and
// cannot resolve one: it stands in for a core registry that cannot be
// reached, and gives errCoreUnresolvable on every load.
type unresolvableCoreLoader struct{}

var errCoreUnresolvable = errors.New("core registry unreachable")

func (unresolvableCoreLoader) Load(*cue.Context) (cue.Value, error) {
	return cue.Value{}, errCoreUnresolvable
}

func TestRender_KernelThatCannotResolveItsCoreReleaseRefuses(t *testing.T) {
	// Scenario: A kernel that cannot resolve its core release refuses the render
	// Fails when: a Kernel whose unpinned schema loader cannot resolve its core release stages or renders a platform with its Source set, gives a result, or gives an error that does not hold the resolution error.
	// Guard: Render refuses such a platform today, and the change must keep it.
	mapping := registrytest.NewRegistryFromDir(t, renderFixtureDir(t, "registry"), renderPrefix)
	plat, _, _, err := acquireCoreMajorPlatform(t, mapping, "core-major-unresolved-render",
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore1, Enable: true})
	require.NoError(t, err, "a platform on the kernel's core is acquired")
	inst := acquireRenderInstance(t, kernel.New(kernel.WithRegistry(mapping)), "instance")
	k := kernel.New(kernel.WithRegistry(mapping), kernel.WithSchemaLoader(unresolvableCoreLoader{}))
	root := privateTempDir(t)

	res, err := k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})

	require.Error(t, err)
	assert.Nil(t, res, "a refused render gives no result")
	assert.ErrorIs(t, err, errCoreUnresolvable, "the error holds the resolution error")
	var rerr *kernel.RenderError
	assert.False(t, errors.As(err, &rerr), "the refusal comes before the build, not through the gate")
	assertNoStagingFile(t, root)
}

func TestRender_ZeroKernelRunsTheCheckWithTheDefaultCoreRelease(t *testing.T) {
	// Scenario: A zero Kernel runs the check with the default core release
	// Fails when: a zero-value Kernel renders a platform with its Source set whose enabled catalog imports opmodel.dev/core@v2, or refuses it with no *CoreMajorMismatchError, or with one whose KernelCore is not opmodel.dev/core@v1, the core module of the default loader's release.
	// Guard: the zero Kernel runs the check today, and the change must keep it.
	plat, k, _ := handBuiltOnCoreTwo(t, "core-major-zero-kernel")
	inst := acquireRenderInstance(t, k, "instance")
	var zero kernel.Kernel

	res, err := zero.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})

	require.Error(t, err)
	assert.Nil(t, res, "a refused render gives no result")
	var mm *oerrors.CoreMajorMismatchError
	require.ErrorAs(t, err, &mm, "the zero Kernel refuses with the core major error, got: %v", err)
	assert.Equal(t, coreMajorKernel, mm.KernelCore, "the core of the default loader's release")
}
