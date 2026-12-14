package kernel_test

import (
	"errors"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The negative test the harness rests on: the encoder MUST report
// a reordering. If a future cuelang.org/go release starts sorting JSON output,
// this fails first, before any parity case can be silently weakened.
func TestParityEncoder_ReportsReordering(t *testing.T) {
	ctx := cuecontext.New()
	a := ctx.CompileString(`{a: 1, b: {y: 1, x: 2}, l: [2, 1]}`)
	b := ctx.CompileString(`{b: {x: 2, y: 1}, a: 1, l: [2, 1]}`)
	require.NoError(t, a.Err())
	require.NoError(t, b.Err())

	ea, err := encodeOrdered(a)
	require.NoError(t, err)
	eb, err := encodeOrdered(b)
	require.NoError(t, err)
	assert.NotEqual(t, ea, eb, "encoder must preserve field order, not sort")
	assert.Equal(t, `{"a":1,"b":{"y":1,"x":2},"l":[2,1]}`, ea)

	// Same fields, same values, reordered at the top level: first diff is the
	// first label position where the two structs disagree.
	assert.Equal(t, ".a", firstDiffPath(exportBytes(t, a), exportBytes(t, b)))

	// Nested reordering only.
	c := ctx.CompileString(`{a: 1, b: {x: 2, y: 1}, l: [2, 1]}`)
	assert.Equal(t, ".b.y", firstDiffPath(exportBytes(t, a), exportBytes(t, c)))

	// List element order.
	d := ctx.CompileString(`{a: 1, b: {y: 1, x: 2}, l: [1, 2]}`)
	assert.Equal(t, ".l[0]", firstDiffPath(exportBytes(t, a), exportBytes(t, d)))

	// Identical values: no diff.
	assert.Equal(t, "", firstDiffPath(exportBytes(t, a), exportBytes(t, ctx.CompileString(`{a: 1, b: {y: 1, x: 2}, l: [2, 1]}`))))
}

// exportBytes is the ordered JSON export of v, the form in which the harness
// compares an object: the kernel's Compiled.JSON against the oracle's export.
func exportBytes(t *testing.T, v cue.Value) []byte {
	t.Helper()
	require.NoError(t, v.Err())
	b, err := v.MarshalJSON()
	require.NoError(t, err)
	return b
}

func TestParityCompareRendered(t *testing.T) {
	ctx := cuecontext.New()
	obj := func(s string) []byte { return exportBytes(t, ctx.CompileString(s)) }

	assert.Equal(t, "", compareRendered(
		[][]byte{obj(`{kind: "A", n: 1}`), obj(`{kind: "B"}`)},
		[][]byte{obj(`{kind: "A", n: 1}`), obj(`{kind: "B"}`)},
	))
	assert.Contains(t, compareRendered(
		[][]byte{obj(`{kind: "A"}`)},
		[][]byte{obj(`{kind: "A"}`), obj(`{kind: "B"}`)},
	), "object count")
	reordered := compareRendered(
		[][]byte{obj(`{kind: "A", n: 1}`)},
		[][]byte{obj(`{n: 1, kind: "A"}`)},
	)
	assert.Contains(t, reordered, "object[0] differs at .kind")
	assert.Contains(t, reordered, "ordering-only divergence")

	// Bytes that are not the oracle's export differ, whatever they hold: an
	// object with no JSON is not an object that agrees.
	assert.Contains(t, compareRendered(
		[][]byte{nil},
		[][]byte{obj(`{kind: "A"}`)},
	), "object[0] differs")

	changed := compareRendered(
		[][]byte{obj(`{kind: "A", n: 1}`)},
		[][]byte{obj(`{kind: "A", n: 2}`)},
	)
	assert.Contains(t, changed, "object[0] differs at .n")
	assert.Contains(t, changed, "beyond ordering")

	// List element order: the struct-order classifier keeps it, the
	// all-order classifier disregards it; the comparison never does.
	assert.False(t, equalModuloOrder(`{"l":[1,2]}`, `{"l":[2,1]}`))
	assert.True(t, equalModuloAllOrder(`{"l":[{"n":"a"},{"n":"b"}]}`, `{"l":[{"n":"b"},{"n":"a"}]}`))
	assert.False(t, equalModuloAllOrder(`{"l":[1,2]}`, `{"l":[1,3]}`))
	listOnly := compareRendered(
		[][]byte{obj(`{env: [{name: "A"}, {name: "B"}]}`)},
		[][]byte{obj(`{env: [{name: "B"}, {name: "A"}]}`)},
	)
	assert.Contains(t, listOnly, "different list element order")
	assert.True(t, equalModuloOrder(`{"a":1,"b":{"y":1,"x":2}}`, `{"b":{"x":2,"y":1},"a":1}`))
}

func TestParityCheck_Contract(t *testing.T) {
	ctx := cuecontext.New()
	same := [][]byte{exportBytes(t, ctx.CompileString(`{kind: "A"}`))}
	other := [][]byte{exportBytes(t, ctx.CompileString(`{kind: "B"}`))}
	base := parityCase{Name: "c", Component: "web", Transformer: "t", Equality: equalityStructural}
	expecting := base
	expecting.ExpectedDivergence = "sample divergence recorded for this contract test"

	t.Run("agreement passes when no divergence is expected", func(t *testing.T) {
		assert.NoError(t, checkParity(base, parityRender{Objects: same}, parityRender{Objects: same}))
	})
	t.Run("expected divergence passes when the kernel fails", func(t *testing.T) {
		assert.NoError(t, checkParity(expecting, parityRender{Err: errors.New("incomplete")}, parityRender{Objects: same}))
	})
	t.Run("expected divergence passes when the kernel differs", func(t *testing.T) {
		assert.NoError(t, checkParity(expecting, parityRender{Objects: other}, parityRender{Objects: same}))
	})
	t.Run("unexpected divergence fails naming the path", func(t *testing.T) {
		err := checkParity(base, parityRender{Objects: other}, parityRender{Objects: same})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "object[0] differs at .kind")
		assert.Contains(t, err.Error(), "enhancement 0019: the kernel is the defective side")
	})
	t.Run("unexpected kernel failure fails", func(t *testing.T) {
		err := checkParity(base, parityRender{Err: errors.New("boom")}, parityRender{Objects: same})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "kernel failed to render: boom")
	})
	t.Run("retired divergence fails and names the entry", func(t *testing.T) {
		err := checkParity(expecting, parityRender{Objects: same}, parityRender{Objects: same})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "no longer reproduces")
		assert.Contains(t, err.Error(), expecting.ExpectedDivergence)
	})
	t.Run("retired output-fields-only mode is refused", func(t *testing.T) {
		c := base
		c.Equality = parityEquality("output-fields-only")
		err := checkParity(c, parityRender{Objects: same}, parityRender{Objects: same})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not admitted")
		assert.Contains(t, err.Error(), "retired with enhancement 0019")
	})
	t.Run("oracle error is a fixture failure, never a divergence", func(t *testing.T) {
		err := checkParity(expecting, parityRender{Err: errors.New("x")}, parityRender{Err: errors.New("oracle broken")})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "broken fixture")
	})
}
