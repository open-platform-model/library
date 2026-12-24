package kernel_test

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/internal/schematest"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/schema"
)

// kernel-runtime spec, "Default construction": a Kernel holds a schema cache
// and nothing else that evaluates; construction creates no cue.Context.
func TestNew_Default(t *testing.T) {
	k := kernel.New()
	require.NotNil(t, k)
	require.NotNil(t, k.SchemaCache(), "default Kernel owns a schema cache")
	assert.Empty(t, k.SchemaCache().ResolvedVersion(), "construction evaluates nothing")
}

// kernel-runtime spec, "No context accessor": no exported method of Kernel
// returns or accepts a *cue.Context. The build context is created per
// operation and reachable only through the values an operation returns.
func TestKernel_NoContextAccessor(t *testing.T) {
	kt := reflect.TypeOf(&kernel.Kernel{})
	ctxType := reflect.TypeFor[*cue.Context]()
	for i := range kt.NumMethod() {
		m := kt.Method(i)
		for j := range m.Type.NumIn() {
			assert.NotEqual(t, ctxType, m.Type.In(j), "%s accepts a *cue.Context", m.Name)
		}
		for j := range m.Type.NumOut() {
			assert.NotEqual(t, ctxType, m.Type.Out(j), "%s returns a *cue.Context", m.Name)
		}
	}
	_, found := kt.MethodByName("CueContext")
	assert.False(t, found, "*kernel.Kernel must not expose CueContext")
}

// stubSchemaLoader is a [schema.Loader] that never touches a registry; it
// records the calls the Cache makes so a test can prove which loader ran.
type stubSchemaLoader struct{ calls *int }

func (s stubSchemaLoader) Load(ctx *cue.Context) (cue.Value, error) {
	*s.calls++
	return ctx.CompileString(`#ModuleInstance: {}`), nil
}

// unsetRegistry removes CUE_REGISTRY from the process environment for the
// duration of the test (t.Setenv registers the restore) and points the CUE
// module cache at an empty directory, so schema resolution must reach a
// registry rather than a warm cache entry.
func unsetRegistry(t *testing.T) {
	t.Helper()
	t.Setenv("CUE_REGISTRY", "")
	require.NoError(t, os.Unsetenv("CUE_REGISTRY"))
	t.Setenv("CUE_CACHE_DIR", t.TempDir())
}

// kernel-runtime spec, "Registry option seeds the schema loader": absent
// WithSchemaLoader, the schema cache resolves through the kernel's registry
// mapping rather than the process environment. The mapping is proved by the
// host it names — an unseeded loader would fall back to CUE's own default.
func TestNew_RegistryOptionSeedsSchemaLoader(t *testing.T) {
	unsetRegistry(t)

	k := kernel.New(kernel.WithRegistry("opmodel.dev=localhost:1+insecure"))
	_, err := k.SchemaCache().Get()
	require.Error(t, err, "the seeded mapping serves nothing, so the fetch must fail through it")
	assert.Contains(t, err.Error(), "localhost:1", "the kernel's mapping, not the process environment, resolved the schema")
	assert.Empty(t, os.Getenv("CUE_REGISTRY"), "the process environment is not mutated")
}

// kernel-runtime spec, "Construction with options": an explicit schema
// loader wins over the registry-seeded default in either option order.
func TestNew_ExplicitSchemaLoaderWinsInEitherOrder(t *testing.T) {
	unsetRegistry(t)

	orders := map[string][]kernel.Option{
		"loader first":   nil,
		"registry first": nil,
	}
	calls := 0
	stub := stubSchemaLoader{calls: &calls}
	orders["loader first"] = []kernel.Option{kernel.WithSchemaLoader(stub), kernel.WithRegistry("opmodel.dev=localhost:1+insecure")}
	orders["registry first"] = []kernel.Option{kernel.WithRegistry("opmodel.dev=localhost:1+insecure"), kernel.WithSchemaLoader(stub)}

	for name, opts := range orders {
		t.Run(name, func(t *testing.T) {
			before := calls
			k := kernel.New(opts...)
			v, err := k.SchemaCache().Get()
			require.NoError(t, err, "the explicit loader never contacts the unreachable mapping")
			assert.True(t, v.LookupPath(cue.ParsePath("#ModuleInstance")).Exists())
			assert.Equal(t, before+1, calls, "the explicit loader ran")
		})
	}
}

