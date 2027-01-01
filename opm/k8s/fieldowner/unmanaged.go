package fieldowner

import "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

// Unmanaged is what to apply when an object names fields that OPM leaves
// alone.
type Unmanaged struct {
	// Apply is the object to apply.
	Apply *unstructured.Unstructured
	// Differs are the named fields whose live value is not the rendered one.
	Differs []string
	// NotFound are the lines that name no field.
	NotFound []string
}

// KeepUnmanaged does not leave any field alone yet.
func KeepUnmanaged(in Input) Unmanaged {
	return Unmanaged{Apply: in.Rendered}
}
