## ADDED Requirements

### Requirement: Kernel.Render refuses a platform on another core major before staging
`Kernel.Render` SHALL run the core major check of `AcquirePlatformFromDir` on the platform it is given, before staging, also when the caller set its `Source` without `AcquirePlatformFromDir`. The check SHALL read the core imports that the platform recorded at construction (`Platform.CoreImports`), not `Package`. It SHALL return the same `*CoreMajorMismatchError`, with a nil `Cause`, and no result. A platform that recorded no load graph SHALL NOT be refused by this check.

#### Scenario: A platform with a hand-set source on another core major is refused by Render

- **WHEN** a caller builds a platform whose enabled catalog imports `opmodel.dev/core@v2`, sets its `Source` without `AcquirePlatformFromDir`, and passes it to `Render` with an instance
- **THEN** `Render` returns no result and an error from which `errors.As` extracts a `*CoreMajorMismatchError` that names the catalog module and `opmodel.dev/core@v2`, with a nil `Cause`

#### Scenario: Render reads the core imports recorded at construction

- **WHEN** a caller constructs a platform with `NewPlatformFromValue` from a loaded platform package whose enabled catalog imports `opmodel.dev/core@v2`, sets its `Source`, then replaces its `Package` with a value that carries no load graph, and passes it to `Render` with an instance
- **THEN** `Render` returns no result and an error from which `errors.As` extracts a `*CoreMajorMismatchError` that names the catalog module and `opmodel.dev/core@v2`

#### Scenario: A platform on the kernel's core major renders

- **WHEN** a platform acquired with `AcquirePlatformFromDir`, whose module and enabled catalog import `opmodel.dev/core@v1`, is passed to `Render` with an instance whose pairs all give a concrete output
- **THEN** `Render` returns the rendered objects and no error

### Requirement: Render refuses a platform when the kernel's core release is unknown
When the kernel cannot resolve its own core release, `Render` SHALL refuse the platform before staging with that error, so no platform passes the core major check unchecked.

#### Scenario: A kernel that cannot resolve its core release refuses the render

- **WHEN** a Kernel whose schema loader is not pinned cannot resolve its core release, and `Render` is given a platform with its `Source` set
- **THEN** `Render` returns no result and an error that holds the resolution error, before staging

### Requirement: A Kernel not built by New runs the core major check
A `Kernel` that `New` did not build (the zero value) SHALL run the core major check of `Render` with the core release of the default loader.

#### Scenario: A zero Kernel runs the check with the default core release

- **WHEN** a zero-value `Kernel` is given a platform with its `Source` set whose enabled catalog imports `opmodel.dev/core@v2`
- **THEN** `Render` refuses it with a `*CoreMajorMismatchError` whose `KernelCore` is the core module of the default loader's release

### Requirement: A failed pair keeps its transform error
A matched pair that fails the concreteness check SHALL give its `*TransformError`, and the error of the render SHALL hold no core major error.

#### Scenario: A missing value on the kernel's core major stays a transform error

- **WHEN** a platform and its one enabled catalog import `opmodel.dev/core@v1`, and a component is matched by a transformer whose output never becomes concrete
- **THEN** `Render` returns a `*RenderError` whose cause holds the `*TransformError` of the pair
- **AND** `errors.As` extracts no `*CoreMajorMismatchError` from it

## MODIFIED Requirements

### Requirement: One acquired platform stays shareable across concurrent renders
Apart from the facts the platform recorded at construction (the core floor and the core imports), `Render` SHALL read only the platform's `Metadata` and `Source`. One acquired platform therefore stays shareable, as data, across concurrent `Render` calls on one Kernel.

#### Scenario: A platform shared by concurrent renders stays race-free

- **WHEN** one acquired current-core platform is shared by several goroutines, each calling `Render` on one Kernel
- **THEN** every render passes the core floor and produces the same objects, with no data race reported under the race detector


### Requirement: The check reads the recorded floor and not the platform's Package
The check of the platform's core floor SHALL read the recorded floor through `CoreFloor()`, and on a platform the constructor built it SHALL NOT read the platform's `Package`; a platform the constructor did not build decodes `Package` once, on its first `CoreFloor()`, `Contracts()` or `CoreImports()` call (`platform-artifact`, "CoreFloor returns nil when the recorded floor is met and otherwise the typed PlatformCoreTooOldError").

#### Scenario: A render reads no platform Package

- **WHEN** a current-core platform is acquired, its `Package` is replaced with the zero `cue.Value`, and it is rendered with an acquired instance
- **THEN** the core floor raises no error and the render produces the same objects as a render of the unchanged platform

