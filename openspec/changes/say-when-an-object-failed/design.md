# Design

## Research & Decisions

### A question of its own

**Context**: The statuses are printed and compared by the frontends.
**Decision**: `Failed` is a function beside `Evaluate`, and a failed object still has the status `NotReady`.
**Rationale**: Whoever compares with `NotReady` goes on working, and the printed words stay.

### Failed only when Kubernetes says so

**Decision**: A Job of the group `batch` whose `Failed` condition is true and that does not count as complete, and a Deployment as `ProgressDeadlineExceeded` judges it. Nothing is derived from counts, restarts or time.
**Rationale**: A wrong "failed" is worse than a slow one.

### What says that a status is about an earlier generation

**Context**: Kinds without a rule of their own, custom resources above all, record the generation that their controller saw in `status.observedGeneration`, in the condition, in both or nowhere.
**Decision**: Each of the two counts when it is there and smaller than `metadata.generation`. Where there is a `Ready` condition, only that one counts among the conditions. The rule holds also without a `Ready` condition. Where neither is there, the object is judged as before.
**Rationale**: A status that says itself that it is old proves nothing. One that says nothing cannot be held against its controller.

Zero counts as not there. A generation begins at one, and some programs write the field and never fill it: their objects would never become ready.

### An object without a Ready condition

**Context**: A route and a gateway have no `Ready` condition. Their gateway program writes the generation into each condition, a route has one list of conditions for each gateway, and some programs leave an old condition behind for good.
**Decision**: The object is not ready while every report that names a generation names an earlier one: `status.observedGeneration`, `status.conditions` and `status.parents[].conditions`. One report about the current generation is enough to count as applied. What the report says does not count: a route that the gateway read and refused stays `Applied`.
**Rationale**: To wait for all reports could mean to wait for ever. Tried with the statuses that Traefik wrote: before the change, after it with Traefik stopped, and after Traefik read it.
**Exception**: A custom resource definition. A storage migration, which Kubernetes 1.37 and later allow by default, leaves the condition `StorageMigrating` with the generation of that time, and the other conditions name none. A definition that is changed later would never be healthy again.
**Limit**: Conditions in other places, such as `status.listeners` of a gateway or `status.ancestors` of a policy, are not read. A changed route stays not ready when its gateway program does not run.

### Whose kind it is

**Context**: Knative has a `Service`, Calico a `NetworkPolicy` and Volcano a `Job`. By the name of the kind alone they were judged by the rules of Kubernetes.
**Decision**: A group belongs to Kubernetes when its name has no dot (`apps`, `batch`, `extensions`, the core group) or ends in `.k8s.io`. Every other group is foreign, and its kinds are judged as custom kinds.
**Rationale**: A custom resource definition must have a group with a dot, and the suffix `.k8s.io` is protected by the API server. So no list of groups has to be kept up to date.
**Limit**: A foreign kind without a `Ready` condition and without an old generation is `Applied`. The `Job` of Volcano was never healthy before and is now healthy at once. The `StatefulSet` and the `DaemonSet` of OpenKruise, with the status fields of Kubernetes, were judged by their rollout before.
