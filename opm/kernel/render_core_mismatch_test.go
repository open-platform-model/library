package kernel_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/modversion"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/module"
	"github.com/open-platform-model/library/opm/platform"
)

// The tests of this file pin the core major mismatch error of Kernel.Render.
// A platform written with the kernel's own helper registers the committed
// fixture catalog, or its copy that the in-process registry serves on core 2,
// and the committed render fixtures (or one instance package that the test
// authors) give the pairs. The committed fixture catalog is on core 1, the
// core of the platform; the copy is on core 2.
const (
	mismatchCatPath = renderPrefix + "/cat"
	mismatchCatKey  = mismatchCatPath + "@v0"
	mismatchAltPath = renderPrefix + "/alt"
	mismatchAltKey  = mismatchAltPath + "@v0"

	// The fixture catalog's committed build on core 1, and the versions under
	// which the registry serves its copies on core 2: the fixture catalog at a
	// new version of its path, and the second catalog `alt` at a new version.
	mismatchOnCore1     = "0.1.0"
	mismatchSameCopy    = "0.3.0"
	mismatchAltVersion  = "0.2.0"
	mismatchCoreOne     = "opmodel.dev/core@v1"
	mismatchCoreTwo     = "opmodel.dev/core@v2"
	mismatchIncomplete  = "/incomplete-transformer@"
	mismatchBroken      = "/broken-transformer@"
	mismatchTransformer = renderPrefix + "/cat/transformers"
	mismatchAltTx       = mismatchAltPath + "/transformers"
)

// mismatchPlatform serves the registry folder dir and the copy on core 2 of
// the catalog at from, as the coordinate to, writes a platform named name that
// registers entries with the kernel's helper into a folder of the test, and
// acquires it from there. It returns the kernel wired to the registry and the
// acquired platform.
func mismatchPlatform(t *testing.T, name, dir string, from, to registrytest.Coordinate, entries ...platformmodule.Entry) (*kernel.Kernel, *platform.Platform) {
	t.Helper()
	mapping := registrytest.NewRegistryFromDirWithCoreTwoCopy(t, dir, renderPrefix, from, to)
	ctx := context.Background()

	src, err := platformmodule.NewRegistry(platformmodule.RegistryConfig{Registry: mapping})
	require.NoError(t, err)
	deps, err := platformmodule.Closure(ctx, src, platformmodule.Roots(entries))
	require.NoError(t, err)
	files, err := platformmodule.Generate(platformmodule.Input{
		Name: name, Type: "kubernetes", ModulePath: "opmodel.dev/platforms/" + name + "@v0", Entries: entries, Deps: deps,
	})
	require.NoError(t, err)
	platDir := filepath.Join(t.TempDir(), "platform")
	require.NoError(t, files.WriteTo(platDir))

	k := kernel.New(kernel.WithRegistry(mapping))
	plat, err := k.AcquirePlatformFromDir(ctx, platDir)
	require.NoError(t, err, "acquiring the platform %s", name)
	require.Equal(t, name, plat.Metadata.Name)
	return k, plat
}

// onCore1 and onCore2 are the platforms of the single-catalog tests: the
// fixture catalog at its committed build on core 1, and its copy on core 2 at
// a new version of the same path.
func onCore1(t *testing.T, name string) (*kernel.Kernel, *platform.Platform) {
	t.Helper()
	return mismatchPlatform(t, name, renderFixtureDir(t, "registry"),
		registrytest.Coordinate{Path: mismatchCatPath, Version: mismatchOnCore1},
		registrytest.Coordinate{Path: mismatchCatPath, Version: mismatchSameCopy},
		platformmodule.Entry{Path: mismatchCatKey, Version: mismatchOnCore1, Enable: true})
}

func onCore2(t *testing.T, name string) (*kernel.Kernel, *platform.Platform) {
	t.Helper()
	return mismatchPlatform(t, name, renderFixtureDir(t, "registry"),
		registrytest.Coordinate{Path: mismatchCatPath, Version: mismatchOnCore1},
		registrytest.Coordinate{Path: mismatchCatPath, Version: mismatchSameCopy},
		platformmodule.Entry{Path: mismatchCatKey, Version: mismatchSameCopy, Enable: true})
}

func renderMismatch(t *testing.T, k *kernel.Kernel, plat *platform.Platform, inst *module.Instance) (*kernel.RenderResult, error) {
	t.Helper()
	return k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})
}

// requireNoMismatch fails when the error holds a CatalogCoreMismatchError.
func requireNoMismatch(t *testing.T, err error) {
	t.Helper()
	var mm *oerrors.CatalogCoreMismatchError
	require.False(t, errors.As(err, &mm), "no core major mismatch error is expected, got: %v", mm)
}