func TestKernel_ValidateConfigDetailed_HappyPath(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int & >0, name: string }`)
	require.NoError(t, schema.Err())
	values := mustSource(t, k, "values.cue", `{ replicas: 3, name: "demo" }`)

	// The schema gives both fields a type and no value, so the check passes
	// only when the source sets them.
	require.NoError(t, k.ValidateConfigDetailed(schema, []kernel.Source{values}))

	// The expected value as one more source: an equal value unifies, another
	// value is refused as a conflict.
	expect := mustSource(t, k, "expect.cue", `name: "demo"`)
	require.NoError(t, k.ValidateConfigDetailed(schema, []kernel.Source{values, expect}), "the merged name is demo")
}

// config-validation spec, "The method returns one result", and
// kernel-runtime spec, "ValidateConfigDetailed is a kernel method" and "A
// held value keeps its operation's runtime alive": the method takes the
// schema and the sources and no option, and hands back an error and nothing
// else, so a caller that has validated values holds no value from the call.
func TestKernel_ValidateConfigDetailed_ReturnsOnlyAnError(t *testing.T) {
	m, ok := reflect.TypeOf(&kernel.Kernel{}).MethodByName("ValidateConfigDetailed")
	require.True(t, ok, "*kernel.Kernel exports ValidateConfigDetailed")

	mt := m.Type
	require.Equal(t, 3, mt.NumIn(), "the receiver, the schema and the sources: %s", mt)
	assert.Equal(t, reflect.TypeFor[cue.Value](), mt.In(1), "the schema is a cue.Value")
	assert.Equal(t, reflect.TypeFor[[]kernel.Source](), mt.In(2), "the sources are a []kernel.Source")
	assert.False(t, mt.IsVariadic(), "the method accepts no option arguments")

	require.Equal(t, 1, mt.NumOut(), "the method has exactly one result: %s", mt)
	assert.Equal(t, reflect.TypeFor[error](), mt.Out(0), "the one result is an error")
}

// config-validation spec, "No single-value or partial variant is exported":
// the package declares none of the retired validation identifiers. The
// method set of Kernel is pinned by TestKernel_ExportedSurface; this reads
// the package-level declarations of the non-test files.
func TestKernel_NoValidationVariantExported(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	fset := token.NewFileSet()
	declared := map[string]bool{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		require.NoError(t, err)
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					declared[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						declared[s.Name.Name] = true
					case *ast.ValueSpec:
						for _, n := range s.Names {
							declared[n.Name] = true
						}
					}
				}
			}
		}
	}
	require.True(t, declared["New"], "the parse reached the package's declarations")
	for _, retired := range []string{"ValidateConfig", "ValidateConfigPartial", "ValidateOption", "Partial"} {
		assert.False(t, declared[retired], "opm/kernel must not declare %s", retired)
	}
}

// Instance processing is kernel-internal; its behaviour (concreteness on
// the built spec, metadata decoding, Source stamped) is covered through the
// acquirers in acquire_test.go and synth_test.go.

// --- Goroutine-safety regression: N goroutines drive the acquire path on
// ONE Kernel (kernel-runtime spec, "Concurrent acquisitions on one Kernel").
// With -race enabled, this confirms every operation builds in a context of
// its own and nothing on the Kernel is shared between them. Every acquire
// verb that takes a directory is in the loop, the catalog one included
// (catalog-acquisition spec: "each SHALL build in a cue.Context created for
// the call, per ADR-007") — a verb left out of it is a verb whose per-call
// context is documented and unchecked. The render side
// of the same claim (Render shares nothing, enhancement 0019) is
// TestRender_ConcurrentKernelsShareNothing in render_test.go.

func TestKernel_GoroutineIsolation(t *testing.T) {
	const n = 8
	dir := schematest.WriteModuleDir(t, `
package mod
kind: "Module"
metadata: {
	name:       "demo"
	modulePath: "example.com/modules"
	version:    "0.1.0"
}
`)
	instDir := schematest.WriteInstanceDir(t, `
package instance
kind: "ModuleInstance"
metadata: {
	name: "demo"
	namespace: "ns"
}
#module: {kind: "Module"}
values: {replicas: 3}
`)
	catDir := schematest.WriteCatalogDir(t, `
