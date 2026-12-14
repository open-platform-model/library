package object

import (
	"fmt"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/kernel"
)

// Exported is one Resource after its single export: the JSON bytes CUE
// emitted, the object decoded from those same bytes, and the provenance. It
// holds no CUE value, so it does not pin the build.
type Exported struct {
	// JSON is the CUE export of the value, field order as CUE emits it.
	JSON []byte

	// Object is decoded from JSON, not exported again. Object.Object is
	// never nil.
	Object *unstructured.Unstructured

	// Instance, Component and Transformer are the Resource's provenance.
	Instance    string
	Component   string
	Transformer string
}

// ExportStep names the step of [Export] that failed.
type ExportStep int

const (
	// ExportMarshal is the CUE export: the value would not export to JSON.
	ExportMarshal ExportStep = iota
	// ExportDecode is the decode: the JSON would not decode to an object.
	ExportDecode
)

// String returns "cue export" or "json decode".
func (s ExportStep) String() string {
	switch s {
	case ExportMarshal:
		return "cue export"
	case ExportDecode:
		return "json decode"
	default:
		return fmt.Sprintf("ExportStep(%d)", int(s))
	}
}

// ExportError is the failure of [Export] for one Resource: its position in
// the input, its summary, the step that failed and the cause.
type ExportError struct {
	// Index is the failing Resource's position in the input.
	Index int
	// Resource is the failing Resource's String().
	Resource string
	// Step is the step that failed.
	Step ExportStep
	// Component and Transformer name the pair that rendered the failing
	// object (compile-only stub; Export does not fill them yet).
	Component   string
	Transformer string
	// Err is the cause.
	Err error
}

// Error names the resource, its position and the step.
func (e *ExportError) Error() string {
	return fmt.Sprintf("export resource %d (%s): %s: %v", e.Index, e.Resource, e.Step, e.Err)
}

// Unwrap returns the cause.
func (e *ExportError) Unwrap() error { return e.Err }

// Export exports each resource from CUE exactly once, in input order, and
// returns one [Exported] per input, index-aligned. Each object is decoded from
// the bytes of that one export. A value whose JSON is not an object (a list,
// a string or null) fails at [ExportDecode]. Export stops at the first
// failure and returns an *[ExportError].
//
// Export never changes or drops its input. The caller drops its Resources
// after the export to release the CUE build they pin. A nil Resource in the
// input, or one with no CUE value, fails at [ExportMarshal].
//
// Compile-only stub of the new form: it takes the compiled objects of a
// render and is not implemented yet.
func Export(compiled []*kernel.Compiled) ([]Exported, error) {
	panic("not implemented")
}
