package fieldowner

import (
	"encoding/json"
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// Input is what a verdict of this package judges.
type Input struct {
	// Live is the object as the caller read it, with metadata.managedFields.
	// Nil when it does not exist. No verdict changes it.
	Live *unstructured.Unstructured
	// Rendered is the object the caller is about to apply. No verdict changes
	// it. An empty namespace matches the live object's.
	Rendered *unstructured.Unstructured
	// Managers are the field manager names the OPM runtimes apply with: the
	// caller's own and every other one that may have written the object.
	Managers []string
}

// judgeable reports whether there is a live object, not being deleted, that
// Rendered would be applied over.
func (in Input) judgeable() bool {
	if in.Live == nil || in.Rendered == nil || in.Live.GetDeletionTimestamp() != nil {
		return false
	}
	live, rendered := in.Live.GroupVersionKind(), in.Rendered.GroupVersionKind()
	namespace := in.Rendered.GetNamespace()
	return live.Group == rendered.Group && live.Kind == rendered.Kind &&
		in.Live.GetName() == in.Rendered.GetName() &&
		(namespace == "" || namespace == in.Live.GetNamespace())
}

func (in Input) ours(manager string) bool {
	return manager != ReplicasHandoverManager && slices.Contains(in.Managers, manager)
}

// entry is one managed-fields entry with its field set read.
type entry struct {
	manager     string
	applied     bool // operation Apply
	subresource string
	fields      map[string]any
}

// has reports whether the entry's field set holds the field at path, each
// element being a field name.
func (e entry) has(path ...string) bool {
	set := e.fields
	for _, name := range path {
		next, ok := set["f:"+name].(map[string]any)
		if !ok {
			return false
		}
		set = next
	}
	return true
}

// keys returns the map keys or field names the entry holds below field.
func (e entry) keys(field string) []string {
	set, _ := e.fields["f:"+field].(map[string]any) //nolint:errcheck // an absent field holds no keys
	var out []string
	for k := range set {
		if len(k) > 2 && k[:2] == "f:" {
			out = append(out, k[2:])
		}
	}
	return out
}

// entries reads the managed fields of obj. ok is false when there are none or
// one of them cannot be read: ownership is then not known.
func entries(obj *unstructured.Unstructured) (out []entry, ok bool) {
	managed := obj.GetManagedFields()
	if len(managed) == 0 {
		return nil, false
	}
	for i := range managed {
		m := &managed[i]
		if m.FieldsType != "FieldsV1" || m.FieldsV1 == nil {
			return nil, false
		}
		raw, err := json.Marshal(m.FieldsV1)
		if err != nil {
			return nil, false
		}
		var fields map[string]any
		if err := json.Unmarshal(raw, &fields); err != nil {
			return nil, false
		}
		out = append(out, entry{
			manager:     m.Manager,
			applied:     m.Operation == metav1.ManagedFieldsOperationApply,
			subresource: m.Subresource,
			fields:      fields,
		})
	}
	return out, true
}
