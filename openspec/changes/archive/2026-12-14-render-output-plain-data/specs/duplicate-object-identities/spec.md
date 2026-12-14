# Spec Delta

## MODIFIED Requirements

### Requirement: The kernel stays neutral

`opm/kernel` SHALL NOT import the check, `Render` SHALL NOT refuse a duplicate identity, and `Compiled` SHALL gain no identity fields; the check reads the identity off the JSON of each compiled object. A frontend that applies to something other than Kubernetes MAY skip the check entirely.

#### Scenario: A render with duplicates still succeeds in the kernel

- **WHEN** a render produces two objects with one identity
- **THEN** `Render` returns both in `Compiled` with no error, and only a caller of the check learns of the collision

### Requirement: Objects without an apply identity are skipped

A rendered value that carries no `kind` or no `metadata.name` SHALL NOT be treated as a Kubernetes object: it SHALL be skipped by the scan and SHALL NOT produce a row or an error. A compiled object whose JSON is not an object, or does not parse, is skipped in the same way. The check SHALL NOT validate the objects in any other way.

#### Scenario: A value without a name is ignored

- **WHEN** a transformer renders a value with a kind and no `metadata.name` beside two objects sharing an identity
- **THEN** the shared identity is returned and the nameless value contributes nothing

#### Scenario: JSON that is not an object is ignored

- **WHEN** one compiled object holds JSON that is a list, or bytes that do not parse, beside two objects sharing an identity
- **THEN** the shared identity is returned and that compiled object contributes nothing and no error