// transformErrorsOutsideMismatch collects the transform errors that sit in
// the tree of err without passing through a CatalogCoreMismatchError.
func transformErrorsOutsideMismatch(err error) []*oerrors.TransformError {
	switch e := err.(type) {
	case nil:
		return nil
	case *oerrors.CatalogCoreMismatchError:
		return nil
	case *oerrors.TransformError:
		return []*oerrors.TransformError{e}
	case interface{ Unwrap() []error }:
		var out []*oerrors.TransformError
		for _, x := range e.Unwrap() {
			out = append(out, transformErrorsOutsideMismatch(x)...)
		}
		return out
	case interface{ Unwrap() error }:
		return transformErrorsOutsideMismatch(e.Unwrap())
	}
	return nil
}

// TestRenderCoreMismatch_CatalogOnAnotherCoreMajor pins the scenario "A
// catalog on another core major gives the mismatch error": a platform on core
// 1 that registers one enabled catalog on core 2, and a component whose
// transformer output never becomes concrete.
func TestRenderCoreMismatch_CatalogOnAnotherCoreMajor(t *testing.T) {
	k, plat := onCore2(t, "mismatch-wrong")
	inst := acquireRenderInstance(t, k, "scenarios", "incomplete")

	_, err := renderMismatch(t, k, plat, inst)

	require.Error(t, err)
	var rerr *kernel.RenderError
	require.ErrorAs(t, err, &rerr, "the failed render stays a RenderError")
	var mm *oerrors.CatalogCoreMismatchError
	require.ErrorAs(t, err, &mm, "the cause holds the core major mismatch error")
	assert.Equal(t, "mismatch-wrong", mm.Platform)
	assert.Equal(t, mismatchCoreOne, mm.PlatformCore)
	assert.Equal(t, mismatchCatKey, mm.Catalog)
	assert.Equal(t, mismatchSameCopy, mm.CatalogVersion)
	assert.Equal(t, []string{mismatchCoreTwo}, mm.CatalogCore)
}

// TestRenderCoreMismatch_KeepsTheCauseOfEachPair pins the scenario "The
// mismatch error keeps the cause of each pair": the transform error of the
// failed pair is still found through the error, and the text holds the
// concreteness failure with the path of the field.
func TestRenderCoreMismatch_KeepsTheCauseOfEachPair(t *testing.T) {
	k, plat := onCore2(t, "mismatch-cause")
	inst := acquireRenderInstance(t, k, "scenarios", "incomplete")

	_, err := renderMismatch(t, k, plat, inst)

	require.Error(t, err)
	var mm *oerrors.CatalogCoreMismatchError
	require.ErrorAs(t, err, &mm, "the render gives the core major mismatch error")
	require.Len(t, mm.Failed, 1, "one pair failed")
	var terr *oerrors.TransformError
	require.ErrorAs(t, err, &terr, "errors.As reaches the transform error of the pair")
	assert.Same(t, mm.Failed[0], terr)
	assert.Equal(t, "hole", terr.Component)
	assert.Equal(t, mismatchTransformer+mismatchIncomplete+mismatchSameCopy, terr.Transformer)
	assert.Contains(t, err.Error(), "output is not concrete", "the text holds the concreteness failure")
	assert.Contains(t, err.Error(), "output.metadata.name", "the text holds the path of the field with no concrete value")
}

// TestRenderCoreMismatch_MissingValueOnOneCoreMajorStaysTransformError pins
// the scenario "A missing value on one core major stays a transform error".
// It guards the behaviour of today: the platform and its catalog are both on
// core 1.
func TestRenderCoreMismatch_MissingValueOnOneCoreMajorStaysTransformError(t *testing.T) {
	k, plat := onCore1(t, "mismatch-right")
	inst := acquireRenderInstance(t, k, "scenarios", "incomplete")

	_, err := renderMismatch(t, k, plat, inst)

	require.Error(t, err)
	var rerr *kernel.RenderError
	require.ErrorAs(t, err, &rerr)
	var terr *oerrors.TransformError
	require.ErrorAs(t, err, &terr, "the cause holds the transform error of the pair")
	assert.Equal(t, "hole", terr.Component)
	assert.Equal(t, mismatchTransformer+mismatchIncomplete+mismatchOnCore1, terr.Transformer)
	requireNoMismatch(t, err)
}

