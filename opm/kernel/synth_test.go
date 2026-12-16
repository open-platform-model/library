package kernel_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/module"
	"github.com/open-platform-model/library/opm/schema"
)

// newSynthKernel returns a fresh kernel.Kernel configured with the
// workspace-local CUE cache. Used by guard tests that fail before any synth
// build runs (so they need no published module).
func newSynthKernel(t *testing.T) *kernel.Kernel {
	t.Helper()
	schematest.SetEnv(t)
	return kernel.New()
}

// synthModuleFixture authors a #Module (bodyFields is the text after the
// metadata block) against the default core as an in-memory registry
// fixture, returning the module's major-free path and the fixture.
//
// Per core v2's identity rules (enhancement 0010), the module is published at its
// snake_case leaf, metadata.name IS that leaf, and metadata.modulePath is the
// full module path with the major suffix.
func synthModuleFixture(t *testing.T, name, version, bodyFields string) (string, registrytest.ModuleFixture) {
	t.Helper()

	snake := strings.ReplaceAll(name, "-", "_")
	metaPath := registrytest.UniquePath(t, "modules")
	modPath := metaPath + "/" + snake

	var file strings.Builder
	fmt.Fprintf(&file, "package %s\n\n", snake)
	file.WriteString("import core \"opmodel.dev/core@v1\"\n\n")
	file.WriteString("core.#Module\n")
	fmt.Fprintf(&file, "metadata: {\n\tname:       %q\n\tmodulePath: %q\n\tversion:    %q\n}\n", snake, modPath+"@v0", version)
	file.WriteString(bodyFields)

	return modPath, registrytest.ModuleFixture{Path: modPath, Version: version, File: file.String()}
}

// acquireSynthModule loads the published module back through
// Kernel.AcquireModuleFromRegistry, WITH source: synth builds the instance
// inside the module's own staged root, so the module must carry its source.
func acquireSynthModule(t *testing.T, k *kernel.Kernel, modPath, version string) *module.Module {
	t.Helper()
	mod, err := k.AcquireModuleFromRegistry(context.Background(), modPath+"@v0", "v"+version)
	require.NoErrorf(t, err, "acquiring published module %s@v%s", modPath, version)
	require.True(t, mod.HasSource(), "acquired module must carry staged source for synth")
	return mod
}

// publishSynthModule publishes a #Module (bodyFields is the text after the
// metadata block) to an in-memory registry against the default core,
// then returns a Kernel wired to that registry (plus opts) and the module
// loaded back through Kernel.AcquireModuleFromRegistry. This mirrors how a
// frontend acquires a module before synthesizing an instance: synthesis
// imports the module by its registry path, so the module MUST be resolvable
// from a registry — a locally-built value no longer works.
func publishSynthModule(t *testing.T, name, version, bodyFields string, opts ...kernel.Option) (*kernel.Kernel, *module.Module) {
	t.Helper()
	k, mod, _ := publishSynthModuleAt(t, name, version, bodyFields, opts...)
	return k, mod
}

// publishSynthModuleAt is publishSynthModule that also returns the module's
// major-free path, for a test that authors a directory instance importing
// the same published module.
func publishSynthModuleAt(t *testing.T, name, version, bodyFields string, opts ...kernel.Option) (*kernel.Kernel, *module.Module, string) {
	t.Helper()

	modPath, fixture := synthModuleFixture(t, name, version, bodyFields)
	reg := registrytest.NewModuleRegistry(t, []registrytest.ModuleFixture{fixture}, nil)

	k := kernel.New(append([]kernel.Option{kernel.WithRegistry(reg)}, opts...)...)
	return k, acquireSynthModule(t, k, modPath, version), modPath
}

const kernelSynthConfigBody = "#components: {}\n#config: {sentinel: string | *\"ok\"}\ndebugValues: {sentinel: \"from-debug\"}\n"

func TestKernel_SynthesizeInstance_HappyPath(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0", kernelSynthConfigBody)

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
		Values:    []kernel.Source{mustSource(t, k, "values.cue", `sentinel: "from-values"`)},
	})
	require.NoError(t, err)
	require.NotNil(t, inst)

	assert.Equal(t, "myrel", inst.Metadata.Name)
	assert.Equal(t, "default", inst.Metadata.Namespace)
	assert.NotEmpty(t, inst.Metadata.UUID, "instance UUID must be schema-derived")
}

