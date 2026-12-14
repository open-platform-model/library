package kernel_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/module"
)

func TestKernel_ValidateConfigDetailed_ZeroValueSourceIsNoOp(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int & >0 }`)
	require.NoError(t, schema.Err())

	err := k.ValidateConfigDetailed(schema, []kernel.Source{{Origin: "none"}})
	require.NoError(t, err, "a source carrying no payload MUST be treated as 'no values' and succeed")
}

// config-validation spec, "Empty inputs short-circuit to success": a zero
// schema is "no values supplied", so even a source that a schema would
// refuse gives nil, since no validation runs.
func TestKernel_ValidateConfigDetailed_ZeroSchemaIsNoOp(t *testing.T) {
	k := kernel.New()
	src := mustSource(t, k, "values.cue", `{ replicas: -1 }`)

	require.NoError(t, k.ValidateConfigDetailed(cue.Value{}, []kernel.Source{src}))
}

func TestKernel_ValidateConfigDetailed_SchemaErrorReturnsCueError(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int & >0 }`)
	require.NoError(t, schema.Err())
	bad := mustSource(t, k, "bad.cue", `{ replicas: -1 }`)

	vErr := k.ValidateConfigDetailed(schema, []kernel.Source{bad})
	require.Error(t, vErr)
	// Error MUST be walkable as a CUE error tree.
	require.NotEmpty(t, cueerrors.Errors(vErr), "validation error MUST yield at least one cueerrors.Error")
}

func TestKernel_ValidateConfigDetailed_FieldNotAllowed(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`close({ replicas: int })`)
	require.NoError(t, schema.Err())
	stray := mustSource(t, k, "stray.cue", `{ replicas: 1, stray: "x" }`)

	vErr := k.ValidateConfigDetailed(schema, []kernel.Source{stray})
	require.Error(t, vErr, "field outside the closed schema MUST surface")
}

func TestKernel_ValidateConfigDetailed_MissingRequiredFieldFails(t *testing.T) {
	k := kernel.New()
	// Schema requires both `replicas` and `name` to be concrete.
	schema := cuecontext.New().CompileString(`{ replicas: int & >0, name: string }`)
	require.NoError(t, schema.Err())
	// Only `replicas` is set; `name` is missing.
	partial := mustSource(t, k, "partial.cue", `{ replicas: 3 }`)

	err := k.ValidateConfigDetailed(schema, []kernel.Source{partial})
	require.Error(t, err, "the one public primitive is concrete-only: a missing required field MUST fail")
}

func TestKernel_ValidateConfigDetailed_EmptySourcesReturnsNil(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int & >0 }`)
	require.NoError(t, schema.Err())

	err := k.ValidateConfigDetailed(schema, nil)
	require.NoError(t, err, "empty sources MUST return a nil error")
}

func TestKernel_ValidateConfigDetailed_SingleSourceSuccess(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int & >0 }`)
	require.NoError(t, schema.Err())
	v := mustSource(t, k, "user.cue", `replicas: 3`)

	vErr := k.ValidateConfigDetailed(schema, []kernel.Source{v})
	require.NoError(t, vErr)
}