### Requirement: The check decodes Package once on a platform the constructor did not build
A platform the constructor did not build SHALL decode `Package` once, on its first `CoreFloor()`, `Contracts()` or `CoreImports()` call (`platform-artifact`, "A platform the constructor did not build decodes Package once, on its first CoreFloor or Contracts call").

#### Scenario: A platform the constructor did not build decodes Package on its first call
- **WHEN** the check of the core floor runs on a platform the constructor did not build
- **THEN** that platform SHALL decode `Package` once, on its first `CoreFloor()`, `Contracts()` or `CoreImports()` call

### Requirement: The kernel reads the core imports of a platform's modules from its load graph
The kernel SHALL read, from the load graph of a loaded platform package, the module path of the platform module and, for each module of that graph, the core modules that the imports of its packages resolved to, each as the module path with its major (for example `opmodel.dev/core@v1`). The read SHALL work on a package that built and on a package whose build failed. It SHALL evaluate nothing and SHALL make no registry call.

#### Scenario: A platform and a catalog on one core major

- **WHEN** the read runs on a platform package that imports `opmodel.dev/core@v1` and registers a catalog whose packages import `opmodel.dev/core@v1`, loaded through the kernel's loader
- **THEN** it names the module path of the platform module
- **AND** it gives exactly `opmodel.dev/core@v1` for the platform module and exactly `opmodel.dev/core@v1` for the catalog module, under the module path of the catalog with its major

#### Scenario: A catalog on another core major

- **WHEN** the read runs on a platform package that imports `opmodel.dev/core@v1` and registers a catalog whose packages import `opmodel.dev/core@v2`
- **THEN** it gives exactly `opmodel.dev/core@v1` for the platform module and exactly `opmodel.dev/core@v2` for the catalog module

#### Scenario: A platform package that does not build

- **WHEN** the read runs on the loaded instance of a platform package whose build failed, which imports `opmodel.dev/core@v1` and registers a catalog whose packages import `opmodel.dev/core@v2`
- **THEN** it gives exactly `opmodel.dev/core@v1` for the platform module and exactly `opmodel.dev/core@v2` for the catalog module

### Requirement: A test fails when a CUE release changes the load graph
A test of the read of the core imports SHALL fail when the `cuelang.org/go` release that the tests build against (the version that the `go.mod` of the repo requires) gives no load graph for a loaded package, or gives a module path or a resolved core module path in another form. Its message SHALL name that release and the core major refusal of `Kernel.AcquirePlatformFromDir`, which depends on the read.

#### Scenario: A CUE release that changes the load graph is noticed

- **WHEN** the test of the read runs under a `cuelang.org/go` release whose loaded platform package carries no load graph, or names a module or a resolved core module in another form
- **THEN** the test fails
- **AND** its message names the `cuelang.org/go` version that the `go.mod` of the repo requires and says that the core major refusal of `Kernel.AcquirePlatformFromDir` depends on this read

## REMOVED Requirements

### Requirement: A non-concrete output of a catalog on another core major is reported as a core major mismatch
**Reason**: `AcquirePlatformFromDir` refuses a platform with an enabled catalog on another core major, so no such platform reaches `Render`.
**Migration**: match `*CoreMajorMismatchError` on the error of `AcquirePlatformFromDir`.

### Requirement: The mismatch error holds the transform errors of the pairs of its catalog
**Reason**: the refusal comes before any pair runs, so no transform error exists to hold.
**Migration**: none; a failed pair on the kernel's core major keeps its `*TransformError`.

### Requirement: The mismatch is read as data and every other failed pair keeps its transform error
**Reason**: a platform on another core major is refused before any pair runs, at acquire and at the start of `Render`, so no failed pair is read as a core major mismatch.
**Migration**: none.

### Requirement: A render that works is never refused for its core majors
**Reason**: a core major is a breaking change, so a platform on another core major is refused at acquire, also when its render would work.
**Migration**: use a release of the catalog that is built on the kernel's core major.

### Requirement: CatalogCoreMismatchError carries the platform, the catalog and both core paths
**Reason**: `CoreMajorMismatchError` replaces it and also covers a platform module on another core major.
**Migration**: replace `CatalogCoreMismatchError` with `CoreMajorMismatchError`: `Modules` holds the catalog with its version and cores, and `KernelCore` holds the core it must match.

### Requirement: The message of CatalogCoreMismatchError names the facts and one action
**Reason**: the type is removed; the message of `CoreMajorMismatchError` names the facts and one action.
**Migration**: none.
