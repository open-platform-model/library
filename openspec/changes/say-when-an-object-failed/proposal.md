# Proposal

## Why

`NotReady` says two things at once: an object is still on its way, or Kubernetes gave up on it. Who waits for an app then waits until the time is over, although a task ended in failure in the first second. And a custom resource counts as ready as soon as its `Ready` condition says so, also when that condition is about the version before the last change.

## What Changes

- `health.Failed` says whether Kubernetes reports that an object has failed for good, and why: a Job that ended in failure, or a Deployment past its progress deadline. Everything else that is not healthy is "not yet".
- `health.Evaluate` answers `NotReady` for an object whose status is about an earlier generation than the object has. This holds for every kind without a rule of its own: custom resources, and also kinds such as a ReplicaSet, a HorizontalPodAutoscaler or a Pod. An object without a `Ready` condition, such as a route, is `NotReady` while every report on it that names a generation names an earlier one.
- `health.Evaluate` and `health.ProgressDeadlineExceeded` look at the API group too: a kind of another group that shares its name with one of Kubernetes, such as the `Service` of Knative, is judged as a custom kind.

Out of scope: typical signs of trouble, such as a pod that crashes again and again. An app that crashes twice until its database is up is not broken. A custom resource with neither a `Ready` condition nor an observed generation still counts as applied.

## User stories

- As an instance owner, I want a wait to end as soon as a task has failed, so that my script does not wait for nothing.
- As an instance owner, I want a custom resource to count as healthy only when its controller has seen my change, so that "healthy" is about the version I applied.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: the verdict on a failed object, and the rule for kinds without a rule of their own.

## Enhancement

None.

## Impact

- Package: `opm/k8s/health`. Consumers: the CLI and the controller.
- SemVer: MINOR. Names are added, none is removed or changed. An object of a kind without a rule of its own can read `NotReady` for a while where it read `Ready` or `Applied`. A kind that shares its name with one of Kubernetes can change from healthy to not healthy without a change of its own, because its `Ready` condition counts now.