func TestKernel_ValidateConfigDetailed_TwoSourceUnifySuccess(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int & >0, image: string }`)
	require.NoError(t, schema.Err())

	a := mustSource(t, k, "defaults.cue", `replicas: 1`)
	b := mustSource(t, k, "user.cue", `image: "nginx"`)

	// Both schema fields have a type and no value, so the check passes only
	// when the merged value holds a field of each source.
	require.NoError(t, k.ValidateConfigDetailed(schema, []kernel.Source{a, b}))

	// The expected value as one more source: an equal value unifies, another
	// value is refused as a conflict.
	expect := mustSource(t, k, "expect.cue", `replicas: 1`)
	require.NoError(t, k.ValidateConfigDetailed(schema, []kernel.Source{a, b, expect}), "the merged replicas is 1")
}

func TestKernel_ValidateConfigDetailed_ConflictSurfacesBothPositions(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int & >0 }`)
	require.NoError(t, schema.Err())

	a := mustSource(t, k, "a.cue", `replicas: 3`)
	b := mustSource(t, k, "b.cue", `replicas: 5`)

	vErr := k.ValidateConfigDetailed(schema, []kernel.Source{a, b})
	require.Error(t, vErr, "conflicting concrete values MUST fail")

	filenames := map[string]bool{}
	for _, ce := range cueerrors.Errors(vErr) {
		for _, pos := range cueerrors.Positions(ce) {
			if pos.IsValid() {
				filenames[pos.Filename()] = true
			}
		}
	}
	assert.True(t, filenames["a.cue"], "diagnostics MUST cite the originating Source.Origin (a.cue)")
	assert.True(t, filenames["b.cue"], "diagnostics MUST cite the originating Source.Origin (b.cue)")
}

// The composition tests below cover what the retired typed wrappers
// (ValidateModuleValues* / ValidateInstanceValues*) used to: resolving
// #config via the ConfigSchema() accessors and handing it to the primitive.

// configFixture is a minimal Module + Instance pair sharing one #config
// schema (replicas: int & >0, name: string), built as bare values in a
// context of the test's own: the ConfigSchema() accessors read Package only,
// so no source, registry or platform is involved, and the kernel compiles
// the sources it validates in the schema's context.
type configFixture struct {
	mod  *module.Module
	inst *module.Instance
}

func newConfigFixture(t *testing.T) configFixture {
	t.Helper()
	ctx := cuecontext.New()

	modPkg := ctx.CompileString(`
kind: "Module"
metadata: {
	name: "demo-mod"
	modulePath: "example.com/m"
	version: "1.0.0"
	fqn: "example.com/m/demo-mod:1.0.0"
	uuid: "11111111-1111-1111-1111-111111111111"
}
#config: {
	replicas: int & >0
	name: string
}
`)
	require.NoError(t, modPkg.Err())

	instPkg := ctx.CompileString(`
kind: "ModuleInstance"
metadata: { name: "demo", namespace: "ns", uuid: "u-inst" }
#module: {
	kind: "Module"
	metadata: {
		name: "demo-mod"
		modulePath: "example.com/m"
		version: "1.0.0"
		fqn: "example.com/m/demo-mod:1.0.0"
		uuid: "11111111-1111-1111-1111-111111111111"
	}
	#config: {
		replicas: int & >0
		name: string
	}
}
components: {}
`)
	require.NoError(t, instPkg.Err())

	return configFixture{
		mod: &module.Module{
			Metadata: &module.ModuleMetadata{
				Name:       "demo-mod",
				ModulePath: "example.com/m",
				Version:    "1.0.0",
				FQN:        "example.com/m/demo-mod:1.0.0",
				UUID:       "11111111-1111-1111-1111-111111111111",
			},
			Package: modPkg,
		},
		inst: &module.Instance{
			Metadata: &module.InstanceMetadata{Name: "demo", Namespace: "ns", UUID: "u-inst"},
			Package:  instPkg,
		},
	}
}

func TestKernel_ValidateConfigDetailed_ComposedWithModuleConfigSchema(t *testing.T) {
	k := kernel.New()
	f := newConfigFixture(t)

	values := mustSource(t, k, "values.cue", `{ replicas: 3, name: "demo" }`)
	err := k.ValidateConfigDetailed(f.mod.ConfigSchema(), []kernel.Source{values})
	require.NoError(t, err)

	bad := mustSource(t, k, "bad.cue", `{ replicas: -1, name: "demo" }`)
	vErr := k.ValidateConfigDetailed(f.mod.ConfigSchema(), []kernel.Source{bad})
	require.Error(t, vErr)

	// Only replicas set; name missing — the concrete check flags it.
	partial := mustSource(t, k, "partial.cue", `{ replicas: 3 }`)
	fullErr := k.ValidateConfigDetailed(f.mod.ConfigSchema(), []kernel.Source{partial})
	require.Error(t, fullErr, "concrete check MUST flag missing required field")

	// Layered: two sources together satisfy the schema.
	a := mustSource(t, k, "defaults.cue", `replicas: 1`)
	b := mustSource(t, k, "user.cue", `name: "prod"`)
	vErr = k.ValidateConfigDetailed(f.mod.ConfigSchema(), []kernel.Source{a, b})
	require.NoError(t, vErr)
}

