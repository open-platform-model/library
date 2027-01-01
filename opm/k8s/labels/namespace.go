package labels

// Annotation keys of a Kubernetes Namespace. An administrator sets them on the
// Namespace; no OPM runtime writes them. The allowed values are "true" and
// "false".
const (
	// AnnotationSuspend holds the apps of the namespace as they are, those that
	// the controller manages. [SuspendMark] reads it.
	AnnotationSuspend = "opmodel.dev/suspend"

	// AnnotationPrune says whether the controller deletes the objects of the
	// apps that it manages in the namespace, when an app is deleted and when a
	// new version no longer has them. [PruneMark] reads it.
	AnnotationPrune = "opmodel.dev/prune"
)

// NamespaceMark is what one of the annotations [AnnotationSuspend] and
// [AnnotationPrune] on a Namespace says. The zero value is a mark that is not
// there.
type NamespaceMark struct {
	// Set reports whether the annotation is there. Value counts only then.
	Set bool

	// Value is what counts. When Invalid is true it is the careful side: a
	// suspend mark is true, a prune mark is false.
	Value bool

	// Invalid reports whether the annotation is there with a value other than
	// "true" and "false", so that a frontend can report it as an error. The
	// comparison is exact: another case, a space around the value and an empty
	// value are invalid.
	Invalid bool

	// Written is the value as it stands on the Namespace.
	Written string
}

// SuspendMark reads [AnnotationSuspend] from the annotations of a Namespace. A
// value that is not allowed suspends, so that a typing error lets no change
// through.
func SuspendMark(annotations map[string]string) NamespaceMark {
	return namespaceMark(annotations, AnnotationSuspend, true)
}

// PruneMark reads [AnnotationPrune] from the annotations of a Namespace. A
// value that is not allowed keeps the objects, because what stayed by mistake
// can be deleted later and what was deleted does not come back.
func PruneMark(annotations map[string]string) NamespaceMark {
	return namespaceMark(annotations, AnnotationPrune, false)
}

// namespaceMark reads the annotation key. careful is what counts for a value
// that is not allowed.
func namespaceMark(annotations map[string]string, key string, careful bool) NamespaceMark {
	written, set := annotations[key]
	if !set {
		return NamespaceMark{}
	}
	mark := NamespaceMark{Set: true, Written: written}
	switch written {
	case "true":
		mark.Value = true
	case "false":
	default:
		mark.Value, mark.Invalid = careful, true
	}
	return mark
}
