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
**Decision**: Each of the two counts when it is there and smaller than `metadata.generation`. In the conditions, only the one of `Ready` counts. The rule holds also without a `Ready` condition. Where neither is there, the object is judged as before.
**Rationale**: A status that says itself that it is old proves nothing. One that says nothing cannot be held against its controller.

Zero counts as not there. A generation begins at one, and some programs write the field and never fill it: their objects would never become ready.