package cat
kind: "Catalog"
metadata: {
	modulePath: "example.com/catalogs/demo@v1"
	version:    "1.0.0"
}
`)

	k := kernel.New() // one Kernel, shared by every goroutine
	var wg sync.WaitGroup
	errCh := make(chan error, n)
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := context.Background()

			mod, err := k.AcquireModuleFromDir(ctx, dir)
			if err != nil {
				errCh <- err
				return
			}
			if !mod.Package.Exists() {
				errCh <- errors.New("module value does not exist")
				return
			}
			inst, err := k.AcquireInstanceFromDir(ctx, instDir)
			if err != nil {
				errCh <- err
				return
			}
			if inst.Metadata.Name != "demo" {
				errCh <- errors.New("instance metadata not decoded")
				return
			}
			cat, err := k.AcquireCatalogFromDir(ctx, catDir)
			if err != nil {
				errCh <- err
				return
			}
			if cat.Metadata.Version != "1.0.0" {
				errCh <- errors.New("catalog metadata not decoded")
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		require.NoError(t, err)
	}
}

// kernel-runtime spec, "Artifacts cross Kernels": a module acquired with one
// Kernel, synthesized into an instance with a second, rendered with a third
// against a platform acquired with a fourth produces the same objects as the
// same sequence on one Kernel. Every verb reads only Metadata and Source from
// its inputs (Render also reads, read-only, whether the platform's Package
// carries #contracts.providedBy), and nothing is built into an input's
// context, so the context an input was built in is irrelevant to the
// operation that consumes it.
func TestKernel_ArtifactsCrossKernels(t *testing.T) {
	mapping := registrytest.NewRegistryFromDir(t, renderFixtureDir(t, "registry"), renderPrefix)
	ctx := context.Background()
	values := `{image: "nginx:1.27", replicas: 3}`

	renderWith := func(t *testing.T, acquireMod, synth, acquirePlat, render *kernel.Kernel) []string {
		t.Helper()
		mod, err := acquireMod.AcquireModuleFromRegistry(ctx, renderModPath+"@v0", "v0.1.0")
		require.NoError(t, err)
		inst, err := synth.SynthesizeInstance(ctx, kernel.InstanceInput{
			Module:    mod,
			Name:      "web-synth",
			Namespace: "default",
			Values:    []kernel.Source{mustSource(t, synth, "values.cue", values)},
		})
		require.NoError(t, err)
		plat, err := acquirePlat.AcquirePlatformFromDir(ctx, renderFixtureDir(t, "platform"))
		require.NoError(t, err)
		res, err := render.Render(ctx, kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})
		require.NoError(t, err)
		return compiledSummary(t, res.Compiled)
	}

	one := kernel.New(kernel.WithRegistry(mapping))
	want := renderWith(t, one, one, one, one)
	assert.ElementsMatch(t, []string{
		"config/ConfigMap/app",
		"web/Deployment/web-synth-web",
		"web/Service/web-synth-web",
	}, want, "one Kernel renders the fixture's objects")

	newK := func() *kernel.Kernel { return kernel.New(kernel.WithRegistry(mapping)) }
	got := renderWith(t, newK(), newK(), newK(), newK())
	assert.ElementsMatch(t, want, got, "four Kernels render the same objects")
}

// kernel-runtime spec, "Concurrent acquisitions on one Kernel": several
// goroutines acquire and synthesize on one Kernel at the same time; every
// call succeeds with the sequential result and the race detector (task test
// runs this package under -race) reports nothing.
func TestKernel_ConcurrentAcquireAndSynth(t *testing.T) {
	k := newRenderKernel(t)
	ctx := context.Background()

	synthesize := func() (string, error) {
		mod, err := k.AcquireModuleFromRegistry(ctx, renderModPath+"@v0", "v0.1.0")
		if err != nil {
			return "", err
		}
		inst, err := k.SynthesizeInstance(ctx, kernel.InstanceInput{
			Module:    mod,
			Name:      "web-synth",
			Namespace: "default",
			Values:    []kernel.Source{mustSource(t, k, "values.cue", `{image: "nginx:1.27", replicas: 3}`)},
		})
		if err != nil {
			return "", err
		}
		plat, err := k.AcquirePlatformFromDir(ctx, renderFixtureDir(t, "platform"))
		if err != nil {
			return "", err
		}
		return inst.Metadata.UUID + " " + plat.Metadata.Name, nil
	}

	want, err := synthesize()
	require.NoError(t, err)

	const n = 8
	results := make([]string, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = synthesize()
		}()
	}
	wg.Wait()
	for i := range n {
		require.NoError(t, errs[i], "goroutine %d", i)
		assert.Equal(t, want, results[i], "goroutine %d", i)
	}
}

// TestKernel_ExportedSurface pins the exported method set of *kernel.Kernel
// as one exact list, so every absence the specs name is proved at once:
// no finalization step and no raw-load methods (kernel-runtime, "No
// finalization method on the Kernel", "No raw-load methods on the Kernel";
// enhancement 0019), none of the old pipeline's verbs, typed validation
// wrappers or the string source loader (single-build-render, "Old entry
// points are gone"; config-validation, "Single Kernel Validation Primitive"),
// no constructor wrappers (artifact-types, "No kernel constructor wrappers"),
// no value-only registry wrapper (registry-module-loading:
// AcquireModuleFromRegistry is the single entry point for a published module)
// and no CueContext accessor (kernel-owns-no-build-context). A method
// appearing or disappearing here is a deliberate act, not drift: the same
// change edits the literal. Test-only seams end in ForTest (export_test.go)
// and are filtered out.
func TestKernel_ExportedSurface(t *testing.T) {
	kt := reflect.TypeOf(&kernel.Kernel{})
	var got []string
	for i := range kt.NumMethod() {
		name := kt.Method(i).Name
		if strings.HasSuffix(name, "ForTest") {
			continue
		}
		got = append(got, name)
	}
	sort.Strings(got)
	want := []string{
		"AcquireCatalogFromDir",
		"AcquireCatalogFromRegistry",
		"AcquireInstanceFromDir",
		"AcquireModuleFromDir",
		"AcquireModuleFromRegistry",
		"AcquirePlatformFromDir",
		"IgnoredSourceFields",
		"LoadSourceFromBytes",
		"LoadSourceFromFile",
		"Render",
		"SchemaCache",
		"SourceJSON",
		"SynthesizeInstance",
		"ValidateConfigDetailed",
	}
	assert.Equal(t, want, got, "*kernel.Kernel exports exactly these methods; a surface change edits this list")
}

// TestKernel_ValuesEnterThroughSources pins the shapes a method list cannot:
// values are the variadic trailing kernel.Source argument of
// AcquireInstanceFromDir, not an option list (artifact-types, "No option type
// for values"); RenderInput carries no Values field, because values enter
// through the acquire verbs and SynthesizeInstance; and a Source is bytes plus
// an origin and nothing else, so it is bound to no context (config-validation,
// "Source struct shape").
func TestKernel_ValuesEnterThroughSources(t *testing.T) {
	kt := reflect.TypeOf(&kernel.Kernel{})
	acquire, ok := kt.MethodByName("AcquireInstanceFromDir")
	require.True(t, ok)
	require.True(t, acquire.Type.IsVariadic(), "values are variadic, not an option list")
	assert.Equal(t, reflect.TypeFor[kernel.Source](), acquire.Type.In(acquire.Type.NumIn()-1).Elem(),
		"the variadic trailing argument is kernel.Source")

	_, found := reflect.TypeOf(kernel.RenderInput{}).FieldByName("Values")
	assert.False(t, found, "RenderInput must not carry a Values field; values enter through the acquire verbs and SynthesizeInstance")
	_, found = reflect.TypeOf(kernel.Source{}).FieldByName("Name")
	assert.False(t, found, "Source carries no display label; Origin is the attribution key")

	// config-validation, "Source struct shape": a Source is bytes plus an
	// origin and nothing else, so it is bound to no context.
	st := reflect.TypeOf(kernel.Source{})
	assert.Equal(t, 2, st.NumField(), "Source exposes exactly Origin and Data")
	origin, ok := st.FieldByName("Origin")
	require.True(t, ok)
	assert.Equal(t, reflect.TypeFor[string](), origin.Type)
	data, ok := st.FieldByName("Data")
	require.True(t, ok)
	assert.Equal(t, reflect.TypeFor[[]byte](), data.Type)
	_, found = st.FieldByName("Value")
	assert.False(t, found, "Source carries no cue.Value; the kernel compiles Data where it is used")
}

// markerLoader is a schema.Loader that compiles a marker definition instead
// of resolving a registry, so a test can tell which loader backs a cache.
type markerLoader struct{ calls int }

func (l *markerLoader) Load(ctx *cue.Context) (cue.Value, error) {
	l.calls++
	return ctx.CompileString(`#Marker: true`), nil
}

// TestKernel_WithSchemaLoaderBacksTheCache pins the WithSchemaLoader option:
// the supplied Loader is what the kernel-owned cache resolves through, the
// cache memoizes one Load, and a nil Loader is ignored (the default
// OCILoader applies), so the option never yields a cache with no loader.
func TestKernel_WithSchemaLoaderBacksTheCache(t *testing.T) {
	ml := &markerLoader{}
	k := kernel.New(kernel.WithSchemaLoader(ml))
	require.NotNil(t, k.SchemaCache())

	val, err := k.SchemaCache().Get()
	require.NoError(t, err)
	assert.True(t, val.LookupPath(cue.ParsePath("#Marker")).Exists(), "the cache resolves through the supplied loader")
	_, err = k.SchemaCache().Get()
	require.NoError(t, err)
	assert.Equal(t, 1, ml.calls, "one Load per cache")

	var nilLoader schema.Loader
	k2 := kernel.New(kernel.WithSchemaLoader(nilLoader))
	require.NotNil(t, k2.SchemaCache(), "a nil loader is ignored, the default applies")
	assert.NotSame(t, k.SchemaCache(), k2.SchemaCache(), "one Cache per Kernel")
}
