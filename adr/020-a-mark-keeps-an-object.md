# ADR-020: The delete verdict leaves a marked object in place

## Status

Accepted (2026-12-30). Reversibility: one-way after the first release. The key, its two values and the rule for any other value stand in modules and on objects in clusters, and another rule would delete what somebody marked.

## Context

OPM deletes nearly every object of a Module Instance: all of them when the instance is deleted, and the ones that a new version no longer contains after an apply. Only Namespaces and CustomResourceDefinitions stay always, and a frontend keeps the PersistentVolumeClaims of the inventory unless it is told otherwise.

Some objects hold something that exists nowhere else. A Secret can hold an encryption key. An operator makes a database and its volume claims from one object, and those claims are not in the inventory of the instance. When OPM deletes that object, Kubernetes removes what belongs to it, and the data goes with the claims. Neither the author of a module nor a user can say that one object stays.

Two frontends delete objects. Both ask `ownership.CanDelete` for each object when they delete an instance and when they prune. A frontend can also delete an object to create it again, because Kubernetes refuses a change or because a finished Job has to run anew. These deletes do not go through the verdict.

## Decision

The annotation `opmodel.dev/keep` on an object keeps it. The delete verdict reads it on the live object and skips the object with the reason `marked-keep`. It makes no difference who wrote the annotation, the module or a user, and the library never writes it. The rule counts for every kind.

The verdict judges the mark last, after the checks for a protected kind, a missing object, a foreign object, another owner and an adoption by another instance. The reason `marked-keep` therefore also says that the object is the instance's own. An object that is being deleted already proceeds, because nothing can stop that delete.

The values `true` and `false` are allowed, in small letters, and `false` is the same as no mark. Kubernetes stores any text, so OPM cannot refuse another value. Such a value keeps the object, and `ownership.InvalidKeep` returns it for a frontend to report. An object that stayed by mistake can be deleted later, and a deleted one does not come back.

A mark that a user set by hand wins over a module that writes another value, for example `false` because its author offers the mark as a setting that is off. An apply would write `false` over the mark without a word, and the next delete would take the object. A value that keeps the object too, such as the typing error `False`, is left out as well: applied, it would take the annotation from the user, and the next version of the module would take the mark off. Only the same value is applied, because Kubernetes then records both owners. `fieldowner.KeepSetByHand` finds this case from the managed fields, and the frontend leaves the annotation out of the apply. A mark that only the OPM runtimes hold came from an earlier version of the module, and a new version may take it off. A warning was rejected, because one that is missed costs the data.

`DeleteVerdict.Owned` tells whether the object is the instance's own, for a caller that asks the rule and deletes nothing. The other choice was an input that leaves out the mark. It was rejected, because the verdict inputs carry no field whose only effect is to lift a skip (ADR-016).

A frontend that deletes an object to create it again asks `ownership.MarkedKeep` itself before it does, on the live object and on the rendered one, and leaves a marked object alone. The version that brings the mark must not be the one that deletes the object. The one exception is a finished Job: it is deleted and runs anew when its render changes, marked or not, because it holds nothing but its log.

Leaving the rule for the delete of an instance and for a prune to each frontend was rejected: two copies would differ one day, and here a difference deletes data. A mark in the inventory was rejected: it would not see an annotation that a user sets by hand. Reading `helm.sh/resource-policy: keep` was rejected: modules carry it today without an effect, so reading it would change what they do.

Security: the change adds no input, trust boundary, secret or outbound call. Whoever may change an object can stop OPM from deleting it. That holds already for the annotation `opmodel.dev/adopt`.

## Consequences

**Positive:** One annotation protects an object when an instance is deleted and when it is pruned, in every frontend and with no rule of its own there. An object without the annotation gets the same verdict as before.

**Negative:** An object that was kept after its instance is gone is on no list. OPM cannot find or delete it later, and a user has to do it by hand.

**Trade-off:** The mark stops only OPM. `kubectl delete`, the delete of the namespace and the garbage collection of Kubernetes still remove the object. A mark on a volume claim does not help when the owner of the claim is deleted, so the mark belongs on the owner.

**Operational:** A frontend has to read the live object with its managed fields and ask `KeepSetByHand` before each apply, and wherever it compares the render with the live object. It passes the field manager names of all OPM runtimes. A frontend has to ask `MarkedKeep` where it deletes an object to create it again. The verdict does not see that delete. A frontend that reads "does not proceed" as "not the instance's own" has to ask `Owned` there. Otherwise a marked object falls off its inventory, or is reported as somebody else's.
