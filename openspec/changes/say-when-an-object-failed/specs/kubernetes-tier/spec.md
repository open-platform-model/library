# Delta for the Kubernetes tier

## MODIFIED Requirements

### Requirement: Readiness statuses and evaluation rules are the cli's
A status SHALL be one of the strings `Ready`, `NotReady`, `Complete`, `Unknown`, `Missing`, `Applied` and `Bound`, byte-equal to the cli's `internal/kubernetes/health.go` at cli `bd4d1a7c`, or, for a PersistentVolumeClaim, the raw value of its `status.phase`. The evaluation rules SHALL be the cli's at that commit, except that an object of a kind without a rule of its own is also held against its generation. Source: enhancement 0012 (the fenced Kubernetes tier); ADR-013, decision f5.

#### Scenario: The status strings match the cli's output

- **WHEN** a table test pins each status constant to its literal
- **THEN** the seven constants are `Ready`, `NotReady`, `Complete`, `Unknown`, `Missing`, `Applied` and `Bound`

### Requirement: Any other kind reports its Ready condition
Any kind that no other requirement judges SHALL be `NotReady` when its status is about an earlier generation (Requirement: A status about an earlier generation is not ready). Otherwise it SHALL be `Ready` when its `Ready` condition is `True`, `NotReady` when that condition has any other status, and `Applied` when it has no `Ready` condition.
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