func TestKernel_SynthesizeInstance_NilModuleRejectedBeforeValidation(t *testing.T) {
	k := newSynthKernel(t)
	_, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Name:      "myrel",
		Namespace: "default",
	})
	require.Error(t, err)
	assert.True(t, errors.Is(err, oerrors.ErrMissingModule),
		"nil Module must be refused before any build, not by the concreteness check")
}

// instance-synthesis spec, "Subpackage module is refused": the synthesized
// package imports the module by its module path, which resolves to the
// module's root package, so a module acquired from a subdirectory cannot be
// synthesized. The refusal names the requirement and runs no build.
func TestKernel_SynthesizeInstance_SubpackageModuleRefused(t *testing.T) {
	k := newSynthKernel(t)
	root := writeTempModuleRoot(t, "sub", acquireModuleFixture)

	mod, err := k.AcquireModuleFromDir(context.Background(), filepath.Join(root, "sub"))
	require.NoError(t, err)
	require.Equal(t, "sub", mod.Source.Pkg)

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
	})
	require.Error(t, err)
	assert.Nil(t, inst)
	assert.Contains(t, err.Error(), "root package")
	assert.Contains(t, err.Error(), `"sub"`)

	// The refusal precedes the build: nothing in the message comes from CUE.
	assert.NotContains(t, err.Error(), "cannot find package")
}

func TestKernel_SynthesizeInstance_UnconcreteRejected(t *testing.T) {
	// Module declares a required #config field with no default. Omitting
	// Values means the kernel's concreteness check must fail.
	k, mod := publishSynthModule(t, "demo", "0.1.0",
		"#components: {}\n#config: {required!: string}\ndebugValues: {required: \"from-debug\"}\n")

	_, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
		// Values omitted; the schema's `required!: string` has no default,
		// so the concreteness check downstream MUST reject.
	})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "cannot find package",
		"failure must be the concreteness check, not module resolution")
}

// instance-synthesis spec, "Instance synthesis input": InstanceInput carries
// no schema cache — the Kernel's own is the only one — so a caller supplies
// identity and values and nothing else. schema-dispatch spec, "Synthesis on a
// pinned kernel loads no schema" and "The default kernel makes the instance
// on core major 1": the default loader pins an exact release of core major
// 1, so the core import major is read off the pin and the cache stays
// unloaded.
func TestKernel_SynthesizeInstance_PinnedKernelLoadsNoSchema(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0", kernelSynthConfigBody)

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
		Values:    []kernel.Source{mustSource(t, k, "values.cue", `sentinel: "from-values"`)},
	})
	require.NoError(t, err)
	require.NotNil(t, inst)

	_, found := reflect.TypeOf(kernel.InstanceInput{}).FieldByName("SchemaCache")
	assert.False(t, found, "InstanceInput carries no schema cache; the Kernel owns the only one")
	assert.Empty(t, k.SchemaCache().ResolvedVersion(), "a pinned kernel synthesizes without loading the schema")
	assert.Contains(t, synthesizedInstanceFile(t, inst), `"opmodel.dev/core@v1"`,
		"the synthesized package imports core at the pinned release's major")
}

// schema-dispatch spec, "The default kernel makes the instance on core major
// 1" and "Synthesis on a pinned kernel loads no schema": a kernel with the
// default loader synthesizes an instance of the served render module, whose
// dependency list holds opmodel.dev/core@v1; the synthesized package imports
// core at major 1, read off the default's pin with no schema load.
func TestKernel_SynthesizeInstance_DefaultKernelImportsCoreMajor1(t *testing.T) {
	k := newRenderKernel(t)
	inst := synthRenderInstance(t, k, "0.1.0")

	assert.Contains(t, synthesizedInstanceFile(t, inst), `"opmodel.dev/core@v1"`,
		"the default kernel makes the instance on core major 1")
	assert.Empty(t, k.SchemaCache().ResolvedVersion(), "a pinned kernel synthesizes without loading the schema")
}