// TestRenderCoreMismatch_PlatformWithNoLoadGraphKeepsTransformError pins the
// scenario "A platform value with no load graph keeps the transform error".
// It guards the behaviour of today: the Package of an acquired platform is
// replaced by an empty value, the catalog is on core 2, and a pair fails the
// concreteness check.
func TestRenderCoreMismatch_PlatformWithNoLoadGraphKeepsTransformError(t *testing.T) {
	k, plat := onCore2(t, "mismatch-bare")
	plat.Package = cue.Value{}
	inst := acquireRenderInstance(t, k, "scenarios", "incomplete")

	_, err := renderMismatch(t, k, plat, inst)

	require.Error(t, err)
	var terr *oerrors.TransformError
	require.ErrorAs(t, err, &terr, "the error holds the transform error of the pair")
	assert.Equal(t, "hole", terr.Component)
	requireNoMismatch(t, err)
}

// TestRenderCoreMismatch_WorkingRenderOnTwoCoreMajorsIsNotRefused pins the
// scenario "A render that works on two core majors is not refused". It guards
// the behaviour of today: a catalog on core 2 on a platform on core 1, and
// each matched pair gives a concrete output.
func TestRenderCoreMismatch_WorkingRenderOnTwoCoreMajorsIsNotRefused(t *testing.T) {
	k, plat := onCore2(t, "mismatch-works")
	inst := acquireRenderInstance(t, k, "instance")

	res, err := renderMismatch(t, k, plat, inst)

	require.NoError(t, err)
	assert.Len(t, res.Compiled, 3, "the three objects of the healthy instance")
}

// TestRenderCoreMismatch_OutputWithCueErrorStaysTransformError pins the
// scenario "An output that carries a CUE error stays a transform error". It
// guards the behaviour of today: the catalog is on core 2, and the output of
// a matched pair carries a CUE error.
func TestRenderCoreMismatch_OutputWithCueErrorStaysTransformError(t *testing.T) {
	k, plat := onCore2(t, "mismatch-cue-error")
	inst := acquireRenderInstance(t, k, "scenarios", "failing")

	_, err := renderMismatch(t, k, plat, inst)

	require.Error(t, err)
	var rerr *kernel.RenderError
	require.ErrorAs(t, err, &rerr)
	var terr *oerrors.TransformError
	require.ErrorAs(t, err, &terr, "the error holds the transform error of the pair")
	assert.Equal(t, "crash", terr.Component)
	assert.Equal(t, mismatchTransformer+mismatchBroken+mismatchSameCopy, terr.Transformer)
	requireNoMismatch(t, err)
	assert.Equal(t, []kernel.RenderPair{{Component: "crash", Transformer: mismatchTransformer + mismatchBroken + mismatchSameCopy}},
		rerr.Diagnostics.FailedPairs, "the diagnostics list the pair as a failed pair")
}

// twoCatalogInstance writes the instance package that the two-catalog tests
// render: a component `hole` whose resource the fixture catalog serves with a
// transformer whose output never becomes concrete and, when withAlt is set,
// a component `hole2` that does the same for the contract of the second
// catalog (authored inline, so that the package imports no catalog on core
// 2). It returns the package folder.
func twoCatalogInstance(t *testing.T, withAlt bool) string {
	t.Helper()
	root := t.TempDir()
	alt := ""
	if withAlt {
		alt = `
		hole2: {
			#resources: (#AltIncompleteResource.metadata.fqn): #AltIncompleteResource
			spec: incomplete: note: "never concrete"
		}`
	}
	writeFiles(t, root, map[string]string{
		"cue.mod/module.cue": `module: "testing.opmodel.dev/library-render/twocat@v0"
language: {
	version: "v0.17.0"
}
deps: {
	"opmodel.dev/core@v1": {
		v: "` + modversion.Canonical(registrytest.DefaultCoreVersion) + `"
	}
	"testing.opmodel.dev/library-render/cat@v0": {
		v: "v0.1.0"
	}
}
`,
		"instance/instance.cue": `package instance

import (
	c "opmodel.dev/core@v1"
	cat "testing.opmodel.dev/library-render/cat@v0"
)

c.#ModuleInstance

metadata: {
	name:      "twocat-demo"
	namespace: "default"
}

// The incomplete contract of the second catalog, authored inline under its
// path so that this package imports no catalog on core 2.
#AltIncompleteResource: c.#Resource & {
	metadata: {
		name:           "incomplete"
		modulePath:     "testing.opmodel.dev/library-render/alt/resources/v1"
		apiVersion:     "v1"
		catalogVersion: "` + mismatchAltVersion + `"
		fqn:            "testing.opmodel.dev/library-render/alt/resources/incomplete@v1"
		description:    "Handled by a transformer whose output never becomes concrete"
	}
	spec: incomplete: note?: string
}

#module: {
	metadata: {
		name:       "twocat"
		modulePath: "testing.opmodel.dev/library-render/twocat@v0"
		version:    "0.1.0"
	}
	#config: {}
	#components: {
		hole: {
			#resources: (cat.#IncompleteResource.metadata.fqn): cat.#IncompleteResource
			spec: incomplete: note: "never concrete"
		}` + alt + `
	}
}

values: {}
`,
	})
	return filepath.Join(root, "instance")
}

