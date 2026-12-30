package fieldowner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

		{"held by the module only, beside another annotation of a user", byModule, rendering(byModule, saysFalse), runtimes, false},
		{"held by two runtimes only", served(t, "keep-two-runtimes"), rendering(served(t, "keep-two-runtimes"), saysFalse), runtimes, false},
		{"the render has no annotations", byHand, rendering(byHand, nil), runtimes, false},
		{"the render has only other annotations", byHand, rendering(byHand, map[string]string{"example.com/keep": "false"}), runtimes, false},
		{"the render marks the object", byHand, rendering(byHand, map[string]string{keepKey: "true"}), runtimes, false},
		{"the render has a wrong value, which marks the object", byHand, rendering(byHand, map[string]string{keepKey: "False"}), runtimes, false},
		{"the live object has no annotations", setLive(nil), rendering(byHand, saysFalse), runtimes, false},
		{"the live object says false", setLive(saysFalse), rendering(byHand, saysFalse), runtimes, false},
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
