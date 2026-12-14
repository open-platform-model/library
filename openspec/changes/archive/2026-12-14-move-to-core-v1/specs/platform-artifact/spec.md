## MODIFIED Requirements

### Requirement: A platform records its core floor and contract inventory at construction
`platform.NewPlatformFromValue`, and therefore `Kernel.AcquirePlatformFromDir`, SHALL read the platform value's core floor (whether `#contracts.providedBy` exists) and its contract inventory once, and record them in the returned `*Platform`.
Where the inventory is refused, it SHALL record the refusal (a missing `#contracts` or report field, or a `#contracts` that does not evaluate or decode) in place of the inventory.

#### Scenario: An older-core platform constructs and is refused later

- **WHEN** a platform is built with `NewPlatformFromValue` from a value whose `#contracts` carries no `providedBy`
- **THEN** construction returns the platform and no error, `Contracts()` returns a nil inventory and the typed `PlatformCoreTooOldError` it returned before this change, and `CoreFloor()` returns the typed `PlatformCoreTooOldError` with field `providedBy`

#### Scenario: Contracts and the floor no longer read Package

- **WHEN** a current-core platform is acquired, and its `Package` is then replaced with the zero `cue.Value`
- **THEN** `Contracts()` returns an inventory equal to the one it returned before the replacement, and `CoreFloor()` returns nil

#### Scenario: Each call returns its own inventory

- **WHEN** a caller changes a map entry and truncates a slice in the inventory `Contracts()` returned, then calls `Contracts()` again
- **THEN** the second inventory equals the first one as it was returned, before the changes

#### Scenario: Concurrent reads of one platform are race-free

- **WHEN** several goroutines call `Contracts()` and `CoreFloor()` on one acquired platform, and on one struct-literal platform built over the same `Package`, at the same time
- **THEN** every call returns an equal inventory and a nil floor error, with no data race reported under the race detector

#### Scenario: A hand-built platform keeps its results

- **WHEN** a caller builds `&platform.Platform{Metadata: md, Package: v, Source: s}` over the value of an older-core platform, with `md` nil or carrying an empty name
- **THEN** `Contracts()` and `CoreFloor()` return the refusals they returned before this change, and `Kernel.Render` refuses the platform before staging with the same error as `CoreFloor()`

#### Scenario: A contracts value that does not evaluate still constructs

- **WHEN** a platform value whose `#contracts` fails to evaluate (conflicting values) but carries `providedBy` is passed to `NewPlatformFromValue`
- **THEN** construction returns the platform and no error, `Contracts()` returns a nil inventory and the error saying `#contracts` did not evaluate, and `CoreFloor()` returns nil

#### Scenario: The zero platform reports no contracts

- **WHEN** a caller calls `Contracts()` on `&platform.Platform{}`
- **THEN** it returns a nil inventory and a `PlatformCoreTooOldError` with field `#contracts`, as before this change

### Requirement: The accessor does not default a report the value does not carry
The `Contracts()` accessor SHALL NOT default a report the value does not carry: a platform whose `#contracts` predates a report field is refused with an error naming the missing field and the first core release carrying it, never returned as a partial inventory whose missing verdict reads as pass or fail.

#### Scenario: An inventory that predates the comparable-predicate report is refused

- **WHEN** a platform value carries `#contracts` with the six inventory fields and no `comparable` or `discriminated` (a value of an older schema, built by hand)
- **THEN** `Contracts()` returns a nil inventory and an error naming the missing field and the first release carrying it (`1.2.0` on core major 1), and no six-field inventory is returned in its place

### Requirement: A missing providedBy is refused with PlatformCoreTooOldError
(Requirement: The accessor does not default a report the value does not carry) A missing `providedBy` SHALL be refused with the typed `PlatformCoreTooOldError` (field `providedBy`, release `1.2.0`), the error `Kernel.Render` returns for the same platform.

#### Scenario: An inventory that predates the provider count is refused

- **WHEN** a platform value carries `#contracts` with every other report field and no `providedBy` (a value of an older schema, built by hand)
- **THEN** `Contracts()` returns a nil inventory and an error from which `errors.As` extracts a `PlatformCoreTooOldError` naming the field `providedBy` and the release `1.2.0`, and no inventory lacking `ProvidedBy` is returned in its place

### Requirement: An absent collision report decodes as empty and a present one that fails to decode is refused
(Requirement: The accessor does not default a report the value does not carry) The one exception is the collision report: an absent `collisions` or `collidingEntries` SHALL decode as empty, because a schema that carries `#contracts` without them fails to evaluate a platform whose enabled entries share a contract key (the `definedBy` conflict), so a value that evaluated without the report provably has no collision. A present collision field that fails to decode SHALL still be refused.

#### Scenario: An inventory that predates the collision report reads no collision

- **WHEN** a platform is built with `NewPlatformFromValue` from a value whose `#contracts` carries every other report field and no `collisions` or `collidingEntries`
- **THEN** `Contracts()` returns a nil error, empty `Collisions` and `CollidingEntries`, and every other field as the value holds it