// schema-dispatch spec, "A module without the core major of the kernel is
// refused with the name of the package": a kernel whose loader pins a release
// of core major 2 synthesizes an instance of the served render module, whose
// dependency list holds core at major 1 only. The kernel reads no core major
// of the module's imports and makes the instance on its own major, so the
// import fails to resolve in the module's dependency list, and no instance
// comes back. The pinned release is never resolved: the kernel reads only its
// major off the pin.
func TestKernel_SynthesizeInstance_ModuleWithoutTheKernelsCoreMajorIsRefused(t *testing.T) {
	mapping := registrytest.NewRegistryFromDir(t, renderFixtureDir(t, "registry"), renderPrefix)
	k := kernel.New(kernel.WithRegistry(mapping),
		kernel.WithSchemaLoader(schema.OCILoader{Module: "opmodel.dev/core@v2.0.0"}))
	ctx := context.Background()
	mod, err := k.AcquireModuleFromRegistry(ctx, renderModPath+"@v0", "v0.1.0")
	require.NoError(t, err)
	require.True(t, mod.HasSource())

	inst, err := k.SynthesizeInstance(ctx, kernel.InstanceInput{
		Module:    mod,
		Name:      "web-synth",
		Namespace: "default",
		Values:    []kernel.Source{mustSource(t, k, "values.cue", `{image: "nginx:1.27", replicas: 3}`)},
	})
	require.Error(t, err, "a module whose dependency list lacks the kernel's core major is refused")
	assert.Nil(t, inst)
	assert.Contains(t, err.Error(), "cannot find module providing package opmodel.dev/core@v2")
	assert.Empty(t, k.SchemaCache().ResolvedVersion(), "the pinned release is never resolved")

	var missing *oerrors.ModuleCoreMissingError
	require.True(t, errors.As(err, &missing), "errors.As extracts a *ModuleCoreMissingError, got %T: %v", err, err)
	assert.Equal(t, renderModPath+"@v0", missing.Module, "Module is the path of the module")
	assert.Equal(t, "opmodel.dev/core@v2", missing.Core, "Core is the package of the kernel's major")
}

// synthMissingCoreError synthesizes an instance of the served render module on
// a kernel whose loader pins core v2.0.0, a major that the module does not
// hold, and returns the refusal.
func synthMissingCoreError(t *testing.T) error {
	t.Helper()
	mapping := registrytest.NewRegistryFromDir(t, renderFixtureDir(t, "registry"), renderPrefix)
	k := kernel.New(kernel.WithRegistry(mapping),
		kernel.WithSchemaLoader(schema.OCILoader{Module: "opmodel.dev/core@v2.0.0"}))
	ctx := context.Background()
	mod, err := k.AcquireModuleFromRegistry(ctx, renderModPath+"@v0", "v0.1.0")
	require.NoError(t, err)
	require.True(t, mod.HasSource())

	inst, err := k.SynthesizeInstance(ctx, kernel.InstanceInput{
		Module:    mod,
		Name:      "web-synth",
		Namespace: "default",
		Values:    []kernel.Source{mustSource(t, k, "values.cue", `{image: "nginx:1.27", replicas: 3}`)},
	})
	require.Error(t, err)
	require.Nil(t, inst)
	return err
}

// schema-dispatch spec, "The missing-core error names the core paths that the
// module lists": the module lists core at major 1 only and the kernel pins
// major 2, so Listed holds exactly the major 1 path and Core is the major 2
// path.
func TestKernel_SynthesizeInstance_MissingCoreErrorNamesTheListedCore(t *testing.T) {
	err := synthMissingCoreError(t)

	var missing *oerrors.ModuleCoreMissingError
	require.True(t, errors.As(err, &missing), "errors.As extracts a *ModuleCoreMissingError, got %T: %v", err, err)
	assert.Equal(t, []string{"opmodel.dev/core@v1"}, missing.Listed)
	assert.Equal(t, "opmodel.dev/core@v2", missing.Core)
}

