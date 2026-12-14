package kernel_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/kernel"
)

// cueSDKPrefix is the import path prefix of the CUE SDK.
const cueSDKPrefix = "cuelang.org/go"

// cueTypesReached walks t through each struct, pointer, slice, array and map,
// and returns the path of every type that the CUE SDK declares. Interfaces are
// not walked: an `error` field may hold a CUE error at run time, which no type
// walk can see.
func cueTypesReached(t reflect.Type) []string {
	var found []string
	seen := map[reflect.Type]bool{}
	var walk func(t reflect.Type, path string)
	walk = func(t reflect.Type, path string) {
		if strings.HasPrefix(t.PkgPath(), cueSDKPrefix) {
			found = append(found, path+" ("+t.PkgPath()+"."+t.Name()+")")
			return
		}
		if seen[t] {
			return
		}
		seen[t] = true
		switch t.Kind() {
		case reflect.Struct:
			for i := range t.NumField() {
				f := t.Field(i)
				walk(f.Type, path+"."+f.Name)
			}
		case reflect.Pointer, reflect.Slice, reflect.Array:
			walk(t.Elem(), path)
		case reflect.Map:
			walk(t.Key(), path+"[key]")
			walk(t.Elem(), path+"[]")
		}
	}
	walk(t, t.Name())
	return found
}

// Scenario "The result reaches no CUE type": the fields of RenderResult,
// walked through each struct, pointer, slice and map, hold no type that the
// CUE SDK declares.
func TestRenderResult_ReachesNoCUEType(t *testing.T) {
	assert.Empty(t, cueTypesReached(reflect.TypeFor[kernel.RenderResult]()),
		"a held result must keep no CUE build alive")
}

// The walk itself must see a CUE type where one is, through each kind it
// walks, or the test above could never fail.
func TestCueTypesReached_SeesACUEType(t *testing.T) {
	type viaStruct struct{ V cue.Value }
	type viaPointer struct{ P *cue.Value }
	type viaSlice struct{ S []cue.Value }
	type viaArray struct{ A [2]cue.Value }
	type viaMapValue struct{ M map[string]cue.Value }
	type viaMapKey struct{ M map[cue.Kind]string }
	type nested struct{ Inner []*viaStruct }
	type clean struct {
		B []byte
		S map[string][]string
	}
	for name, typ := range map[string]reflect.Type{
		"struct":    reflect.TypeFor[viaStruct](),
		"pointer":   reflect.TypeFor[viaPointer](),
		"slice":     reflect.TypeFor[viaSlice](),
		"array":     reflect.TypeFor[viaArray](),
		"map value": reflect.TypeFor[viaMapValue](),
		"map key":   reflect.TypeFor[viaMapKey](),
		"nested":    reflect.TypeFor[nested](),
	} {
		assert.NotEmpty(t, cueTypesReached(typ), name)
	}
	assert.Empty(t, cueTypesReached(reflect.TypeFor[clean]()))
}

// Scenario "Compiled holds four fields": JSON of type []byte and the strings
// Instance, Component and Transformer, and no other field.
func TestCompiled_HoldsFourFields(t *testing.T) {
	typ := reflect.TypeFor[kernel.Compiled]()
	got := map[string]string{}
	for i := range typ.NumField() {
		f := typ.Field(i)
		got[f.Name] = f.Type.String()
	}
	assert.Equal(t, map[string]string{
		"JSON":        "[]uint8",
		"Instance":    "string",
		"Component":   "string",
		"Transformer": "string",
	}, got)
}

// topLevelKeys returns the member names of the JSON object b, in the order
// they stand in the bytes.
func topLevelKeys(t *testing.T, b []byte) []string {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(b))
	tok, err := dec.Token()
	require.NoError(t, err)
	require.Equal(t, json.Delim('{'), tok, "the JSON is an object")
	var keys []string
	for dec.More() {
		k, err := dec.Token()
		require.NoError(t, err)
		keys = append(keys, k.(string))
		var skip json.RawMessage
		require.NoError(t, dec.Decode(&skip))
	}
	_, err = dec.Token()
	require.NoError(t, err)
	_, err = dec.Token()
	require.ErrorIs(t, err, io.EOF, "nothing follows the object")
	return keys
}

