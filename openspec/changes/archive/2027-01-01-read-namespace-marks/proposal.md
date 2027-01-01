## Why

Somebody who wants OPM to leave a whole namespace alone has to change each app in it, and an app that arrives later is not held. The same is true of protecting a namespace from deletions. The controller and the cli will read two marks on a Kubernetes Namespace for this. Both have to read a mark in the same way: when one of them takes a typing error for "delete" and the other for "keep", one of them says something wrong before data is deleted.

## What Changes

- Two new annotation keys for a Namespace: `opmodel.dev/suspend` and `opmodel.dev/prune`.
- Two functions read them, `labels.SuspendMark` and `labels.PruneMark`. The allowed values are `true` and `false`. For any other value the function returns the careful side (suspended, or kept) and the value as written, so that a frontend can report it.

Out of scope: watching or reading a Namespace, what a mark does to an app, how a mark, a setting of the app and a default combine, and what a user reads. The frontends do that.

SemVer: MINOR. Five exported names are added, and nothing changes for a consumer that does not call them.

## User stories

- As an administrator, I want one mark on a namespace to mean the same to the controller and to the cli, so that neither surprises me.
- As an administrator, I want a typing error in a mark to change and delete nothing, and to be reported, so that I can correct it without harm.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: the label vocabulary has the two marks of a Namespace and says what a value means.

## Enhancement

None.

## Impact

- `opm/k8s/labels`: two keys, one type and two functions. The package still imports only the standard library.
- opm-controller and the cli use them in changes of their own.
