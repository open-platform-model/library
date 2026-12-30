package labels

// Annotation keys of a namespace mark.
const (
	// AnnotationSuspend is the suspend mark of a Namespace.
	AnnotationSuspend = ""

	// AnnotationPrune is the prune mark of a Namespace.
	AnnotationPrune = ""
)

// NamespaceMark is what a mark on a Namespace says.
type NamespaceMark struct {
	Set     bool
	Value   bool
	Invalid bool
	Written string
}

// SuspendMark reads the suspend mark from the annotations of a Namespace.
func SuspendMark(annotations map[string]string) NamespaceMark {
	return NamespaceMark{}
}

// PruneMark reads the prune mark from the annotations of a Namespace.
func PruneMark(annotations map[string]string) NamespaceMark {
	return NamespaceMark{}
}
