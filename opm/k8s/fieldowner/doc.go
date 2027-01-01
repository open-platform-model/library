// Package fieldowner judges what a server-side apply cannot do on its own,
// from the field managers the live object records. It is part of the
// Kubernetes tier beside the kernel.
//
// [HandOverReplicas] answers for a Deployment or a StatefulSet that no longer
// renders spec.replicas, because an autoscaler takes over: an apply that drops
// a field which only its own manager holds resets the field to its default,
// one replica, before the autoscaler acts. [RemovedSecretKeys] answers for the
// keys of a Secret that were written through stringData: the API server merges
// stringData into data and records no owner for the data keys, so an apply
// that leaves a key out does not remove it. [TakeOverRefused] answers for an
// apply that the API server refused, because another field manager holds a
// list entry that the render replaced, or a field that excludes a rendered one.
// [KeepUnmanaged] answers for an object that names fields which OPM leaves
// alone: an apply would set them to the value of the module. Call it first, and
// give its result to the others as the rendered object.
//
// All are pure functions over the live object, the rendered object and the
// names of the frontend's field managers, and for a refused apply its error.
// They read no cluster and change neither object; the frontend performs the
// action. Read the live object with
// its managed fields, uncached, before the apply: the apply itself rewrites
// the record the verdicts read. A live object whose managed fields are absent
// or cannot be read gives no action, and an unmanaged field then keeps its
// live value.
//
// A frontend passes every name an OPM runtime applies with, not only its own,
// so that an object handed from one runtime to another is judged the same.
//
// [KeepSetByHand] judges the keep annotation in the same way: whether an apply
// would take over a mark that a user set, because the module writes another
// value, such as "false". It is the one verdict that does not need an owner it can read: a
// mark counts as set by hand unless only the OPM runtimes hold it.
package fieldowner