// schema-dispatch spec, "The missing-core error keeps the cause and its
// class": the same error still matches a *ResolutionError of the kind
// ResolutionImportUnprovided, and it is neither a *FetchError nor transient.
func TestKernel_SynthesizeInstance_MissingCoreErrorKeepsTheCauseAndItsClass(t *testing.T) {
	err := synthMissingCoreError(t)

	var missing *oerrors.ModuleCoreMissingError
	require.True(t, errors.As(err, &missing), "errors.As extracts a *ModuleCoreMissingError, got %T: %v", err, err)

	var res *oerrors.ResolutionError
	require.True(t, errors.As(err, &res), "errors.As extracts a *ResolutionError")
	assert.Equal(t, oerrors.ResolutionImportUnprovided, res.Kind)

	var fetch *oerrors.FetchError
	assert.False(t, errors.As(err, &fetch), "the error is not a *FetchError")
	assert.False(t, errors.Is(err, oerrors.ErrTransient), "the error is not transient")
}

// schema-dispatch spec, "Another failure of the synthesis keeps its error":
// GUARD, passes before the code. A default kernel and a module that lists
// core at major 1, with values that leave a required #config field unset,
// give an error that holds no *ModuleCoreMissingError.
func TestKernel_SynthesizeInstance_OtherFailureHoldsNoMissingCoreError(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0",
		"#components: {}\n#config: {required!: string}\ndebugValues: {required: \"from-debug\"}\n")

	_, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module: mod, Name: "myrel", Namespace: "default",
	})
	require.Error(t, err)

	var missing *oerrors.ModuleCoreMissingError
	assert.False(t, errors.As(err, &missing), "another failure of the synthesis keeps its own error, got %v", err)
}

// schema-dispatch spec, "Synthesis on a bare-major kernel resolves through
// the cache": a loader naming only the major has no release to read, so the
// kernel loads the schema once and derives the import major from what it
// resolved. Resolving the bare major reaches the public registry for the
// line's latest release, like the schema loader tests do.
func TestKernel_SynthesizeInstance_BareMajorKernelResolvesThroughCache(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0", kernelSynthConfigBody,
		kernel.WithSchemaLoader(schema.OCILoader{Module: "opmodel.dev/core@v1"}))

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
		Values:    []kernel.Source{mustSource(t, k, "values.cue", `sentinel: "from-values"`)},
	})
	require.NoError(t, err)
	require.NotNil(t, inst)

	resolved := k.SchemaCache().ResolvedVersion()
	assert.True(t, strings.HasPrefix(resolved, "v1."), "the cache resolved a v1 release, got %q", resolved)
	assert.Contains(t, synthesizedInstanceFile(t, inst), `"opmodel.dev/core@v1"`,
		"the synthesized package imports core at the resolved release's major")
}

// The kernel no longer checks the schema it resolved for #ModuleInstance
// before synthesizing: the core the module's own cue.mod resolves inside the
// build is the one the synthesized package imports, and a core lacking the
// definition fails there, at the import that needs it, with CUE's own error
// naming it. The stand-in core carries #Module (so the module acquires) and
// nothing else.
func TestKernel_SynthesizeInstance_CoreWithoutModuleInstanceFailsInBuild(t *testing.T) {
	const coreWithoutModuleInstance = `package core

#Module: {
	kind: "Module"
	metadata: {
		name!:       string
		modulePath!: string
		version!:    string
	}
	...
}
`
	modPath, fixture := synthModuleFixture(t, "demo", "0.1.0", kernelSynthConfigBody)
	reg := registrytest.NewRegistryWithCore(t, coreWithoutModuleInstance, fixture)
	k := kernel.New(kernel.WithRegistry(reg))
	mod := acquireSynthModule(t, k, modPath, "0.1.0")

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
		Values:    []kernel.Source{mustSource(t, k, "values.cue", `sentinel: "from-values"`)},
	})
	require.Error(t, err)
	assert.Nil(t, inst)
	assert.Contains(t, err.Error(), "#ModuleInstance", "the build names the missing definition")
	assert.False(t, errors.Is(err, oerrors.ErrSchemaUnavailable), "the failure is the build's, not a pre-build schema check")
	assert.Empty(t, k.SchemaCache().ResolvedVersion(), "no schema load ran")
}

