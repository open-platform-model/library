// Package object turns the kernel's compiled output into Kubernetes objects
// and holds the Kubernetes facts about them that every frontend shares. It is
// part of the Kubernetes tier beside the kernel: the kernel never imports it,
// a depguard rule in .golangci.yml keeps it that way, and a frontend that
// applies to Kubernetes uses it instead of a copy of its own.
//
// A [kernel.Compiled] holds one rendered object as JSON bytes with its
// instance, component and transformer provenance, and no CUE value: the kernel
// exported the object once when it rendered, so a held result keeps no build
// alive and the tier imports no CUE SDK.
// [Export] takes the compiled objects of a render, [kernel.RenderResult]'s
// Compiled, and hands back, index-aligned, the JSON bytes of each, the object
// decoded from those same bytes and the provenance, so a digest, the apply
// objects and the inventory entries all read one result and nothing exports
// twice.
//
// [Weight] is the kind-class order every Kubernetes frontend applies by:
// definitions before their users on apply, the reverse on delete (enhancement 0012).
// It agrees with the staged apply order of Flux's ssa package wherever Flux
// orders two kinds, so an engine that applies through Flux only refines it.
// [Sort] orders by it, and [Stages] cuts an apply set into stages: the cluster
// definitions, then one stage per weight.
//
// [Duplicates] finds rendered objects that share one Kubernetes apply
// identity, so a runtime can refuse the render instead of letting the last
// write silently overwrite the first. Two objects with the same API group,
// kind, namespace and name reach apply as two writes to one object, whatever
// version of the group each names. Nothing in the kernel notices:
// kernel.Compiled deliberately carries no platform vocabulary, and Render
// never reads kind or metadata. Duplicates takes the render's compiled
// objects and returns every identity two or more of them share, each row
// naming the identity and every producing component and transformer in
// render order. It reads exactly four fields from the JSON of each object
// (apiVersion, kind, metadata.namespace, metadata.name) and validates nothing
// else. An object with no kind or no metadata.name, and JSON that is not an
// object, is not a Kubernetes object: it is skipped, never refused, because a
// frontend that requires manifests already fails at conversion with a better
// message. [DuplicateIdentitiesError] turns
// the rows into the refusal itself, worded once so every runtime says the
// same thing. A runtime calls it between render and apply, on the
// []*kernel.Compiled the kernel returned: the cli in its render workflow, so
// build refuses what apply would, and the controller before it builds
// inventory entries.
package object

// Design records behind the package doc above, for maintainers: the
// Kubernetes tier beside the kernel is ADR-011; the lifetime of a render's
// build is ADR-007.
