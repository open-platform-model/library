package object_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/object"
	"github.com/open-platform-model/library/opm/kernel"
)

func TestDecode_KeepsWholeNumbers(t *testing.T) {
	got, err := object.Decode([]byte(`{"id":1234567890123456789,"low":-9223372036854775808,"high":9223372036854775807,"list":[{"n":9007199254740993}],"half":0.5,"exp":1e3,"text":"18446744073709551615"}`))
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"id":   int64(1234567890123456789),
		"low":  int64(-9223372036854775808),
		"high": int64(9223372036854775807),
		"list": []any{map[string]any{"n": int64(9007199254740993)}},
		"half": 0.5,
		"exp":  float64(1000),
		"text": "18446744073709551615",
	}, got)
}

func TestDecode_RefusesANumberItCannotKeep(t *testing.T) {
	for _, tt := range []struct{ json, field string }{
		{`{"spec":{"id":9223372036854775808}}`, "spec.id"},
		{`{"spec":{"ids":[1,18446744073709551615]}}`, "spec.ids[1]"},
		{`{"data":{"a.b":-9223372036854775809}}`, `data["a.b"]`},
		{`{"ratio":1e400}`, "ratio"},
	} {
		_, err := object.Decode([]byte(tt.json))
		var rangeErr *object.NumberRangeError
		require.ErrorAs(t, err, &rangeErr, tt.json)
		assert.Equal(t, tt.field, rangeErr.Field)
		assert.Contains(t, err.Error(), tt.field)
		assert.NotContains(t, err.Error(), "18446744073709551615")
	}
}

func TestDecode_TakesOneObject(t *testing.T) {
	for _, in := range []string{``, `null`, `[]`, `"a"`, `{} {}`, `{`} {
		_, err := object.Decode([]byte(in))
		assert.Error(t, err, "%q", in)
	}
}

func TestExport_KeepsAWholeNumberExactly(t *testing.T) {
	got, err := object.Export([]*kernel.Compiled{{JSON: []byte(`{"kind":"Widget","spec":{"id":1234567890123456789}}`)}})
	require.NoError(t, err)
	id, found, err := unstructured.NestedInt64(got[0].Object.Object, "spec", "id")
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, int64(1234567890123456789), id)
	copied := got[0].Object.DeepCopy()
	raw, err := copied.MarshalJSON()
	require.NoError(t, err)
	assert.Contains(t, string(raw), "1234567890123456789")
}

func TestExport_KeepsASchemaBoundOutsideInt64(t *testing.T) {
	const crd = `{"apiVersion":"apiextensions.k8s.io/v1","kind":"CustomResourceDefinition","metadata":{"name":"widgets.example.com"},` +
		`"spec":{"versions":[{"schema":{"openAPIV3Schema":{"properties":{"size":{"type":"integer","maximum":18446744073709551615}}}}}]}}`
	got, err := object.Export([]*kernel.Compiled{{JSON: []byte(crd)}})
	require.NoError(t, err)
	assert.Equal(t, crd, string(got[0].JSON))

	versions, _, err := unstructured.NestedSlice(got[0].Object.Object, "spec", "versions")
	require.NoError(t, err)
	maximum, found, err := unstructured.NestedFieldNoCopy(versions[0].(map[string]any),
		"schema", "openAPIV3Schema", "properties", "size", "maximum")
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, float64(18446744073709551615), maximum)
}

func TestExport_NamesTheFieldOfANumberOutsideFloat64(t *testing.T) {
	_, err := object.Export([]*kernel.Compiled{{JSON: []byte(`{"spec":{"id":1e400}}`), Component: "web"}})
	var exportErr *object.ExportError
	require.True(t, errors.As(err, &exportErr))
	assert.Equal(t, "web", exportErr.Component)
	assert.Contains(t, err.Error(), "field spec.id")
}
