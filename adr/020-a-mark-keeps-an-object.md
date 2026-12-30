# ADR-020: A mark on an object keeps it from every delete of OPM

## Status

Accepted (2026-12-30). Reversibility: one-way after the first release. The key, its two values and the rule for any other value stand in modules and on objects in clusters, and another rule would delete what somebody marked.

## Context

OPM deletes nearly every object of a Module Instance: all of them when the instance is deleted, and the ones that a new version no longer contains after an apply. Only Namespaces and CustomResourceDefinitions stay always, and a frontend keeps the PersistentVolumeClaims of the inventory unless it is told otherwise.

Some objects hold something that exists nowhere else. A Secret can hold an encryption key. An operator makes a database and its volume claims from one object, and those claims are not in the inventory of the instance. When OPM deletes that object, Kubernetes removes what belongs to it, and the data goes with the claims. Neither the author of a module nor a user can say that one object stays.

Two frontends delete objects, and both ask `ownership.CanDelete` for each object before they do.

## Decision

The annotation `opmodel.dev/keep` on an object keeps it. The delete verdict reads it on the live object and skips the object with the reason `marked-keep`. It makes no difference who wrote the annotation, the module or a user, and the library never writes it. The rule counts for every kind.

The verdict judges the mark last, after the checks for a protected kind, a missing object, a foreign object, another owner and an adoption by another instance. The reason `marked-keep` therefore also says that the object is the instance's own. An object that is being deleted already proceeds, because nothing can stop that delete.

The values `true` and `false` are allowed, in small letters, and `false` is the same as no mark. Kubernetes stores any text, so OPM cannot refuse another value. Such a value keeps the object, and `ownership.InvalidKeep` returns it for a frontend to report. An object that stayed by mistake can be deleted later, and a deleted one does not come back.

`DeleteVerdict.Owned` tells whether the object is the instance's own, for a caller that asks the rule and deletes nothing. The other choice was an input that leaves out the mark. It was rejected, because the verdict inputs carry no field whose only effect is to lift a skip (ADR-016).

A check in each frontend was rejected: two copies would differ one day, and here a difference deletes data. A mark in the inventory was rejected: it would not see an annotation that a user sets by hand. Reading `helm.sh/resource-policy: keep` was rejected: modules carry it today without an effect, so reading it would change what they do.

Security: the change adds no input, trust boundary, secret or outbound call. Whoever may change an object can stop OPM from deleting it. That holds already for the annotation `opmodel.dev/adopt`.

## Consequences

**Positive:** One annotation protects an object from a delete by every frontend, and no frontend has code of its own for it. An object without the annotation gets the same verdict as before.

**Negative:** An object that was kept after its instance is gone is on no list. OPM cannot find or delete it later, and a user has to do it by hand.

**Trade-off:** The mark stops only OPM. `kubectl delete`, the delete of the namespace and the garbage collection of Kubernetes still remove the object. A mark on a volume claim does not help when the owner of the claim is deleted, so the mark belongs on the owner.

**Operational:** A frontend that reads "does not proceed" as "not the instance's own" has to ask `Owned` there. Otherwise a marked object falls off its inventory, or is reported as somebody else's.
