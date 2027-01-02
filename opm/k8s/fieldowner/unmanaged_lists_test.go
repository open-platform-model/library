package fieldowner_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/fieldowner"
)

// manager is one field manager and the field set it holds.
type manager struct{ name, operation, fields string }

// held returns an input from two documents, with the managed fields written by
// hand in the form of the API server.
func held(t *testing.T, live, rendered string, holders ...manager) fieldowner.Input {
	t.Helper()
	parse := func(doc string) *unstructured.Unstructured {
		obj := &unstructured.Unstructured{}
		require.NoError(t, obj.UnmarshalJSON([]byte(doc)))
		obj.SetName("x")
		return obj
	}
	in := fieldowner.Input{Live: parse(live), Rendered: parse(rendered), Managers: runtimes}
	var managed []metav1.ManagedFieldsEntry
	for _, h := range holders {
		fields := &metav1.FieldsV1{}
		require.NoError(t, json.Unmarshal([]byte(h.fields), fields))
		managed = append(managed, metav1.ManagedFieldsEntry{
			Manager: h.name, Operation: metav1.ManagedFieldsOperationType(h.operation),
			APIVersion: in.Live.GetAPIVersion(), FieldsType: "FieldsV1", FieldsV1: fields,
		})
	}
	in.Live.SetManagedFields(managed)
	return in
}

// pod returns a Pod with the given containers, as JSON.
func pod(containers string) string {
	return `{"apiVersion":"v1","kind":"Pod","spec":{"containers":[` + containers + `]}}`
}

func at(t *testing.T, obj *unstructured.Unstructured, path ...string) any {
	t.Helper()
	v, _, err := unstructured.NestedFieldNoCopy(obj.Object, path...)
	require.NoError(t, err)
	return v
}

func TestKeepUnmanagedKeepsTheOrder(t *testing.T) {
	a, hand, b := `{"name":"a","image":"a:1"}`, `{"name":"hand","image":"h:1"}`, `{"name":"b","image":"b:1"}`
	set := func(name string) string { return `"k:{\"name\":\"` + name + `\"}":{".":{},"f:name":{},"f:image":{}}` }
	for _, tt := range []struct {
		name, live string
		want       []string
	}{
		{"in front", hand + "," + a + "," + b, []string{"hand", "a", "b"}},
		{"between two", a + "," + hand + "," + b, []string{"a", "hand", "b"}},
		{"at the end", a + "," + b + "," + hand, []string{"a", "b", "hand"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := held(t, pod(tt.live), pod(a+","+b),
				manager{"opm-cli", "Apply", `{"f:spec":{"f:containers":{` + set("a") + `,` + set("b") + `}}}`},
				manager{"kubectl-edit", "Update", `{"f:spec":{"f:containers":{` + set("hand") + `}}}`})
			annotate(in.Live, `.spec.containers[name="hand"]`)
			var names []string
			for _, c := range at(t, keep(t, in).Apply, "spec", "containers").([]any) {
				names = append(names, c.(map[string]any)["name"].(string))
			}
			assert.Equal(t, tt.want, names)
		})
	}
}

func TestKeepUnmanagedNamesAKey(t *testing.T) {
	fields := `{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{".":{},"f:name":{},"f:image":{}}}}}`
	doc := pod(`{"name":"a","image":"a:1"}`)
	in := held(t, doc, doc, manager{"opm-cli", "Apply", fields}, manager{"rival", "Apply", fields})
	annotate(in.Live, `.spec.containers[name="a"].name`)
	got := keep(t, in)
	assertApplies(t, in.Rendered, got.Apply)
	assert.Empty(t, got.Differs)
	assert.Empty(t, got.NotFound)
}

// TestKeepUnmanagedDroppedEntry covers a line for one field of an entry that
// the module no longer has.
func TestKeepUnmanagedDroppedEntry(t *testing.T) {
	store := `{"name":"store","image":"store:2"}`
	shopFields := `{"f:spec":{"f:containers":{"k:{\"name\":\"shop\"}":{".":{},"f:name":{},"f:image":{},"f:args":{}}}}}`
	line := `.spec.containers[name="shop"].image`

	t.Run("an entry that OPM alone holds goes as a whole", func(t *testing.T) {
		in := held(t, pod(`{"name":"shop","image":"shop:1","args":["x"]}`), pod(store), manager{"opm-cli", "Apply", shopFields})
		annotate(in.Live, line)
		got := keep(t, in)
		assertApplies(t, in.Rendered, got.Apply)
		assert.Equal(t, []string{line}, got.Differs)
	})

	t.Run("an entry whose every field is named stays, also when a frontend took it over", func(t *testing.T) {
		in := held(t, pod(`{"name":"store","image":"store:2","env":[{"name":"EXTRA","value":"1"}]}`), pod(store),
			manager{"opm-cli", "Apply", `{"f:spec":{"f:containers":{"k:{\"name\":\"store\"}":{".":{},"f:name":{},"f:image":{},"f:env":{"k:{\"name\":\"EXTRA\"}":{".":{},"f:name":{},"f:value":{}}}}}}}`})
		annotate(in.Live, `.spec.containers[name="store"].env[name="EXTRA"].value`)
		got := keep(t, in)
		c := at(t, got.Apply, "spec", "containers").([]any)[0].(map[string]any)
		assert.Equal(t, []any{map[string]any{"name": "EXTRA", "value": "1"}}, c["env"])
	})
}

