package object_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/k8s/object"
	"github.com/open-platform-model/library/opm/kernel"
)

// deploymentJSON is a minimal concrete Deployment as the kernel hands it over:
// the JSON of a rendered object.
const deploymentJSON = `{"apiVersion":"apps/v1","kind":"Deployment","metadata":{"name":"my-app","namespace":"default","labels":{"app.kubernetes.io/name":"my-app"},"annotations":{"example.com/note":"test"}},"spec":{"replicas":1}}`

const (
	serviceJSON   = `{"apiVersion":"v1","kind":"Service","metadata":{"name":"web","namespace":"default"}}`
	namespaceJSON = `{"apiVersion":"v1","kind":"Namespace","metadata":{"name":"team"}}`
)

// exportFixtures returns three rendered objects built from JSON literals, the
// way the kernel returns them: bytes and provenance, no CUE value.
func exportFixtures() []*kernel.Compiled {
	return []*kernel.Compiled{
		{JSON: []byte(deploymentJSON), Instance: "inst", Component: "web", Transformer: "opmodel.dev/x/deployment@1"},
		{JSON: []byte(serviceJSON), Instance: "inst", Component: "web", Transformer: "opmodel.dev/x/service@1"},
		{JSON: []byte(namespaceJSON), Instance: "inst", Component: "ns", Transformer: "opmodel.dev/x/namespace@1"},
	}
}

// callExport calls object.Export and turns a panic into a failed test, so one
// panic does not end the run of the other tests of the package.
func callExport(t *testing.T, in []*kernel.Compiled) (out []object.Exported, err error) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("object.Export panicked: %v", r)
		}
	}()
	return object.Export(in)
}

// TestExport_OneExportFeedsEveryConsumer covers the kubernetes-tier scenario
// "One export feeds every consumer of the object".
func TestExport_OneExportFeedsEveryConsumer(t *testing.T) {
	in := exportFixtures()

	got, err := callExport(t, in)
	require.NoError(t, err)
	require.Len(t, got, 3)

	wantJSON := []string{deploymentJSON, serviceJSON, namespaceJSON}
	wantComponent := []string{"web", "web", "ns"}
	wantTransformer := []string{"opmodel.dev/x/deployment@1", "opmodel.dev/x/service@1", "opmodel.dev/x/namespace@1"}
	for i := range got {
		assert.Equal(t, wantJSON[i], string(got[i].JSON), "JSON of %d, byte for byte", i)
		assert.Equal(t, "inst", got[i].Instance, "instance of %d", i)
		assert.Equal(t, wantComponent[i], got[i].Component, "component of %d", i)
		assert.Equal(t, wantTransformer[i], got[i].Transformer, "transformer of %d", i)
		require.NotNil(t, got[i].Object, "object of %d", i)
	}

	assert.Equal(t, map[string]any{
		"apiVersion": "apps/v1",
		"kind":       "Deployment",
		"metadata": map[string]any{
			"name":        "my-app",
			"namespace":   "default",
			"labels":      map[string]any{"app.kubernetes.io/name": "my-app"},
			"annotations": map[string]any{"example.com/note": "test"},
		},
		"spec": map[string]any{"replicas": float64(1)},
	}, got[0].Object.Object, "the object is what the JSON decodes to")
	assert.Equal(t, "Service", got[1].Object.GetKind())
	assert.Equal(t, "Namespace", got[2].Object.GetKind())
}

// An empty JSON object is still an object: the map is never nil.
func TestExport_EmptyObjectHasANonNilMap(t *testing.T) {
	got, err := callExport(t, []*kernel.Compiled{{JSON: []byte(`{}`), Component: "c", Transformer: "t"}})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.NotNil(t, got[0].Object)
	assert.NotNil(t, got[0].Object.Object)
	assert.Empty(t, got[0].Object.Object)
}

func TestExport_NoInputGivesNoResult(t *testing.T) {
	got, err := callExport(t, nil)
	require.NoError(t, err)
	assert.Empty(t, got)
}

// TestExport_InputSurvives covers the kubernetes-tier scenario "The input
// survives the export".
func TestExport_InputSurvives(t *testing.T) {
	in := exportFixtures()
	type snapshot struct {
		ptr         *kernel.Compiled
		json        []byte
		instance    string
		component   string
		transformer string
	}
	before := make([]snapshot, len(in))
	for i, c := range in {
		before[i] = snapshot{c, bytes.Clone(c.JSON), c.Instance, c.Component, c.Transformer}
	}

	_, err := callExport(t, in)
	require.NoError(t, err)

	require.Len(t, in, len(before))
	for i, c := range in {
		assert.Same(t, before[i].ptr, c, "slot %d replaced", i)
		assert.Equal(t, before[i].json, c.JSON, "JSON of %d changed", i)
		assert.Equal(t, before[i].instance, c.Instance)
		assert.Equal(t, before[i].component, c.Component)
		assert.Equal(t, before[i].transformer, c.Transformer)
	}
}