func TestKernel_ValidateConfigDetailed_ComposedWithInstanceConfigSchema(t *testing.T) {
	k := kernel.New()
	f := newConfigFixture(t)

	values := mustSource(t, k, "values.cue", `{ replicas: 3, name: "demo" }`)
	err := k.ValidateConfigDetailed(f.inst.ConfigSchema(), []kernel.Source{values})
	require.NoError(t, err)

	a := mustSource(t, k, "a.cue", `replicas: 2`)
	b := mustSource(t, k, "b.cue", `name: "inst"`)
	vErr := k.ValidateConfigDetailed(f.inst.ConfigSchema(), []kernel.Source{a, b})
	require.NoError(t, vErr)
}

// config-validation spec, "Positions survive compilation at use": a source
// carrying bytes that violate the schema on their third line is compiled in
// the schema value's own context when it is used, and the error is reported
// at Origin, line 3. The schema is built in a context of the test's own: the
// attribution property rests on the filename travelling with the bytes, not
// on which context compiled them.
func TestKernel_ValidateConfigDetailed_ViolationPositionedAtOriginLine(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int & >0, name: string }`)
	require.NoError(t, schema.Err())

	const origin = "/values/user.cue"
	data := []byte("name: \"demo\"\n// the violation is on the next line\nreplicas: -1\n")
	src := kernel.Source{Origin: origin, Data: data}

	vErr := k.ValidateConfigDetailed(schema, []kernel.Source{src})
	require.Error(t, vErr)

	var positions []string
	atOriginLine3 := false
	for _, ce := range cueerrors.Errors(vErr) {
		for _, pos := range cueerrors.Positions(ce) {
			if !pos.IsValid() {
				continue
			}
			positions = append(positions, pos.String())
			if pos.Filename() == origin && pos.Line() == 3 {
				atOriginLine3 = true
			}
		}
	}
	assert.True(t, atOriginLine3, "the violation is positioned at %s:3; positions: %v", origin, positions)
}

// A validation failure is matched by type, through any number of %w wraps,
// and the marker changes neither the text nor what the CUE helpers see.
func TestKernel_ValidateConfigDetailed_FailureIsTyped(t *testing.T) {
	k := kernel.New()
	for name, tc := range map[string]struct{ schema, values string }{
		"constraint":      {`{ replicas: int & >0 }`, `{ replicas: -1 }`},
		"disallowed":      {`close({ replicas: int })`, `{ replicas: 1, stray: "x" }`},
		"not concrete":    {`{ replicas: int & >0, name: string }`, `{ replicas: 3 }`},
		"several at once": {`close({ replicas: int & >0, name: string })`, `{ replicas: -1, stray: "x" }`},
	} {
		t.Run(name, func(t *testing.T) {
			schema := cuecontext.New().CompileString(tc.schema)
			require.NoError(t, schema.Err())
			src := mustSource(t, k, "values.cue", tc.values)

			vErr := k.ValidateConfigDetailed(schema, []kernel.Source{src})
			require.Error(t, vErr)
			wrapped := fmt.Errorf("module %q: %w", "demo", fmt.Errorf("values: %w", vErr))

			var cve *oerrors.ConfigValidationError
			require.True(t, errors.As(wrapped, &cve), "want *ConfigValidationError, got %T: %v", vErr, vErr)
			require.Error(t, cve.Err, "the marker carries the CUE error tree")
			assert.Equal(t, cve.Err.Error(), vErr.Error(), "the marker does not reword the tree")

			tree := cueerrors.Errors(cve.Err)
			require.NotEmpty(t, tree)
			assert.Equal(t, tree, cueerrors.Errors(vErr), "the returned error walks to the same CUE errors, in order")
			assert.Equal(t, tree, cueerrors.Errors(wrapped), "and so does a wrapped one")
			assert.Equal(t, cueerrors.Details(cve.Err, nil), cueerrors.Details(wrapped, nil), "printing is unchanged")
		})
	}
}

// A source that does not compile is not a statement about the values against
// the schema (a file-backed source can fail on a registry), so it is returned
// without the marker.
func TestKernel_ValidateConfigDetailed_CompileFailureIsNotMarked(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int }`)
	require.NoError(t, schema.Err())
	src := kernel.Source{Origin: "broken.cue", Data: []byte(`{ replicas: `)}

	vErr := k.ValidateConfigDetailed(schema, []kernel.Source{src})
	require.Error(t, vErr)
	var cve *oerrors.ConfigValidationError
	assert.False(t, errors.As(vErr, &cve), "a compile failure is not a validation failure: %v", vErr)
}