// TestKeepUnmanagedMapOfAnother covers one key of a map that Kubernetes owns as
// a whole, while another program holds the map.
func TestKeepUnmanagedMapOfAnother(t *testing.T) {
	live := `{"apiVersion":"v1","kind":"Pod","spec":{"nodeSelector":{"disk":"ssd","gpu":"yes"}}}`
	render := func(selector string) string {
		return `{"apiVersion":"v1","kind":"Pod","spec":{"hostname":"h","nodeSelector":` + selector + `}}`
	}
	rival := manager{"rival", "Apply", `{"f:spec":{"f:nodeSelector":{}}}`}

	t.Run("it is left out when the module has nothing else in it", func(t *testing.T) {
		in := held(t, live, render(`{"disk":"hdd"}`), rival)
		annotate(in.Live, ".spec.nodeSelector.disk")
		got := keep(t, in)
		assert.Equal(t, map[string]any{"hostname": "h"}, got.Apply.Object["spec"])
		assert.Equal(t, []string{".spec.nodeSelector.disk"}, got.Differs)
	})

	t.Run("the named key has the live value when the module has another key", func(t *testing.T) {
		in := held(t, live, render(`{"disk":"hdd","zone":"a"}`), rival)
		annotate(in.Live, ".spec.nodeSelector.disk")
		got := keep(t, in)
		assert.Equal(t, map[string]any{"disk": "ssd", "zone": "a"}, at(t, got.Apply, "spec", "nodeSelector"))
		assert.Equal(t, []string{".spec.nodeSelector.disk"}, got.Differs)
	})
}

// TestKeepUnmanagedProtocolOfACustomKind covers a list key named protocol whose
// default is not the one of a port in Kubernetes.
func TestKeepUnmanagedProtocolOfACustomKind(t *testing.T) {
	in := held(t,
		`{"apiVersion":"example.com/v1","kind":"Gadget","spec":{"ports":[{"port":53,"protocol":"UDP","size":5}]}}`,
		`{"apiVersion":"example.com/v1","kind":"Gadget","spec":{"ports":[{"port":53,"size":1}]}}`,
		manager{"opm-cli", "Apply", `{"f:spec":{"f:ports":{"k:{\"port\":53,\"protocol\":\"UDP\"}":{".":{},"f:port":{},"f:size":{}}}}}`})
	annotate(in.Live, `.spec.ports[port=53,protocol="UDP"].size`)
	got := keep(t, in)
	assert.Equal(t, []any{map[string]any{"port": int64(53), "size": int64(5)}}, at(t, got.Apply, "spec", "ports"))
	assert.Empty(t, got.NotFound)
}

// TestKeepUnmanagedModuleDropsTheAnnotation covers a render without the
// annotation over a live object that has it.
func TestKeepUnmanagedModuleDropsTheAnnotation(t *testing.T) {
	live := `{"apiVersion":"v1","kind":"Pod","spec":{"hostname":"live"}}`
	render := `{"apiVersion":"v1","kind":"Pod","spec":{"hostname":"module"}}`
	mark := `"f:metadata":{"f:annotations":{"f:opmodel.dev/unmanaged-fields":{}}}`
	module := manager{"opm-cli", "Apply", `{` + mark + `,"f:spec":{"f:hostname":{}}}`}
	for _, tt := range []struct {
		name string
		more []manager
		want string
	}{
		{"it came from an earlier version of the module", nil, "module"},
		{"the other runtime holds it too", []manager{{"opm-controller", "Apply", `{` + mark + `}`}}, "module"},
		{"a user set the same one", []manager{{"kubectl-annotate", "Update", `{` + mark + `}`}}, "live"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := held(t, live, render, append([]manager{module}, tt.more...)...)
			annotate(in.Live, ".spec.hostname")
			assert.Equal(t, tt.want, at(t, keep(t, in).Apply, "spec", "hostname"))
		})
	}
}