// TestExport_ValueThatIsNotAnObjectFails covers the kubernetes-tier scenario
// "A value that is not an object fails the export": a list, a string and null
// are valid JSON and no object, so no result carries a nil object map.
func TestExport_ValueThatIsNotAnObjectFails(t *testing.T) {
	for _, src := range []string{`[1]`, `"text"`, `null`} {
		t.Run(src, func(t *testing.T) {
			in := exportFixtures()[:2]
			in = append(in, &kernel.Compiled{JSON: []byte(src), Instance: "inst", Component: "odd", Transformer: "opmodel.dev/x/odd@1"})

			got, err := callExport(t, in)
			require.Error(t, err)
			assert.Nil(t, got)

			var ee *object.ExportError
			require.True(t, errors.As(err, &ee), "an *object.ExportError: %T", err)
			assert.Equal(t, 2, ee.Index)
			assert.Equal(t, "odd", ee.Component)
			assert.Equal(t, "opmodel.dev/x/odd@1", ee.Transformer)
			require.NotNil(t, ee.Err)
			assert.Equal(t, ee.Err, errors.Unwrap(err))
			assert.Equal(t, `export object 2 (component "odd", transformer "opmodel.dev/x/odd@1"): `+ee.Err.Error(), err.Error())
		})
	}
}

// TestExport_BytesThatAreNotJSONFail covers the kubernetes-tier scenario
// "Bytes that are not JSON fail the export".
func TestExport_BytesThatAreNotJSONFail(t *testing.T) {
	for name, src := range map[string][]byte{
		"truncated": []byte(`{"kind":`),
		"text":      []byte(`not json`),
		"empty":     {},
		"nil":       nil,
	} {
		t.Run(name, func(t *testing.T) {
			in := append(exportFixtures()[:1], &kernel.Compiled{JSON: src, Instance: "inst", Component: "cfg", Transformer: "opmodel.dev/x/cfg@1"})

			got, err := callExport(t, in)
			require.Error(t, err)
			assert.Nil(t, got)

			var ee *object.ExportError
			require.True(t, errors.As(err, &ee), "an *object.ExportError: %T", err)
			assert.Equal(t, 1, ee.Index)
			assert.Equal(t, "cfg", ee.Component)
			assert.Equal(t, "opmodel.dev/x/cfg@1", ee.Transformer)
			require.NotNil(t, ee.Err)
			assert.Equal(t, `export object 1 (component "cfg", transformer "opmodel.dev/x/cfg@1"): `+ee.Err.Error(), err.Error())
		})
	}
}

// TestExport_StopsAtTheFirstFailure covers the same requirement: with two bad
// entries the error names the first one.
func TestExport_StopsAtTheFirstFailure(t *testing.T) {
	in := []*kernel.Compiled{
		{JSON: []byte(namespaceJSON), Component: "ok", Transformer: "t"},
		{JSON: []byte(`[]`), Component: "first-bad", Transformer: "t1"},
		{JSON: []byte(`{`), Component: "second-bad", Transformer: "t2"},
	}
	got, err := callExport(t, in)
	require.Error(t, err)
	assert.Nil(t, got)
	var ee *object.ExportError
	require.True(t, errors.As(err, &ee))
	assert.Equal(t, 1, ee.Index)
	assert.Equal(t, "first-bad", ee.Component)
}

// TestExport_NilEntryFails covers the kubernetes-tier scenario "A nil entry
// fails the export": it names the position, has an empty pair and does not
// panic.
func TestExport_NilEntryFails(t *testing.T) {
	in := append(exportFixtures()[:1], nil)

	var got []object.Exported
	var err error
	require.NotPanics(t, func() { got, err = object.Export(in) })
	require.Error(t, err)
	assert.Nil(t, got)

	var ee *object.ExportError
	require.True(t, errors.As(err, &ee), "an *object.ExportError: %T", err)
	assert.Equal(t, 1, ee.Index)
	assert.Empty(t, ee.Component)
	assert.Empty(t, ee.Transformer)
	require.NotNil(t, ee.Err)
	assert.Equal(t, `export object 1 (component "", transformer ""): `+ee.Err.Error(), err.Error())
}