// synthesizedInstanceFile returns the instance.cue synthesis staged for inst.
func synthesizedInstanceFile(t *testing.T, inst *module.Instance) string {
	t.Helper()
	require.NotNil(t, inst.Source)
	data, ok := inst.Source.Overlay[filepath.Join(inst.Source.Root, inst.Source.Pkg, "instance.cue")]
	require.True(t, ok, "the synthesized instance.cue is in the staged overlay")
	return string(data)
}

// instance-synthesis spec, "Required inputs validated": each missing required
// field wraps the sentinel that names it, before any build runs.
func TestKernel_SynthesizeInstance_MissingInputsWrapSentinels(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0", kernelSynthConfigBody)
	ctx := context.Background()

	sourceless, err := module.NewModuleFromValue(mod.Package)
	require.NoError(t, err)
	require.False(t, sourceless.HasSource())

	for name, tc := range map[string]struct {
		in       kernel.InstanceInput
		sentinel error
	}{
		"no module":    {kernel.InstanceInput{Name: "myrel", Namespace: "default"}, oerrors.ErrMissingModule},
		"no name":      {kernel.InstanceInput{Module: mod, Namespace: "default"}, oerrors.ErrMissingName},
		"no namespace": {kernel.InstanceInput{Module: mod, Name: "myrel"}, oerrors.ErrMissingNamespace},
		"no source":    {kernel.InstanceInput{Module: sourceless, Name: "myrel", Namespace: "default"}, oerrors.ErrMissingSource},
	} {
		t.Run(name, func(t *testing.T) {
			inst, err := k.SynthesizeInstance(ctx, tc.in)
			require.Error(t, err)
			assert.Nil(t, inst)
			assert.True(t, errors.Is(err, tc.sentinel), "want %v, got %v", tc.sentinel, err)
			assert.NotContains(t, err.Error(), "cannot find package", "the refusal precedes any build")
		})
	}
}

// instance-synthesis spec, "Layered values unify in order": a later source
// sets what an earlier one leaves open, and the merged stack reaches the
// synthesized package's values.
func TestKernel_SynthesizeInstance_LayeredSourcesUnifyInOrder(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0",
		"#components: {}\n#config: {image: string, replicas: int | *1}\ndebugValues: {}\n")

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
		Values: []kernel.Source{
			mustSource(t, k, "/values/base.cue", `image: "nginx:1.27"`),
			mustSource(t, k, "/values/prod.cue", `replicas: 3`),
		},
	})
	require.NoError(t, err)

	image, err := inst.Package.LookupPath(cue.ParsePath("values.image")).String()
	require.NoError(t, err)
	assert.Equal(t, "nginx:1.27", image, "the first source's field")
	replicas, err := inst.Package.LookupPath(cue.ParsePath("values.replicas")).Int64()
	require.NoError(t, err)
	assert.Equal(t, int64(3), replicas, "the second source's field")
}

// kernel-runtime spec, "SynthesizeInstance attributes a values violation to
// its source": the post-build #config check runs at the sources' own
// positions, so the error names the Origin rather than the rendered values
// file.
func TestKernel_SynthesizeInstance_ViolationAttributedToSource(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0",
		"#components: {}\n#config: {replicas: int | *1}\ndebugValues: {}\n")

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
		Values:    []kernel.Source{mustSource(t, k, "/values/bad.cue", `replicas: "three"`)},
	})
	require.Error(t, err)
	assert.Nil(t, inst)
	assert.Contains(t, err.Error(), "replicas")
	assert.True(t, positionsName(err, "/values/bad.cue"), "no position names the source: %v", err)
}

// kernel-runtime spec, "SynthesizeInstance uses the Kernel's cue.Context":
// the Kernel has no context to use. Two syntheses on one Kernel build in two
// contexts the method created, neither reachable through the Kernel, and
// each instance's Package pins its own; the module's Package (a third
// context, the acquire's) is never touched, so the instance carries no
// value from it.
func TestKernel_SynthesizeInstance_BuildsInItsOwnContext(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0", kernelSynthConfigBody)

	synthesize := func() *module.Instance {
		inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
			Module:    mod,
			Name:      "myrel",
			Namespace: "default",
			Values:    []kernel.Source{mustSource(t, k, "values.cue", `sentinel: "from-values"`)},
		})
		require.NoError(t, err)
		require.NotNil(t, inst)
		return inst
	}
	first := synthesize()
	second := synthesize()

	// Value.Context is deprecated for combining values, which is not what
	// happens here: it is read only to assert the lifetime rule.
	assert.NotSame(t, first.Package.Context(), second.Package.Context(), //nolint:staticcheck // lifetime assertion, not value combination
		"each synthesis builds in a context of its own")
	assert.NotSame(t, mod.Package.Context(), first.Package.Context(), //nolint:staticcheck // same
		"the module's context is the acquire's, not the synthesis's")
}

