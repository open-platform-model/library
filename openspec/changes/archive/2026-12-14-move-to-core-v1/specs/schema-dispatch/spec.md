## ADDED Requirements

### Requirement: DefaultSchemaModule names an exact release of core major 1
`schema.DefaultSchemaModule` SHALL name an exact release of `opmodel.dev/core@v1`, not the floating major and not a release of another major. It is the release the kernel's render glue, fixtures and parity oracle were verified against. The constant is the only record of which release that is: this specification, the doc comments and the tests name no release as the current default. `OCILoader.Load` with an empty `Module` field SHALL resolve this identifier.

#### Scenario: Empty Module resolves the default

- **WHEN** `(schema.OCILoader{Registry: "opmodel.dev=ghcr.io/open-platform-model"}).Load(ctx)` is called with `Module` unset
- **THEN** the loader resolves `Module` to `schema.DefaultSchemaModule`, threads the env into `load.Config.Env`, and returns a non-zero `cue.Value` containing `#ModuleInstance`

#### Scenario: ResolvedVersion reports the resolution of the default

- **WHEN** `cache.Get()` succeeds against the default
- **THEN** `cache.ResolvedVersion()` returns `schema.DefaultSchemaVersion()`

#### Scenario: The default is on core major 1

- **WHEN** the schema tests read the constant
- **THEN** its module path is `opmodel.dev/core`, the major of its version is 1, and its version is a full release

### Requirement: The core path of the helpers is on the major of the default
The core path that the platform module helper and the provider set of a catalog build on (`platformmodule.CorePath`) SHALL be on the same major as the release that `schema.DefaultSchemaModule` names.

#### Scenario: The core path and the default are on one major

- **WHEN** the tests of the platform module helper compare `platformmodule.CorePath` with `schema.DefaultSchemaModule`
- **THEN** the major qualifier of the core path equals the major of the version that the constant names

### Requirement: Release 1.2.0 is the first release of core major 1 that the kernel accepts
On `opmodel.dev/core@v1`, release `1.2.0` is the first release that holds every field the kernel reads: the contract inventory with its reports, the registry shape, the context projection and the provider set of a catalog. `schema.ProvidedBySince` and `schema.ProvidesSince` SHALL both be `1.2.0`. The documentation of the default and each error of the kernel that names the first release of a field SHALL name `1.2.0`, and SHALL NOT name a prerelease of core major 2.

#### Scenario: The constants name release 1.2.0

- **WHEN** `schema.ProvidedBySince` and `schema.ProvidesSince` are read
- **THEN** both are `1.2.0`

#### Scenario: The floor error names release 1.2.0

- **WHEN** `Platform.Contracts()` refuses a value that carries no `#contracts`, or a value whose `#contracts` lacks a report field
- **THEN** the `PlatformCoreTooOldError` holds the release `1.2.0` as the first release of the field and as the release to pin, and its text says to pin `opmodel.dev/core` at `v1.2.0` or later

### Requirement: The default loader resolves the exact release and a bare major is opt-in
The default loader SHALL resolve the exact release `schema.DefaultSchemaModule` names; a bare major, such as `opmodel.dev/core@v1`, SHALL be opt-in, through `OCILoader.Module`.

#### Scenario: Default resolves the pinned release

- **WHEN** `(schema.OCILoader{}).Load(ctx)` runs with no `Module` override
- **THEN** the loader loads exactly the release `schema.DefaultSchemaModule` names, with no bare-major expansion

#### Scenario: A bare major resolves within its major (opt-in)

- **WHEN** `(schema.OCILoader{Module: "opmodel.dev/core@v1"}).Load(ctx)` is called
- **THEN** the bare major is expanded through the loader's bare-major mechanism and resolves to the highest published version within the v1 major
- **AND** SemVer prerelease ordering applies, so a `-0.dev.` snapshot tag of a version never outranks a release of that version

### Requirement: A module needs the core major of the kernel in its dependency list
The kernel SHALL make the instance of a module on the core major of its schema release (major 1 with the default loader) and SHALL resolve that import in the module's own dependency list. It SHALL NOT read the core major of the module's own imports. When the module's dependency list holds no `opmodel.dev/core` at that major, `Kernel.SynthesizeInstance` SHALL return an error that names the package `opmodel.dev/core@v<major>`.

#### Scenario: A module without the core major of the kernel is refused with the name of the package

- **WHEN** a kernel whose loader pins a release of a core major that the module's dependency list does not hold synthesizes an instance of that module
- **THEN** `SynthesizeInstance` returns no instance and an error whose text holds `cannot find module providing package opmodel.dev/core@v` followed by the major of the kernel

#### Scenario: The default kernel makes the instance on core major 1

- **WHEN** a kernel with the default loader synthesizes an instance of a module whose dependency list holds `opmodel.dev/core@v1`
- **THEN** the synthesized package imports `opmodel.dev/core@v1`

## REMOVED Requirements

### Requirement: DefaultSchemaModule names an exact core release
**Reason**: Two of its scenarios are named after core major 2. The requirement "DefaultSchemaModule names an exact release of core major 1" takes its place.
**Migration**: The constant names `opmodel.dev/core@v1.2.0`. A consumer follows the breaking note of this change.

### Requirement: 2.0.0-alpha.13 is the first release that reports contract collisions
**Reason**: The kernel builds on core major 1, where release 1.2.0 holds every report. The requirement "Release 1.2.0 is the first release of core major 1 that the kernel accepts" takes its place.
**Migration**: None.

### Requirement: 2.0.0-alpha.13 reports the provider count, the comparable report and the contract inventory
**Reason**: The kernel builds on core major 1, where release 1.2.0 holds every report. The requirement "Release 1.2.0 is the first release of core major 1 that the kernel accepts" takes its place.
**Migration**: None.

