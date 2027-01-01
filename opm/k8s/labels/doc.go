// Package labels is the OPM label vocabulary for Kubernetes objects: the keys
// and values the cli and the controller read and write, and [IsOPMManagedBy],
// which recognises every managed-by value an OPM runtime has stamped. Besides
// the labels it names three annotations. [AnnotationAdopt] hands a live object to
// a module instance; only a user writes it, on the object. [AnnotationKeep]
// marks an object that OPM does not delete; the author of a module or a user
// writes it. [AnnotationUnmanagedFields] names fields that OPM leaves alone; a
// user, another program or the author of a module writes it. No OPM runtime
// writes any of them by itself.
//
// Two more annotations stand on a Namespace, [AnnotationSuspend] and
// [AnnotationPrune], which only a user writes too. [SuspendMark] and
// [PruneMark] say what their values mean, so that every frontend reads them
// alike.
//
// The package names and recognises labels. It never stamps them on rendered
// objects: core's CUE stamps those at render, where #runtimeName fills the
// managed-by value for the runtime that renders (enhancement 0012). The only labels a
// frontend writes itself are the ones on its own bookkeeping objects, such as
// the cli's inventory Secret; each constant's doc says who writes it.
//
// It is part of the Kubernetes tier beside the kernel and imports nothing
// outside the Go standard library, which a depguard rule in .golangci.yml
// enforces, so a frontend can read the vocabulary without the rest of the
// tier.
package labels

// Design record behind the package doc above, for maintainers: the
// Kubernetes tier beside the kernel is ADR-011.
