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

// keepKey is the keep annotation as it stands on objects in clusters.
const keepKey = "opmodel.dev/keep"

// rendering returns the live object as a module renders it with the
// annotations, and with no managed fields.
func rendering(live *unstructured.Unstructured, annotations map[string]string) *unstructured.Unstructured {
	obj := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": live.GetAPIVersion(),
		"kind":       live.GetKind(),
		"metadata":   map[string]any{"name": live.GetName(), "namespace": live.GetNamespace()},
		"data":       map[string]any{"a": "1"},
	}}
	obj.SetAnnotations(annotations)
	return obj
}

func TestKeepSetByHand(t *testing.T) {
	saysFalse := map[string]string{keepKey: "false"}
	byHand := served(t, "keep-by-hand")
	byModule := served(t, "keep-by-module")

	// change returns a copy of the live object after edit.
	change := func(live *unstructured.Unstructured, edit func(*unstructured.Unstructured)) *unstructured.Unstructured {
		out := live.DeepCopy()
		edit(out)
		return out
	}
	// The owner of the mark is not known in these three.
	unrecorded := change(byModule, func(o *unstructured.Unstructured) { o.SetManagedFields(nil) })
	unreadable := change(byModule, func(o *unstructured.Unstructured) {
		fields := o.GetManagedFields()
		fields[0].FieldsType = "FieldsV2"
		o.SetManagedFields(fields)
	})
	heldByNobody := change(byHand, func(o *unstructured.Unstructured) {
		fields := o.GetManagedFields()
		require.Equal(t, "opm-controller", fields[0].Manager)
		o.SetManagedFields(fields[:1])
	})

	setLive := func(annotations map[string]string) *unstructured.Unstructured {
		return change(byHand, func(o *unstructured.Unstructured) { o.SetAnnotations(annotations) })
	}
	deleting := change(byHand, func(o *unstructured.Unstructured) {
		require.NoError(t, unstructured.SetNestedField(o.Object, "2026-12-30T00:00:00Z", "metadata", "deletionTimestamp"))
	})
	otherName := rendering(byHand, saysFalse)
	otherName.SetName("other")
	noNamespace := rendering(byHand, saysFalse)
	noNamespace.SetNamespace("")

	for _, tt := range []struct {
		name     string
		live     *unstructured.Unstructured
		rendered *unstructured.Unstructured
		managers []string
		want     bool
	}{
		{"set with kubectl annotate", byHand, rendering(byHand, saysFalse), runtimes, true},
		{"rendered without a namespace", byHand, noNamespace, runtimes, true},
		{"a wrong value that a user set", served(t, "keep-typo-by-hand"), rendering(served(t, "keep-typo-by-hand"), saysFalse), runtimes, true},
		{"held by a user and by a runtime", served(t, "keep-by-hand-and-module"), rendering(served(t, "keep-by-hand-and-module"), saysFalse), runtimes, true},
		{"held by a manager that is not passed", byModule, rendering(byModule, saysFalse), []string{"opm-controller"}, true},
		{"no managed fields", unrecorded, rendering(byModule, saysFalse), runtimes, true},
		{"managed fields that cannot be read", unreadable, rendering(byModule, saysFalse), runtimes, true},
		{"managed fields where nobody holds the mark", heldByNobody, rendering(byHand, saysFalse), runtimes, true},

		{"the render has a wrong value", byHand, rendering(byHand, map[string]string{keepKey: "False"}), runtimes, true},
		{"the render has no value", byHand, rendering(byHand, map[string]string{keepKey: ""}), runtimes, true},
		{"the render corrects the wrong value of a user", served(t, "keep-typo-by-hand"), rendering(served(t, "keep-typo-by-hand"), map[string]string{keepKey: "true"}), runtimes, true},
		{"the render has another value than a user and a runtime", served(t, "keep-by-hand-and-module"), rendering(served(t, "keep-by-hand-and-module"), map[string]string{keepKey: "yes"}), runtimes, true},

		{"held by the module only, beside another annotation of a user", byModule, rendering(byModule, saysFalse), runtimes, false},
		{"held by two runtimes only", served(t, "keep-two-runtimes"), rendering(served(t, "keep-two-runtimes"), saysFalse), runtimes, false},
		{"the render has no annotations", byHand, rendering(byHand, nil), runtimes, false},
		{"the render has only other annotations", byHand, rendering(byHand, map[string]string{"example.com/keep": "false"}), runtimes, false},
		{"the module corrects its own wrong value", byModule, rendering(byModule, map[string]string{keepKey: "True"}), runtimes, false},
		{"the render has the same value", byHand, rendering(byHand, map[string]string{keepKey: "true"}), runtimes, false},
		{"the render has the same wrong value", served(t, "keep-typo-by-hand"), rendering(served(t, "keep-typo-by-hand"), map[string]string{keepKey: "ture"}), runtimes, false},
		{"the live object has no annotations", setLive(nil), rendering(byHand, saysFalse), runtimes, false},
		{"the live object says false", setLive(saysFalse), rendering(byHand, saysFalse), runtimes, false},
		{"a user wrote false and the render marks the object", setLive(saysFalse), rendering(byHand, map[string]string{keepKey: "true"}), runtimes, false},
		{"the live object is not marked and its owner is not known", change(unrecorded, func(o *unstructured.Unstructured) { o.SetAnnotations(nil) }), rendering(byModule, saysFalse), runtimes, false},
		{"the object is being deleted", deleting, rendering(byHand, saysFalse), runtimes, false},
		{"the object does not exist", nil, rendering(byHand, saysFalse), runtimes, false},
		{"nothing is rendered", byHand, nil, runtimes, false},
		{"another object is rendered", byHand, otherName, runtimes, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			live, rendered := tt.live.DeepCopy(), tt.rendered.DeepCopy()
			got := fieldowner.KeepSetByHand(fieldowner.Input{Live: tt.live, Rendered: tt.rendered, Managers: tt.managers})
			assert.Equal(t, tt.want, got)
			assert.Equal(t, live, tt.live, "the live object is not modified")
			assert.Equal(t, rendered, tt.rendered, "the rendered object is not modified")
		})
	}
}

