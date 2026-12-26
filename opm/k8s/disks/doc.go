// Package disks is the guard that keeps a stateful app from starting on an
// empty disk while the disk it used still holds its data.
//
// A StatefulSet can get the disk of a volume in two ways: the pod template
// mounts one PersistentVolumeClaim by name, or a claim template makes
// Kubernetes create the claim "<volume>-<statefulset>-<ordinal>" for each
// copy. A new version that changes from one to the other, or from one claim
// name to another, mounts another claim. When the StatefulSet is replaced,
// the app starts on that claim, new and empty or left over from an earlier
// apply, and reports Ready.
//
// [Moves] finds those changes from the rendered objects and from objects the
// frontend has read, and [Message] words the refusal. A frontend that targets
// Kubernetes calls them before its first write, in an apply, in a dry run and
// in a diff, and writes nothing when [Moves] returns a move. No setting of a
// frontend switches the rule off: not a forced apply, not a data policy and
// not a request to delete data. The way out is in the message.
//
// The frontend reads for one instance:
//
//   - the live StatefulSet of every StatefulSet in the render, when there is
//     one;
//   - the PersistentVolumeClaims of the namespace that carry the label
//     [github.com/open-platform-model/library/opm/k8s/labels.ModuleInstanceName]
//     with the instance name;
//   - each claim [ClaimNames] lists, by name, because a claim made by hand
//     can lack that label. Skipping this read lets the guard pass.
//
// A read of a claim that the API server forbids goes into
// [Input.Unreadable]. A read that fails in another way is the frontend's to
// report: the guard has no verdict without it.
//
// Only the claim of the first copy is compared. What the guard cannot judge:
//
//   - A volume that is renamed is a new volume. So is one of a component or
//     instance that is renamed, when no live StatefulSet of the same name
//     mounts its claim.
//   - A move that was interrupted after the old claim was deleted and before
//     the new one was made leaves no claim to see, and both versions pass. The
//     data is then only on the volume behind the deleted claim.
//   - Only a rendered StatefulSet is judged: an app that becomes a Deployment
//     or another kind is not.
//   - A claim without the instance label is taken to hold data only when a
//     live StatefulSet uses it.
//
// The package holds no client and does no I/O.
package disks
