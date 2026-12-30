package fieldowner

import (
	"github.com/open-platform-model/library/opm/k8s/labels"
	"github.com/open-platform-model/library/opm/k8s/ownership"
)

// KeepSetByHand reports whether the apply of Rendered would take off a mark
// that a user set by hand: Rendered carries [labels.AnnotationKeep] with a
// value that does not hold the object, the annotation of the live object holds
// it, and it is not only the OPM runtimes that hold the annotation. The caller
// then leaves the annotation out of what it applies, so that only a user takes
// the mark off.
//
// A mark that only the OPM runtimes hold came from an earlier version of the
// module, and a new version may take it off. When the managed fields do not say
// who holds the annotation, it counts as set by hand, because an object that
// stayed by mistake can be deleted later.
func KeepSetByHand(in Input) bool {
	if !in.judgeable() {
		return false
	}
	rendered := in.Rendered.GetAnnotations()
	if _, set := rendered[labels.AnnotationKeep]; !set || ownership.MarkedKeep(rendered) {
		return false
	}
	return ownership.MarkedKeep(in.Live.GetAnnotations()) && !onlyOursHoldKeep(in)
}

// onlyOursHoldKeep reports whether an OPM runtime holds the keep annotation of
// the live object, and nobody else does.
func onlyOursHoldKeep(in Input) bool {
	all, ok := entries(in.Live)
	if !ok {
		return false
	}
	held := false
	for _, e := range all {
		if !e.has("metadata", "annotations", labels.AnnotationKeep) {
			continue
		}
		if !in.ours(e.manager) {
			return false
		}
		held = true
	}
	return held
}