// instance-synthesis spec, "Synthesized instance carries the tree":
// SynthesizeInstance stamps the tree synthesis built onto
// Instance.Source — overlay mode, rooted at the module's staged root, with
// the synthesized package under the reserved subdirectory.
func TestKernel_SynthesizeInstance_CarriesSource(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0", kernelSynthConfigBody)

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
		Values:    []kernel.Source{mustSource(t, k, "values.cue", `sentinel: "from-values"`)},
	})
	require.NoError(t, err)
	require.NotNil(t, inst)

	require.NotNil(t, inst.Source, "synthesized instance must carry its staged tree")
	assert.Equal(t, mod.Source.Root, inst.Source.Root, "Root is the module's staged root")
	assert.Equal(t, "opm-synth-instance", inst.Source.Pkg, "Pkg is the reserved instance subdirectory")
	assert.Contains(t, inst.Source.Overlay, filepath.Join(inst.Source.Root, inst.Source.Pkg, "instance.cue"))
	assert.Contains(t, inst.Source.Overlay, filepath.Join(inst.Source.Root, inst.Source.Pkg, "values.cue"))
	assert.Contains(t, inst.Source.Overlay, filepath.Join(inst.Source.Root, "cue.mod", "module.cue"),
		"the module's own module file stays in the tree")
}

// The failure surface is unchanged: a synthesis that fails validation returns
// no instance, so there is nothing to stamp.
func TestKernel_SynthesizeInstance_FailureReturnsNoInstance(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0",
		"#components: {}\n#config: {required!: string}\ndebugValues: {required: \"from-debug\"}\n")

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module: mod, Name: "myrel", Namespace: "default",
	})
	require.Error(t, err)
	assert.Nil(t, inst)
}

// consumingConfigBody is a module whose one component reads #config.replicas,
// so a value that breaks #config there fails the instance build itself
// rather than only the check after it. A component's spec is closed over its
// resources, so the read goes through a hidden field.
const consumingConfigBody = "#config: {replicas: int | *1}\ndebugValues: {}\n" +
	"#components: foo: {metadata: name: \"foo\", _r: #config.replicas & int}\n"

// kernel-runtime spec, "SynthesizeInstance attributes a values conflict that
// fails the build": a value a component consumes breaks the synthesized
// build, not only the post-build check.
func TestKernel_SynthesizeInstance_BuildFailingViolation(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0", consumingConfigBody)

	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module:    mod,
		Name:      "myrel",
		Namespace: "default",
		Values:    []kernel.Source{mustSource(t, k, "/values/bad.cue", `replicas: "three"`)},
	})
	require.Error(t, err)
	assert.Nil(t, inst)
	assert.True(t, strings.HasPrefix(err.Error(), `Kernel.SynthesizeInstance: instance "myrel": `), "framing: %v", err)
	assert.Contains(t, err.Error(), "replicas")
	assert.True(t, positionsName(err, "/values/bad.cue"), "no position names the source: %v", err)
}

// failingComponentBody is a module whose component fails every instance
// build outside the namespace "elsewhere", a build without values included.
// #ctx is declared at file level so the body can reach core's; a component
// field set to two conflicting literals would fail the module itself, so
// acquisition would refuse it before synthesis runs.
const failingComponentBody = "#ctx: _\n#config: {replicas: int | *1}\ndebugValues: {}\n" +
	"#components: foo: {metadata: name: \"foo\", _n: #ctx.instance.namespace & \"elsewhere\"}\n"

// incompleteStackBody is a module with a required #config field and a
// component that fails the build for any replicas value of 5 or less, so
// values `replicas: 2` are clean but incomplete and the build fails for a
// reason the values do not explain.
const incompleteStackBody = "#config: {image: string, replicas: int | *1}\ndebugValues: {}\n" +
	"#components: foo: {metadata: name: \"foo\", _r: #config.replicas & >5}\n"

