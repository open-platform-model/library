package valuesfile

import (
	"fmt"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A missing value yields no file at all: the caller omits it so the
// package's values path stays open.
func TestRender_NoValuesNoFile(t *testing.T) {
	out, err := Render("instance", cue.Value{})
	require.NoError(t, err)
	assert.Nil(t, out)
}

// The file declares the caller's package and a single `values` field whose
// body is the value rendered back to canonical CUE, not interpolated input.
func TestRender_DeclaresPackageAndValues(t *testing.T) {
	ctx := cuecontext.New()
	v := ctx.CompileString(`{replicas: 3, image: "nginx:1.27", nested: {on: true}}`)
	require.NoError(t, v.Err())

	out, err := Render("instance", v)
	require.NoError(t, err)
	got := string(out)
	assert.True(t, len(got) > 0 && got[:len("package instance\n\nvalues: ")] == "package instance\n\nvalues: ", "%q", got)

	// Round-trips: compiling the file yields the same values.
	back := ctx.CompileString(got)
	require.NoError(t, back.Err())
	assert.True(t, back.LookupPath(cue.ParsePath("values")).Equals(v), "rendered values differ:\n%s", got)
}

// A string that looks like CUE stays a string literal: the renderer emits
// the value's syntax, so an attacker-influenced value cannot inject source.
func TestRender_DoesNotInterpolate(t *testing.T) {
	ctx := cuecontext.New()
	v := ctx.CompileString(`{name: "x\"\nvalues: injected: true\n"}`)
	require.NoError(t, v.Err())

	out, err := Render("p", v)
	require.NoError(t, err)
	back := ctx.CompileString(string(out))
	require.NoError(t, back.Err())
	assert.False(t, back.LookupPath(cue.ParsePath("values.injected")).Exists())
	name, err := back.LookupPath(cue.ParsePath("values.name")).String()
	require.NoError(t, err)
	assert.Equal(t, "x\"\nvalues: injected: true\n", name)
}

// A field may carry any name. CUE 0.17.1 prints the field "try" without its
// quotes, and its own parser then reads the start of a try clause.
func TestRender_KeywordFieldNames(t *testing.T) {
	ctx := cuecontext.New()
	names := []string{
		"try", "else", "fallback", "if", "for", "in", "let", "func", "package",
		"import", "true", "false", "null", "or", "and", "div", "mod", "__x", "a-b",
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			v := ctx.CompileString(fmt.Sprintf(
				`{%[1]q: ["x"], nested: {%[1]q: on: true}, list: [{%[1]q: 1}], open: {%[1]q: int | string}}`, name))
			require.NoError(t, v.Err())

			out, err := Render("p", v)
			require.NoError(t, err)
			back := ctx.CompileString(string(out))
			require.NoError(t, back.Err(), "%s", out)

			key := cue.Str(name)
			values := back.LookupPath(cue.ParsePath("values"))
			for _, p := range []cue.Path{
				cue.MakePath(key, cue.Index(0)),
				cue.MakePath(cue.Str("nested"), key, cue.Str("on")),
				cue.MakePath(cue.Str("list"), cue.Index(0), key),
			} {
				assert.True(t, values.LookupPath(p).Equals(v.LookupPath(p)), "%s differs:\n%s", p, out)
			}
			assert.True(t, values.LookupPath(cue.MakePath(cue.Str("open"), key)).Exists(), "%s", out)
		})
	}
}
