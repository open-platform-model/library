package object

import (
	"errors"
	"fmt"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/kernel"
)

// Exported is one rendered object read from its JSON: the bytes the kernel
// made, the object decoded from those same bytes, and the provenance. It holds
// no CUE value.
type Exported struct {
	// JSON is the object as the kernel exported it, field order as the build
	// emits it. It is the slice of the [kernel.Compiled], not a copy: the
	// bytes are read-only.
	JSON []byte

	// Object is decoded from JSON. Object.Object is never nil.
	Object *unstructured.Unstructured

	// Instance, Component and Transformer are the provenance of the
	// [kernel.Compiled].
	Instance    string
	Component   string
	Transformer string
}

// errNotObject is the cause of a decode that yields no object map.
var errNotObject = errors.New("the JSON is not an object")

// ExportError is the failure of [Export] for one compiled object: its position
// in the input, the pair that rendered it, and the cause.
type ExportError struct {
	// Index is the failing entry's position in the input.
	Index int
	// Component and Transformer name the pair that rendered the failing
	// object. Both are empty for a nil entry.
	Component   string
	Transformer string
	// Err is the cause.
	Err error
}

// Error names the position and the pair.
func (e *ExportError) Error() string {
	return fmt.Sprintf("export object %d (component %q, transformer %q): %v", e.Index, e.Component, e.Transformer, e.Err)
}

// Unwrap returns the cause.
func (e *ExportError) Unwrap() error { return e.Err }

// Export reads each compiled object of a render from its JSON, in input order,
// and returns one [Exported] per input, index-aligned. Each object is decoded
// from the bytes of its [kernel.Compiled]; no export from CUE happens here,
// since the kernel exported the object once when it rendered.
//
// A whole number inside the range of int64 becomes an int64, exactly. One
// outside it becomes a float64, as the Kubernetes API machinery reads it, and
// is rounded: a rendered object may hold one for good reason, such as the
// maximum of a CustomResourceDefinition schema, and Export refuses no object
// the API server takes. [Decode], which reads what a user writes, refuses such
// a number instead. The JSON bytes keep every number as the kernel wrote it.
//
// Bytes that are not JSON, JSON that is not an object (a list, a string or
// null), a number outside the range of float64 and a nil entry fail the
// export. Export stops at the first failure and returns an *[ExportError] with
// no result.
//
// Export never changes its input. Each Exported.JSON is the slice of its
// entry, not a copy, so the bytes stay read-only. A nil entry has an empty
// pair in its error.
func Export(compiled []*kernel.Compiled) ([]Exported, error) {
	out := make([]Exported, len(compiled))
	for i, c := range compiled {
		if c == nil {
			return nil, &ExportError{Index: i, Err: errors.New("nil entry")}
		}
		obj, err := decode(c.JSON, false)
		if err != nil {
			return nil, &ExportError{Index: i, Component: c.Component, Transformer: c.Transformer, Err: err}
		}
		out[i] = Exported{
			JSON:        c.JSON,
			Object:      &unstructured.Unstructured{Object: obj},
			Instance:    c.Instance,
			Component:   c.Component,
			Transformer: c.Transformer,
		}
	}
	return out, nil
}