// kernel-runtime spec, "A build failure with clean values is returned
// unchanged": a build that fails for a reason other than the values keeps
// its own error, not the instance-framed values error.
func TestKernel_SynthesizeInstance_CleanValuesBuildErrorUnchanged(t *testing.T) {
	cases := map[string]string{
		"the component fails for every instance": failingComponentBody,
		// Without values the read is only incomplete, so a build without
		// values succeeds; the clean values then explain nothing.
		"the values-free build succeeds": "#config: {replicas: int | *1}\ndebugValues: {}\n" +
			"#components: foo: {metadata: name: \"foo\", _r: #config.replicas & >5}\n",
		// The values leave a required field unset. The attribution does not
		// require concreteness, so the missing field does not replace the
		// real build error.
		"the values are clean but incomplete": incompleteStackBody,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			k, mod := publishSynthModule(t, "demo", "0.1.0", body)

			inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
				Module:    mod,
				Name:      "myrel",
				Namespace: "default",
				Values:    []kernel.Source{mustSource(t, k, "/values/clean.cue", `replicas: 2`)},
			})
			require.Error(t, err)
			assert.Nil(t, inst)
			assert.True(t, strings.HasPrefix(err.Error(), "Kernel.SynthesizeInstance: "), "unframed error: %v", err)
			assert.Contains(t, err.Error(), "instance synthesis: building instance package")
			assert.NotContains(t, err.Error(), `instance "myrel": `)
		})
	}
}

// With no values to attribute, a failed build keeps its own error, whether
// the call passes no sources or only an empty one.
func TestKernel_SynthesizeInstance_NoValuesBuildErrorUnchanged(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0", failingComponentBody)

	for name, values := range map[string][]kernel.Source{
		"no sources":      nil,
		"an empty source": {{Origin: "/values/empty.cue"}},
	} {
		t.Run(name, func(t *testing.T) {
			inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
				Module: mod, Name: "myrel", Namespace: "default", Values: values,
			})
			require.Error(t, err)
			assert.Nil(t, inst)
			assert.True(t, strings.HasPrefix(err.Error(), "Kernel.SynthesizeInstance: "), "unframed error: %v", err)
			assert.Contains(t, err.Error(), "instance synthesis: building instance package")
			assert.NotContains(t, err.Error(), `instance "myrel": `)
		})
	}
}

// instance-synthesis spec, "A values conflict that fails the build is
// attributed identically": the same violating source, fed to both verbs
// for the same module, is reported at the source's Origin under each verb's
// own instance framing, and neither returns an instance.
func TestKernel_InstanceVerbs_AttributeABuildFailingConflictAlike(t *testing.T) {
	k, mod, modPath := publishSynthModuleAt(t, "demo", "0.1.0", consumingConfigBody)
	dir := writeImportedInstance(t, t.TempDir(), "authored.opmodel.dev/instance@v0", modPath, "0.1.0",
		"myrel", "default", "{}", nil)
	ctx := context.Background()
	bad := mustSource(t, k, "/values/bad.cue", `replicas: "three"`)

	synthesized, sErr := k.SynthesizeInstance(ctx, kernel.InstanceInput{
		Module: mod, Name: "myrel", Namespace: "default", Values: []kernel.Source{bad},
	})
	acquired, aErr := k.AcquireInstanceFromDir(ctx, dir, bad)

	for verb, got := range map[string]struct {
		inst *module.Instance
		err  error
	}{
		"Kernel.SynthesizeInstance":     {synthesized, sErr},
		"Kernel.AcquireInstanceFromDir": {acquired, aErr},
	} {
		require.Error(t, got.err, verb)
		assert.Nil(t, got.inst, verb)
		assert.True(t, strings.HasPrefix(got.err.Error(), verb+`: instance "myrel": `), "framing: %v", got.err)
		assert.Contains(t, got.err.Error(), "replicas", verb)
		assert.True(t, positionsName(got.err, "/values/bad.cue"), "%s: no position names the source: %v", verb, got.err)
	}
}
