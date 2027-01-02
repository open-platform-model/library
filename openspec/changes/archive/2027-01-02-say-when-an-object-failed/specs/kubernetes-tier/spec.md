# Delta for the Kubernetes tier

## MODIFIED Requirements

### Requirement: Readiness statuses and evaluation rules are the cli's
A status SHALL be one of the strings `Ready`, `NotReady`, `Complete`, `Unknown`, `Missing`, `Applied` and `Bound`, byte-equal to the cli's `internal/kubernetes/health.go` at cli `bd4d1a7c`, or, for a PersistentVolumeClaim, the raw value of its `status.phase`. The evaluation rules SHALL be the cli's at that commit, except that the API group and the generation count too. Source: enhancement 0012 (the fenced Kubernetes tier); ADR-013, decision f5.

#### Scenario: The status strings match the cli's output

- **WHEN** a table test pins each status constant to its literal
- **THEN** the seven constants are `Ready`, `NotReady`, `Complete`, `Unknown`, `Missing`, `Applied` and `Bound`

### Requirement: Any other kind reports its Ready condition
Any kind that no other requirement judges SHALL be `NotReady` when its status is about an earlier generation (Requirements: A status about an earlier generation is not ready, and An object without a Ready condition waits for one report about its generation). Otherwise it SHALL be `Ready` when its `Ready` condition is `True`, `NotReady` when that condition has any other status, and `Applied` when it has no `Ready` condition.
**Source**: enhancement 0012 ("The Kubernetes runtime decisions live in a fenced tier, `opm/k8s`, beside the kernel and inside the library module"); ADR-013, decision f5.

#### Scenario: A custom resource without a Ready condition counts as applied

- **WHEN** an object of an unlisted kind with no `Ready` condition is evaluated
- **THEN** its status is `Applied`, and that status is healthy

## ADDED Requirements

### Requirement: A status about an earlier generation is not ready
The status of an object of a kind without a rule of its own SHALL be about an earlier generation when `status.observedGeneration`, or the `observedGeneration` of its `Ready` condition, is greater than zero and smaller than `metadata.generation`. Zero and an absent field SHALL say nothing.

#### Scenario: The status is about an earlier generation

- **WHEN** a custom resource at generation 3 has the `Ready` condition `True`, and its status or that condition observed generation 2
- **THEN** its status is `NotReady`

#### Scenario: An old status without a Ready condition

- **WHEN** a custom resource at generation 3 has no `Ready` condition, and its status observed generation 2
- **THEN** its status is `NotReady`

#### Scenario: The observed generation is never filled

- **WHEN** a custom resource has the `Ready` condition `True` and an observed generation of 0, or none
- **THEN** its status is `Ready`

### Requirement: An object without a Ready condition waits for one report about its generation
An object of a kind without a rule of its own and without a `Ready` condition SHALL be `NotReady` while every generation that `status` and the conditions under `status.conditions` and `status.parents` name is an earlier one. Zero and an absent field SHALL say nothing. This SHALL NOT hold for a `CustomResourceDefinition` of Kubernetes.

#### Scenario: A gateway program has not read a changed route

- **WHEN** a route at generation 2 has conditions under `status.parents`, and all of them observed generation 1
- **THEN** its status is `NotReady`

#### Scenario: One of two gateway programs has read the route

- **WHEN** a route at generation 2 has the conditions of two parents, and those of one observed generation 2
- **THEN** its status is `Applied`

#### Scenario: A definition after a storage migration

- **WHEN** a `CustomResourceDefinition` of `apiextensions.k8s.io` has changed, and only the condition of its last storage migration names a generation, an earlier one
- **THEN** its status is `Applied`

#### Scenario: No condition names a generation

- **WHEN** an object has no `Ready` condition, and its conditions name no generation
- **THEN** its status is `Applied`

### Requirement: A kind of another API group has no rule of Kubernetes
A rule for a kind of Kubernetes SHALL count only for an object of the core group, of a group whose name has no dot, or of a group whose name ends in `.k8s.io`. An object of every other group SHALL be judged as a kind without a rule of its own, also when its kind has a name that Kubernetes uses, save for a workload without a `Ready` condition, and `ProgressDeadlineExceeded` SHALL report nothing for it.

#### Scenario: A Knative service is not ready

- **WHEN** a `Service` of the group `serving.knative.dev` has the `Ready` condition `False`
- **THEN** its status is `NotReady`

### Requirement: A foreign workload without a Ready condition is judged by its rollout
A `Deployment`, a `StatefulSet` or a `DaemonSet` of a group that is not of Kubernetes and without a `Ready` condition SHALL be judged by the rule of Kubernetes for that kind when its status has a field of a rollout, or when it has no status yet. Every other one SHALL be judged as a kind without a rule of its own.

#### Scenario: The pods of an OpenKruise workload still start

- **WHEN** a `StatefulSet` of `apps.kruise.io` reports fewer ready replicas than it wants
- **THEN** its status is `NotReady`

#### Scenario: A foreign workload has another status

- **WHEN** a foreign `Deployment` has a status without a `Ready` condition and without a field of a rollout
- **THEN** its status is `Applied`

#### Scenario: A foreign workload has no status yet

- **WHEN** a foreign `StatefulSet` was just made and has no status
- **THEN** its status is `NotReady`

### Requirement: The groups of Kubernetes keep their rules
The rules for the kinds of Kubernetes SHALL count in each group and version that has had them.

#### Scenario: An old group of Kubernetes

- **WHEN** a `Deployment` of the group `extensions` or an `Ingress` of the group `networking.k8s.io` is evaluated
- **THEN** the rule for that kind counts

### Requirement: An object has failed only when Kubernetes says so
`opm/k8s/health` SHALL report through `Failed` whether Kubernetes says that an object has failed for good, with the reason. The reason SHALL be `JobFailed` for a Job of the group `batch` that has the condition `Failed` with status `True` and is not `Complete`, and `ProgressDeadlineExceeded` for a Deployment that the function of that name reports. For every other object it SHALL report no failure and no reason. The status of a failed object SHALL stay `NotReady`.

#### Scenario: A Job ended in failure

- **WHEN** a Job has the condition `Failed` with status `True`
- **THEN** it has failed with the reason `JobFailed`, and `Evaluate` answers `NotReady`

#### Scenario: A Job is still at work

- **WHEN** a Job has failed pods and no `Failed` condition with status `True`
- **THEN** it has not failed

#### Scenario: A Deployment is stuck

- **WHEN** a Deployment whose generation is observed is past its progress deadline
- **THEN** it has failed with the reason `ProgressDeadlineExceeded`

#### Scenario: The deadline belongs to an earlier generation

- **WHEN** a Deployment reports the passed deadline and has not observed its current generation
- **THEN** it has not failed

#### Scenario: Another kind is not healthy

- **WHEN** a StatefulSet, a claim in the phase `Lost`, or a custom resource with a `Failed` condition is asked about
- **THEN** it has not failed
