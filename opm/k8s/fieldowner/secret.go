package fieldowner

import (
	"slices"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// RemovedSecretKeys returns, sorted, the data keys of a live Secret that the
// caller has to remove itself: one of in.Managers wrote them through
// stringData, in.Rendered has them neither under data nor under stringData,
// and no other manager holds them under data or stringData. It returns nil for
// every other object, for an immutable Secret and when the ownership cannot be
// read.
//
// The frontend removes exactly these keys, for example with a JSON merge patch
// that sets each to null, before it applies the Secret: the apply drops the
// managed-fields entry that names them, so a removal that failed after the
// apply could not be found again. A Secret that is still rendered with
// stringData is judged the same way on every apply, so a key removed from it
// later is returned then.
func RemovedSecretKeys(in Input) []string {
	if !in.judgeable() || !mutableSecret(in.Live) {
		return nil
	}
	all, ok := entries(in.Live)
	if !ok {
		return nil
	}
	written := map[string]bool{}
	others := map[string]bool{}
	for _, e := range all {
		if !in.ours(e.manager) {
			for _, k := range slices.Concat(e.keys("data"), e.keys("stringData")) {
				others[k] = true
			}
			continue
		}
		if e.subresource == "" {
			for _, k := range e.keys("stringData") {
				written[k] = true
			}
		}
	}
	live := mapField(in.Live, "data")
	data, stringData := mapField(in.Rendered, "data"), mapField(in.Rendered, "stringData")
	var removed []string
	for k := range written {
		_, stored := live[k]
		_, inData := data[k]
		_, inStringData := stringData[k]
		if stored && !inData && !inStringData && !others[k] {
			removed = append(removed, k)
		}
	}
	slices.Sort(removed)
	return removed
}

func mutableSecret(obj *unstructured.Unstructured) bool {
	gvk := obj.GroupVersionKind()
	immutable, _, _ := unstructured.NestedBool(obj.Object, "immutable") //nolint:errcheck // the API server stores a boolean or nothing
	return gvk.Group == "" && gvk.Kind == "Secret" && !immutable
}

func mapField(obj *unstructured.Unstructured, name string) map[string]any {
	m, _ := obj.Object[name].(map[string]any) //nolint:errcheck // an absent or null field holds no keys
	return m
}
