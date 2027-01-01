## Why

OPM deletes nearly every object of an instance together with the instance. Some objects hold something that exists nowhere else: a Secret with an encryption key, or the object from which an operator makes a database and its volume claims. Kubernetes removes what belongs to a deleted object, so the data of such a database goes too, although OPM keeps the volume claims in its own inventory. Nobody can say today that one object stays.

## What Changes

- A new annotation, `opmodel.dev/keep`, marks an object that OPM does not delete. The author of a module or a user sets it. Its values are `true` and `false`. Any other value keeps the object too, and a frontend can report it.
- The delete verdict (`ownership.CanDelete`) skips a marked object of the instance with the new reason `marked-keep`, after all the checks it has today. So a deletion plan leaves the object in place, both when an instance is deleted and when a new version no longer contains the object.
- A verdict says whether the object is the instance's own (`DeleteVerdict.Owned`), for a frontend that asks the rule and deletes nothing.
- `fieldowner.KeepSetByHand` tells a frontend that its apply would take over a mark that a user set by hand, because the module writes another value, such as `false`. The frontend then leaves the annotation out of the apply.
- An object without the annotation gets the same verdict as before.

Out of scope: what each frontend prints, its question before a delete, its inventory, and the controller's delete and re-create of an object that Kubernetes refuses to change. The cli and opm-controller do that in their own repos. The annotation `helm.sh/resource-policy` has no effect, as today. A delete by anybody else, such as `kubectl delete`, the delete of a namespace or the garbage collection of Kubernetes, is not stopped.

SemVer: MINOR. Six exported names are added, and no name, signature or input changes. The change of behaviour is limited to objects that carry the new annotation.

## User stories

- As a module author, I want to mark an object in my module, so that deleting an instance does not delete the data of whoever installed it.
- As a user, I want to mark an object in my cluster by hand, so that it stays although the module does not say so.
- As a user, I want my mark to stay although the module writes another value, so that an apply does not take it off without a word.
- As a user, I want a typing error in the value to keep the object and to be reported, so that I do not lose data by it.
- As the maintainer of a frontend, I want the library to decide and to say why, so that every frontend keeps the same objects.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: the label vocabulary has the keep annotation, the delete verdict has the reason `marked-keep` and tells whether an object is the instance's own, and a deletion plan completes with a marked object.

## Enhancement

None.

## Impact

- `opm/k8s/labels`: one annotation key.
- `opm/k8s/ownership`: the mark, the reason, and the last check of the delete verdict.
- `opm/k8s/fieldowner`: the verdict on a mark that a user set.
- `opm/k8s/lifecycle`: no change in the code. An outcome can carry the new reason.
- Consumers: the cli and opm-controller compile unchanged and keep marked objects with this version. A frontend that reads "does not proceed" as "not ours" has to ask `Owned` there. Otherwise it treats a marked object as somebody else's, for example when it decides what stays in its inventory.
- A new ADR records the rule, and the glossary gets the term.
