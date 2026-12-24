# error-findings Specification

## Purpose

The findings that `errors.Explain` reads off an error of the kernel, so that every frontend tells a user the same thing about the same failure.

## Requirements

### Requirement: Explain reads an error of the kernel as findings

`opm/errors` SHALL export `Explain(err error) Explanation`, which gives at least one finding for every non-nil error and does not change the error. A finding SHALL hold its kind, the path in the user's terms, a message without the path and positions, and its positions, those inside published modules apart from those in the caller's files. No finding SHALL name a Go function, a staging directory or a cache path of the library.

#### Scenario: A field the module does not have

- **WHEN** values set a field that `#config` does not have and that differs from a known field by one letter
- **THEN** the finding's path is `values.<field>` and its message names the known field

#### Scenario: Common refusals are simple sentences

- **WHEN** a value has another type, lies outside a bound, fails a pattern, differs from another source or is missing
- **THEN** the finding says so with the value and what is wanted

#### Scenario: A disjunction is one finding

- **WHEN** a value fails every branch of a disjunction
- **THEN** one finding reports the field

#### Scenario: Positions inside a module

- **WHEN** a finding has a position in a published module
- **THEN** it is among the module positions with the module path and version

#### Scenario: A render refusal

- **WHEN** a render is refused for unresolved demands, unmatched components, version skew or a failed transformer
- **THEN** there is one finding for each row, under `components.<name>` where a component is concerned

#### Scenario: A failed registry request

- **WHEN** a fetch fails
- **THEN** one finding says that the module is not there, that access is refused or that the registry did not answer

### Requirement: Findings are bounded and hide secrets

An `Explanation` SHALL list at most `MaxFindings` findings, no two with the same path and message, and SHALL count the rest. A quoted value SHALL be shortened. For an error of `ValidateConfigDetailed`, `SynthesizeInstance` or `AcquireInstanceFromDir`, no finding SHALL quote a value at or under a field that the module's `#config` marks as secret.

#### Scenario: More findings than the limit

- **WHEN** values hold more unknown fields than `MaxFindings`
- **THEN** the explanation lists `MaxFindings` of them and counts the others

#### Scenario: A wrong value for a secret

- **WHEN** a value of the wrong type is given for a secret field
- **THEN** the finding names the field and does not hold the value