// altCatalogDir returns a registry folder that holds the committed fixture
// registry and, beside it, the fixture catalog as a second catalog `alt` on
// core 1: the same file with every identity under `alt` in place of `cat`, so
// that the two catalogs list no contract key in common. The registry helper of
// the core 2 copy then serves its copy on core 2 without a collision of
// contract keys. The helper's own form of a copy at a second path keeps the
// package clause and the contract keys of the source, which a platform that
// enables both catalogs cannot import or build.
func altCatalogDir(t *testing.T) string {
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

// twoCatalogs serves the fixture catalog on core 1 and the second catalog
// `alt` as a copy on core 2, and registers both, the copy with the given
// enable flag.
func twoCatalogs(t *testing.T, name string, altEnabled bool) (*kernel.Kernel, *platform.Platform) {
	t.Helper()
	return mismatchPlatform(t, name, altCatalogDir(t),
		registrytest.Coordinate{Path: mismatchAltPath, Version: mismatchOnCore1},
		registrytest.Coordinate{Path: mismatchAltPath, Version: mismatchAltVersion},
		platformmodule.Entry{Path: mismatchCatKey, Version: mismatchOnCore1, Enable: true},
		platformmodule.Entry{Path: mismatchAltKey, Version: mismatchAltVersion, Enable: altEnabled})
}

// TestRenderCoreMismatch_OnlyPairsOfTheCatalogOnAnotherCoreMajorAreNamed pins
// the scenario "Only the pairs of the catalog on another core major are
// named": two enabled catalogs, one on each core major, one failed pair for
// each.
func TestRenderCoreMismatch_OnlyPairsOfTheCatalogOnAnotherCoreMajorAreNamed(t *testing.T) {
	k, plat := twoCatalogs(t, "mismatch-two", true)
	inst, err := k.AcquireInstanceFromDir(context.Background(), twoCatalogInstance(t, true))
	require.NoError(t, err)

	_, err = renderMismatch(t, k, plat, inst)

	require.Error(t, err)
	var mm *oerrors.CatalogCoreMismatchError
	require.ErrorAs(t, err, &mm, "the error holds one core major mismatch error")
	assert.Equal(t, mismatchAltKey, mm.Catalog, "it names the second catalog")
	assert.Equal(t, []string{mismatchCoreTwo}, mm.CatalogCore)
	require.Len(t, mm.Failed, 1, "it holds the transform error of its pair only")
	assert.Equal(t, mismatchAltTx+mismatchIncomplete+mismatchAltVersion, mm.Failed[0].Transformer)

	beside := transformErrorsOutsideMismatch(err)
	require.Len(t, beside, 1, "the transform error of the first catalog stands beside the mismatch error")
	assert.Equal(t, mismatchTransformer+mismatchIncomplete+mismatchOnCore1, beside[0].Transformer)
}

// TestRenderCoreMismatch_DisabledCatalogOnAnotherCoreMajorChangesNothing pins
// the scenario "A disabled catalog on another core major changes nothing". It
// guards the behaviour of today: the enabled catalog is on core 1 and the
// disabled one on core 2.
func TestRenderCoreMismatch_DisabledCatalogOnAnotherCoreMajorChangesNothing(t *testing.T) {
	k, plat := twoCatalogs(t, "mismatch-disabled", false)

	t.Run("an instance whose pairs are all concrete renders", func(t *testing.T) {
		inst := acquireRenderInstance(t, k, "instance")

		res, err := renderMismatch(t, k, plat, inst)

		require.NoError(t, err)
		assert.Len(t, res.Compiled, 3)
	})

	t.Run("a failed pair of the enabled catalog is a transform error", func(t *testing.T) {
		inst, err := k.AcquireInstanceFromDir(context.Background(), twoCatalogInstance(t, false))
		require.NoError(t, err)

		_, err = renderMismatch(t, k, plat, inst)

		require.Error(t, err)
		var terr *oerrors.TransformError
		require.ErrorAs(t, err, &terr)
		assert.Equal(t, mismatchTransformer+mismatchIncomplete+mismatchOnCore1, terr.Transformer)
		requireNoMismatch(t, err)
	})
}
