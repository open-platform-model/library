## ADDED Requirements

### Requirement: A failed pair keeps its transform error and Render names no core major
`Kernel.Render` SHALL take no part in the core major rule: a platform on another core major than the kernel cannot reach it, because `AcquirePlatformFromDir` refuses that platform and is the only way to obtain a platform with a source. A matched pair that fails the concreteness check SHALL give its `*TransformError`, and the error of the render SHALL hold no core major error.

#### Scenario: A missing value on the kernel's core major stays a transform error

- **WHEN** a platform and its one enabled catalog import `opmodel.dev/core@v1`, and a component is matched by a transformer whose output never becomes concrete
- **THEN** `Render` returns a `*RenderError` whose cause holds the `*TransformError` of the pair
- **AND** `errors.As` extracts no `*CoreMajorMismatchError` from it

## MODIFIED Requirements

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
**Reason**: `Render` no longer reads core majors; the core major facts are read as data at acquire.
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