// Scenarios "A rendered object carries its JSON" and "The JSON keeps the field
// order of the build", over the render fixtures: each object of a real render
// carries the JSON of its object, in the order of the build. The fixture's
// ConfigMap transformer emits apiVersion, kind, metadata and data in that
// order, from a list output that Render splits into one object for each item.
func TestRender_EachObjectCarriesItsJSONInBuildOrder(t *testing.T) {
	k := newRenderKernel(t)
	plat := acquireRenderPlatform(t, k, "platform")
	inst := acquireRenderInstance(t, k, "instance")

	res, err := k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "render-test"})
	require.NoError(t, err)
	require.Len(t, res.Compiled, 3, "a Deployment and a Service (struct outputs) and one ConfigMap (a list output)")

	for _, c := range res.Compiled {
		require.NotEmpty(t, c.JSON, "object of component %q carries its JSON", c.Component)
		assert.True(t, json.Valid(c.JSON), "object of component %q: %s", c.Component, c.JSON)
	}

	byKind := map[string]*kernel.Compiled{}
	for _, c := range res.Compiled {
		byKind[mustCompiledString(t, c, "kind")] = c
	}
	require.Len(t, byKind, 3)
	assert.Equal(t, "web-demo-web", mustCompiledString(t, byKind["Deployment"], "metadata", "name"))
	assert.Equal(t, "web-demo-web", mustCompiledString(t, byKind["Service"], "metadata", "name"))

	cm := byKind["ConfigMap"]
	require.NotNil(t, cm)
	assert.Equal(t, "app", mustCompiledString(t, cm, "metadata", "name"))
	assert.Equal(t, "v1", mustCompiledString(t, cm, "apiVersion"))
	assert.Equal(t, "prod", mustCompiledString(t, cm, "data", "MODE"))
	assert.Equal(t, []string{"apiVersion", "kind", "metadata", "data"}, topLevelKeys(t, cm.JSON),
		"the fields stand in the order the transformer emits them")
}

// Scenario "A held value keeps its context alive" (the part about an
// artifact's Package, which the change leaves as it is): a caller that holds
// the Package keeps the value usable across collections.
func TestPackage_HeldValueStaysUsable(t *testing.T) {
	k := newRenderKernel(t)
	pkg := acquireRenderPlatform(t, k, "platform").Package
	for range 3 {
		runtime.GC()
	}
	require.NoError(t, pkg.Err())
	assert.True(t, pkg.LookupPath(cue.ParsePath("metadata")).Exists(), "the held Package still evaluates after collections")
}

// renderAndWatchBuild renders, registers a cleanup on the CUE runtime of the
// render's build, and returns only the result and a channel that closes when
// the runtime is collected. The build value itself does not leave this
// function.
func renderAndWatchBuild(t *testing.T) (*kernel.RenderResult, <-chan struct{}) {
	t.Helper()
	k := newRenderKernel(t)
	plat := acquireRenderPlatform(t, k, "platform")
	inst := acquireRenderInstance(t, k, "instance")

	built, res, err := k.RenderForTest(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})
	require.NoError(t, err)

	collected := make(chan struct{})
	// The pointer is the build's own runtime (cue.Value.Context is a cast of
	// it), which every value of the build references.
	runtime.AddCleanup(built.Context(), func(c chan struct{}) { close(c) }, collected) //nolint:staticcheck // lifetime assertion, not value combination
	return res, collected
}

func waitCollected(t *testing.T, collected <-chan struct{}) bool {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		select {
		case <-collected:
			return true
		case <-time.After(50 * time.Millisecond):
		}
	}
	return false
}

// Scenarios "The kernel retains no built value" and "A render shares nothing
// with another render": a caller that holds the result of a render, and
// nothing else of it, keeps no build alive, and the kernel holds none between
// calls. The build is collected while the result is still held.
func TestRender_HeldResultKeepsNoBuildAlive(t *testing.T) {
	res, collected := renderAndWatchBuild(t)

	assert.True(t, waitCollected(t, collected),
		"the build of a render must be collectable while its result is held")
	runtime.KeepAlive(res)
	require.NotEmpty(t, res.Compiled)
}
