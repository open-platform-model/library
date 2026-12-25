## ADDED Requirements

### Requirement: The field owner verdicts read the managed fields and perform nothing
`opm/k8s/fieldowner` SHALL judge from the live object, the rendered object and the field manager names the caller passes. It SHALL read no cluster and change neither object, and it SHALL give no action when the managed fields of the live object are absent or cannot be read, when the object does not exist, or when it is being deleted.

#### Scenario: Unreadable ownership gives no action

- **WHEN** a live object carries no managed fields that can be read
- **THEN** there is no hand-over and no key to remove

### Requirement: A dropped replica count is handed over before the apply
For a Deployment or a StatefulSet whose rendered object has no `spec.replicas`, where a passed manager applied that field and no other manager holds it, the package SHALL return a server-side apply document of apiVersion, kind, name, namespace and `spec.replicas` at the live value, with a field manager name of its own. In every other case it SHALL return nothing.

#### Scenario: An autoscaler takes over

- **WHEN** a render drops `spec.replicas` of a workload that one of the passed managers applied
- **THEN** the returned document sets the live count under the hand-over manager

#### Scenario: The field has another holder

- **WHEN** the hand-over manager or a scale subresource writer holds `spec.replicas`
- **THEN** there is no hand-over

### Requirement: Stale Secret keys written through stringData are returned
For a Secret that is not immutable, the package SHALL return the data keys that a passed manager holds under `stringData`, that the render has neither under `data` nor under `stringData`, and that no other manager holds under `data` or `stringData`.

#### Scenario: A removed key is returned

- **WHEN** a key that a passed manager wrote through `stringData` is no longer rendered
- **THEN** the key is returned

#### Scenario: A key of another manager is left

- **WHEN** a manager that was not passed holds the key
- **THEN** the key is not returned

### Requirement: A Job that expired after it finished is judged complete
`opm/k8s/health` SHALL report whether a batch Job sets `spec.ttlSecondsAfterFinished`, and SHALL judge a missing object `Complete` when it does and the record of the frontend shows it as applied, and `Missing` in every other case.

#### Scenario: A finished task is gone

- **WHEN** a Job with a TTL is missing and the record shows it as applied
- **THEN** it is `Complete`

#### Scenario: A Job without a TTL is gone

- **WHEN** a Job without a TTL is missing
- **THEN** it is `Missing`

### Requirement: Whole numbers are read exactly or refused
`opm/k8s/object` SHALL read a whole number inside the range of int64, written without a fraction or an exponent, as int64, and SHALL fail on a number outside the range of float64, naming the field and not the number. `Decode`, which reads what a user writes, SHALL fail the same way on a whole number outside the range of int64. `Export` SHALL read such a number of a rendered object as float64, as the Kubernetes API machinery does, so that a render the API server takes is not refused.

#### Scenario: A long id stays exact

- **WHEN** a rendered object holds the number 1234567890123456789
- **THEN** the exported object holds that number

#### Scenario: A number that cannot be kept

- **WHEN** `Decode` reads 18446744073709551615 at `spec.id`
- **THEN** it fails and names `spec.id`

#### Scenario: A schema bound outside int64 is exported

- **WHEN** a rendered CustomResourceDefinition holds `maximum: 18446744073709551615`
- **THEN** the export succeeds, holds the number as float64 and leaves the JSON bytes as they were
