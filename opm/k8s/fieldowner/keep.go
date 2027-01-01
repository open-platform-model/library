package fieldowner

import (
	"github.com/open-platform-model/library/opm/k8s/labels"
	"github.com/open-platform-model/library/opm/k8s/ownership"
)

// KeepSetByHand reports whether the apply of Rendered would take over a mark
// that a user set by hand: Rendered carries [labels.AnnotationKeep] with
// another value than the live object, the live value holds the object, and it
// is not only the OPM runtimes that hold the annotation. The caller then
// leaves the annotation out of what it applies, so that only a user takes the
// mark off.
//
// It makes no difference whether the rendered value holds the object too. An
// apply that changes the value takes the annotation from the user, and a later
// version of the module could then take the mark off. An apply of the same
// value takes nothing: the API server records both as owners. A wrong rendered
// value is still the module's fault to correct, so the caller reports it
// ([ownership.InvalidKeep] of Rendered) also when it leaves the annotation out.
//
// A mark that only the OPM runtimes hold came from an earlier version of the
// module, and a new version may take it off. When the managed fields do not say
// who holds the annotation, it counts as set by hand, because an object that
// stayed by mistake can be deleted later.
func KeepSetByHand(in Input) bool {
	if !in.judgeable() {
		return false
	}
	value, set := in.Rendered.GetAnnotations()[labels.AnnotationKeep]
	live := in.Live.GetAnnotations()
	if !set || !ownership.MarkedKeep(live) || value == live[labels.AnnotationKeep] {
		return false
	}
	return !onlyOursHoldKeep(in)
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
