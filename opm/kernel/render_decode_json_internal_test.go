package kernel

import (
	"errors"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
)

// The decode step turns the output of each matched pair into Compiled values
// that carry the JSON of the object (single-build-render spec, "Each rendered
// object is its JSON export"). Two cases cannot be reached by a render, so the
// tests hand the decode step values that they build themselves: a number
// literal, and a value that passes no export. The expected JSON in each test
// is a literal written from the spec, never read back from the code.

func compileOutput(t *testing.T, src string) cue.Value {
	t.Helper()
	v := cuecontext.New().CompileString(src)
	require.NoError(t, v.Err())
	return v
}

var jsonTestPair = RenderPair{Component: "web", Transformer: "example.com/tx/deployment@1.0.0"}

func jsonOf(objs []*Compiled) []string {
	out := make([]string, len(objs))
	for i, o := range objs {
		out[i] = string(o.JSON)
	}
	return out
}

// Scenario "A rendered object carries its JSON": one struct output and one
// list output of two items give three objects, each with its JSON, in the
// order of the build.
func TestDecodeOutputs_ObjectsCarryTheirJSON(t *testing.T) {
	built := compileOutput(t, `
rendered: {
	"web :: example.com/tx/deployment@1.0.0": output: {kind: "Deployment", n: 1}
	"web :: example.com/tx/config@1.0.0": output: [{kind: "ConfigMap", n: 2}, {kind: "ConfigMap", n: 3}]
}`)
	diag := RenderDiagnostics{Pairs: []RenderPair{
		{Component: "web", Transformer: "example.com/tx/deployment@1.0.0"},
		{Component: "web", Transformer: "example.com/tx/config@1.0.0"},
	}}

	compiled, failed, errs, err := decodeOutputs(built, diag, "inst")
	require.NoError(t, err)
	assert.Empty(t, errs)
	assert.Empty(t, failed)
	require.Len(t, compiled, 3)
	assert.Equal(t, []string{
		`{"kind":"Deployment","n":1}`,
		`{"kind":"ConfigMap","n":2}`,
		`{"kind":"ConfigMap","n":3}`,
	}, jsonOf(compiled))
	for _, c := range compiled {
		assert.Equal(t, "inst", c.Instance)
		assert.Equal(t, "web", c.Component)
	}
	assert.Equal(t, "example.com/tx/deployment@1.0.0", compiled[0].Transformer)
	assert.Equal(t, "example.com/tx/config@1.0.0", compiled[1].Transformer)
	assert.Equal(t, "example.com/tx/config@1.0.0", compiled[2].Transformer)
}

// Scenario "The JSON keeps the field order of the build": an output that
// emits b before a, also nested, is not sorted.
func TestSplitOutput_JSONKeepsTheFieldOrderOfTheBuild(t *testing.T) {
	out := compileOutput(t, `{b: 1, a: 2, n: {z: 1, y: 2}, l: [{q: 1, p: 2}]}`)

	got, err := splitOutput(out, jsonTestPair, "inst")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, `{"b":1,"a":2,"n":{"z":1,"y":2},"l":[{"q":1,"p":2}]}`, string(got[0].JSON))
}

// Scenario "A number keeps its literal form": the float 1.0 and an integer of
// 30 digits stay as written.
func TestSplitOutput_NumberKeepsItsLiteralForm(t *testing.T) {
	out := compileOutput(t, `{f: 1.0, big: 123456789012345678901234567890}`)

	got, err := splitOutput(out, jsonTestPair, "inst")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, `{"f":1.0,"big":123456789012345678901234567890}`, string(got[0].JSON))
}

// Scenario "A failed export names its pair": a struct output that passed the
// concreteness check (the test skips it) and does not export fails with a
// transform error of the pair whose cause says the export to JSON failed, and
// no object comes back.
func TestSplitOutput_FailedExportNamesItsPair(t *testing.T) {
	for name, src := range map[string]string{
		"struct":           `{kind: "A", a: string}`,
		"item of a list":   `[{kind: "A"}, {kind: "B", a: string}]`,
		"first of a list":  `[{kind: "A", a: string}, {kind: "B"}]`,
		"required field":   `{kind: "A", a!: string}`,
		"incomplete field": `{kind: "A", n: int}`,
	} {
		t.Run(name, func(t *testing.T) {
			out := compileOutput(t, src)

			got, err := splitOutput(out, jsonTestPair, "inst")
			require.Error(t, err)
			assert.Nil(t, got, "a failed export returns no object")

			var te *oerrors.TransformError
			require.True(t, errors.As(err, &te), "a *TransformError: %T", err)
			assert.Equal(t, "web", te.Component)
			assert.Equal(t, "example.com/tx/deployment@1.0.0", te.Transformer)
			require.Error(t, te.Cause)
			assert.True(t, strings.HasPrefix(te.Cause.Error(), "exporting output to JSON"),
				"the cause starts with the export step: %q", te.Cause.Error())
		})
	}
}