func TestKernel_ValidateConfigDetailed_SuccessReturnsNoMarker(t *testing.T) {
	k := kernel.New()
	schema := cuecontext.New().CompileString(`{ replicas: int & >0 }`)
	require.NoError(t, schema.Err())

	err := k.ValidateConfigDetailed(schema, []kernel.Source{mustSource(t, k, "ok.cue", `{ replicas: 2 }`)})
	require.NoError(t, err, "a nil validation result must stay a nil error, never a typed nil")
}

// config-validation spec, "Errors carry source positions when filename was
// set at compile time": a disallowed field is reported with the source's
// Origin as its primary position, and each per-branch error of a
// disjunction that a source fails names the source's Origin. The summary
// error of the disjunction may carry no position.
func TestKernel_ValidateConfigDetailed_PositionsNameTheSource(t *testing.T) {
	k := kernel.New()
	const origin = "/values/user.cue"

	t.Run("a disallowed field at the primary position", func(t *testing.T) {
		schema := cuecontext.New().CompileString(`close({ replicas: int })`)
		require.NoError(t, schema.Err())
		src := mustSource(t, k, origin, "replicas: 1\nstray: \"x\"\n")

		vErr := k.ValidateConfigDetailed(schema, []kernel.Source{src})
		var cve *oerrors.ConfigValidationError
		require.ErrorAs(t, vErr, &cve)

		var disallowed []cueerrors.Error
		for _, ce := range cueerrors.Errors(vErr) {
			if msg, _ := ce.Msg(); msg == "field not allowed" {
				disallowed = append(disallowed, ce)
			}
		}
		require.Len(t, disallowed, 1, "one disallowed field: %v", vErr)
		pos := disallowed[0].Position()
		assert.Equal(t, origin, pos.Filename(), "the primary position names the Origin")
		assert.Equal(t, 2, pos.Line(), "the stray field is on line 2")
	})

	t.Run("each branch of a failed disjunction", func(t *testing.T) {
		schema := cuecontext.New().CompileString(`{ mode: "a" | "b" }`)
		require.NoError(t, schema.Err())
		src := mustSource(t, k, origin, `mode: "c"`)

		vErr := k.ValidateConfigDetailed(schema, []kernel.Source{src})
		var cve *oerrors.ConfigValidationError
		require.ErrorAs(t, vErr, &cve)

		branches := 0
		for _, ce := range cueerrors.Errors(vErr) {
			if msg, _ := ce.Msg(); strings.Contains(msg, "empty disjunction") {
				continue
			}
			branches++
			var filenames []string
			for _, p := range cueerrors.Positions(ce) {
				filenames = append(filenames, p.Filename())
			}
			assert.Contains(t, filenames, origin, "a branch error names the Origin: %v", ce)
		}
		assert.Equal(t, 2, branches, "one error per branch of \"a\" | \"b\": %v", vErr)
	})
}