### Requirement: 2.0.0-alpha.13 reports the registry shape and the context projection
**Reason**: The kernel builds on core major 1, where release 1.2.0 holds the registry shape and the context projection. The requirement "Release 1.2.0 is the first release of core major 1 that the kernel accepts" takes its place.
**Migration**: None.

### Requirement: The default loader resolves the exact release and the bare major is opt-in
**Reason**: One of its scenarios is named after core major 2. The requirement "The default loader resolves the exact release and a bare major is opt-in" takes its place.
**Migration**: None. A bare major of any core major is still opt-in through `OCILoader.Module`.

## MODIFIED Requirements

### Requirement: The default is not the render floor
The default (Requirement: DefaultSchemaModule names an exact release of core major 1) is not the render floor: `Kernel.Render` and `Platform.Contracts()` SHALL accept every release of core major 1 from `schema.ProvidedBySince` (`1.2.0`) on, also when the default names a later release. The floor SHALL NOT be above the default.

#### Scenario: A platform between the floor and the default renders

- **WHEN** a platform pins the release that `schema.ProvidedBySince` names
- **THEN** the floor check raises no error, and `schema.ProvidedBySince` is not above the release that `schema.DefaultSchemaModule` names

### Requirement: The schema tests assert the shape of the constant
`schema.DefaultSchemaModule` SHALL name an exact core release, not the floating `opmodel.dev/core@v1` major. The schema tests SHALL assert the constant's shape: an exact release on the `v1` major whose version suffix is `DefaultSchemaVersion()`. They SHALL NOT repeat the release as a literal.

#### Scenario: The pin assertion checks shape, not the release

- **WHEN** the schema tests check the default
- **THEN** they assert that the constant names an exact release on the `v1` major and that `DefaultSchemaVersion()` is its version suffix, and no assertion spells that release as a literal

### Requirement: Every served test fixture declares the default core version
The core version every served test fixture declares SHALL be the same release (Requirement: DefaultSchemaModule names an exact release of core major 1), so a fixture never pins a core the default kernel does not render against. A test that needs the value of an older schema builds it by hand. No test commits a fixture pinning another release, and a test that copies a fixture reads the fixture's current pin from the fixture harness's declared core version rather than from a literal.

#### Scenario: Served fixtures pin the default release

- **WHEN** a test authors a module beside the served fixtures with the fixture harness's declared core version
- **THEN** that version equals the release `DefaultSchemaModule` pins, and the render fixtures under `testdata/render` declare the same release in every `cue.mod`

#### Scenario: An older-core test survives a default move

- **WHEN** the default core release advances and every served fixture is re-pinned with it
- **THEN** a test that copies a served fixture and changes the copy still finds the fixture's pin through the harness's declared core version and needs no edit of its own

### Requirement: A kernel derives the synthesis release from the loader's pin or from its schema cache
A kernel whose configured loader pins an exact release SHALL derive the core release its synthesized instances import from that pin and SHALL NOT load the schema to do so; a kernel whose loader pins no exact release (a bare-major `OCILoader`, or any `Loader` that is not an `OCILoader`) SHALL resolve the release through its schema cache.

#### Scenario: Synthesis on a pinned kernel loads no schema

- **WHEN** a kernel constructed with the default loader synthesizes an instance
- **THEN** the synthesized package imports core at the pinned release's major, and `k.SchemaCache().ResolvedVersion()` is still `""` afterwards because no load ran

#### Scenario: Synthesis on a bare-major kernel resolves through the cache

- **WHEN** a kernel constructed with `WithSchemaLoader(schema.OCILoader{Module: "opmodel.dev/core@v1"})` synthesizes an instance
- **THEN** the schema cache is loaded once and the synthesized package imports core at the resolved release's major

### Requirement: Front-door docs state an exact pin for the default core
Where `README.md` or `AGENTS.md` states which core the default schema loader uses, it SHALL state an exact pin (`schema.DefaultSchemaModule`) with the bare major (`opmodel.dev/core@v1`) as opt-in, or link to this spec. Neither SHALL present floating-major resolution as the mechanism that absorbs additive schema changes.

#### Scenario: The API stability section says pinned by default

- **WHEN** a developer reads `README.md` § API stability
- **THEN** where it says which core the default loader uses, it states an exact core release with a bare major opt-in, or links to this spec
- **AND** it does not say that additive shape changes are absorbed by floating-major resolution

#### Scenario: The schema versioning section says pinned by default

- **WHEN** a developer reads `AGENTS.md` § OPM schema versioning
- **THEN** where it says which core the default loader uses, it names `schema.DefaultSchemaModule` as an exact-release default and the bare major as opt-in, or links to this spec
- **AND** neither `README.md` nor `AGENTS.md` uses the word "floating"

### Requirement: The library consumes one OPM CUE schema resolved through CUE's module system
The library SHALL consume exactly one OPM CUE schema package: `opmodel.dev/core@v1` (or a caller-pinned exact version, in any major, via `OCILoader.Module`), resolved through CUE's module system against `CUE_REGISTRY`.

#### Scenario: Schema resolved via the default module identifier

- **WHEN** the kernel's `*schema.Cache` is populated for the first time
- **THEN** the underlying load goes through `cue/load.Instances` against the configured module identifier (default `schema.DefaultSchemaModule`, an exact release)
- **AND** the resolved value's `LookupPath(cue.ParsePath("#ModuleInstance"))` exists

#### Scenario: Caller-pinned earlier major still loads

- **WHEN** `(schema.OCILoader{Module: "opmodel.dev/core@v1.0.0-alpha.1"}).Load(ctx)` is called
- **THEN** the loader resolves exactly that version and returns its schema value
- **AND** no code path upgrades or rewrites the caller's pin
