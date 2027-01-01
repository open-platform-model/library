package ownership

import "github.com/open-platform-model/library/opm/k8s/labels"

// The allowed values of the keep annotation.
const (
	keepTrue  = "true"
	keepFalse = "false"
)

// MarkedKeep reports whether the annotations keep an object from being
// deleted: [labels.AnnotationKeep] is there and its value is not "false". A
// value that is not allowed keeps the object too, because an object that stayed
// by mistake can be deleted later and a deleted one does not come back;
// [InvalidKeep] finds such a value.
func MarkedKeep(annotations map[string]string) bool {
	value, marked := annotations[labels.AnnotationKeep]
	return marked && value != keepFalse
}

// InvalidKeep returns the value of [labels.AnnotationKeep] as written, and
// true, when it is neither "true" nor "false", so that a frontend can report
// it. The comparison is exact: another case or a space around the value is not
// allowed. It returns the empty string and false when the value is allowed or
// the annotation is not there; an annotation with an empty value is not
// allowed, and returns the empty string and true.
func InvalidKeep(annotations map[string]string) (value string, invalid bool) {
	value, marked := annotations[labels.AnnotationKeep]
	if !marked || value == keepTrue || value == keepFalse {
		return "", false
	}
	return value, true
}
