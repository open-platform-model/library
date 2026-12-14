## REMOVED Requirements

### Requirement: The glue emits no collision row when the platform carries no collision report
**Reason**: No release of core major 1 carries `#contracts` without the collision report, so no platform module reaches this path through a render build. The guard in the glue stays in the code, under the requirement "The glue emits collision rows only with a collision report", which already says that the glue emits none without the report. This requirement only repeated that rule for a render on an older core, and its scenario can no longer run. The rule for a value stays in `platform-artifact`: an absent collision report decodes as empty.
**Migration**: None.

## MODIFIED Requirements

### Requirement: A render checks the core floor of the platform before staging
`Kernel.Render` SHALL check, before staging, that the platform's core floor is met: that the platform's `#contracts` carries `providedBy`, as recorded when the platform was constructed and reported by `Platform.CoreFloor()` (`platform-artifact`, "CoreFloor returns nil when the recorded floor is met and otherwise the typed PlatformCoreTooOldError"). The check is sound because the render build evaluates the platform module's own core pin, the same one its `Package` was built from.

#### Scenario: A current-core platform is not affected

- **WHEN** a platform module pinning core `1.2.0` or later is rendered
- **THEN** the core floor raises no error and the render proceeds to staging

### Requirement: A platform that predates the provider count is refused with PlatformCoreTooOldError
When the platform's `#contracts` does not carry `providedBy` (the platform value was built against a schema that does not derive it, or carries no `#contracts` at all), `Render` SHALL return an error wrapping the typed `PlatformCoreTooOldError` that names the platform, the missing field and the first core release carrying it. On core major 1 that release is `1.2.0` (`schema.ProvidedBySince`).

#### Scenario: An older core raises the typed error

- **WHEN** the platform's `#contracts` carries no `providedBy`
- **THEN** `Render` SHALL return an error wrapping the typed `PlatformCoreTooOldError` that names the platform, the missing field and the first core release carrying it.

### Requirement: The refusal of a platform that predates the provider count stages nothing and does not fall back
The refusal with `PlatformCoreTooOldError` SHALL NOT be a `*RenderError`, SHALL stage no render module and SHALL NOT fall back to a count of the kernel's own: a render never runs on a platform whose inventory would disagree with it.

#### Scenario: An older-core platform is refused before staging

- **WHEN** a platform built with `platform.NewPlatformFromValue` from a value whose `#contracts` carries no `providedBy`, with the `Source` of a served fixture, is rendered
- **THEN** `Render` returns an error from which `errors.As` extracts a `PlatformCoreTooOldError` naming the platform, the field `providedBy` and the release `1.2.0`, the error is not a `*RenderError`, no result is returned, and no staging file is written