// TestKeepSetByHand_StaysThroughATakeover has one kubectl command that changed
// a port and set the mark, so that one field manager holds both. The module
// says "false". The takeover moves the port and not the mark, or the next
// apply would take the mark for one of the runtimes' own and take it off.
func TestKeepSetByHand_StaysThroughATakeover(t *testing.T) {
	for _, name := range []string{"service-port-patched", patched} {
		t.Run(name, func(t *testing.T) {
			in := refused(t, name)
			in.Live.SetAnnotations(map[string]string{keepKey: "true"})
			in.Rendered.SetAnnotations(map[string]string{keepKey: "false"})
			managed := in.Live.GetManagedFields()
			held := false
			for i, m := range managed {
				if m.Manager != "kubectl-patch" {
					continue
				}
				var fields map[string]any
				require.NoError(t, json.Unmarshal(m.FieldsV1.GetRawBytes(), &fields))
				fields["f:metadata"] = map[string]any{"f:annotations": map[string]any{"f:" + keepKey: map[string]any{}}}
				raw, err := json.Marshal(fields)
				require.NoError(t, err)
				managed[i].FieldsV1 = metav1.NewFieldsV1(string(raw))
				held = true
			}
			require.True(t, held, "kubectl-patch holds the changed port")
			in.Live.SetManagedFields(managed)
			require.True(t, fieldowner.KeepSetByHand(in.Input), "before the takeover")

			got, ok := fieldowner.TakeOverRefused(in)
			require.True(t, ok, "the port is taken")
			for _, f := range got.Fields {
				assert.NotContains(t, f.Field, "annotations")
			}
			var patch struct {
				Metadata struct {
					ManagedFields []metav1.ManagedFieldsEntry `json:"managedFields"`
				} `json:"metadata"`
			}
			require.NoError(t, json.Unmarshal(got.Patch, &patch))
			in.Live.SetManagedFields(patch.Metadata.ManagedFields)
			assert.True(t, fieldowner.KeepSetByHand(in.Input), "after the takeover")
		})
	}
}
