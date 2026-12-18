## ADDED Requirements

### Requirement: AcquirePlatformFromDir refuses a platform on another core major than the kernel
A core major is a breaking change, so `AcquirePlatformFromDir` SHALL return a `*CoreMajorMismatchError` of `opm/errors` and no platform when the platform module, or the catalog module of an enabled `#registry` entry, imports a core module of another major than the kernel's, lower or higher. The kernel's major is the major of its schema release (`opmodel.dev/core@v1` with the default loader). A disabled entry SHALL NOT count.

#### Scenario: An enabled catalog on a higher core major is refused

- **WHEN** `AcquirePlatformFromDir` loads a platform that imports `opmodel.dev/core@v1` and registers one enabled catalog whose packages import `opmodel.dev/core@v2`, and the package builds
- **THEN** it returns no platform and an error from which `errors.As` extracts a `*CoreMajorMismatchError`
- **AND** that error names the catalog module with its major, its version, `opmodel.dev/core@v2` as its core, and `opmodel.dev/core@v1` as the core of the kernel

#### Scenario: An enabled catalog on a lower core major is refused

- **WHEN** `AcquirePlatformFromDir` loads a platform that imports `opmodel.dev/core@v1` and registers one enabled catalog whose packages import `opmodel.dev/core@v0`, and the package builds
- **THEN** it returns no platform and a `*CoreMajorMismatchError` that names `opmodel.dev/core@v0` as the core of the catalog

#### Scenario: A platform module on another core major is refused

- **WHEN** `AcquirePlatformFromDir` loads a platform whose own module imports `opmodel.dev/core@v2`, and the package builds
- **THEN** it returns no platform and a `*CoreMajorMismatchError` that names the platform module with `opmodel.dev/core@v2` as its core

#### Scenario: A disabled catalog on another core major is not refused

- **WHEN** `AcquirePlatformFromDir` loads a platform that imports `opmodel.dev/core@v1` and registers one enabled catalog on `opmodel.dev/core@v1` and one disabled catalog on `opmodel.dev/core@v2`, and the package builds
- **THEN** it returns the platform and no error

#### Scenario: The published catalog on core 2 is refused on a core 1 platform

- **WHEN** the flow test acquires a platform on the core major of the kernel that pins the published catalog `opmodel.dev/catalogs/opm@v4` at 4.8.0, with the public registry
- **THEN** `AcquirePlatformFromDir` returns a `*CoreMajorMismatchError` that names `opmodel.dev/catalogs/opm@v4`, the version `4.8.0` and `opmodel.dev/core@v2`, and no platform

### Requirement: A registry entry whose enable field is unclear counts in the recorded core imports
A `#registry` entry whose `enable` field cannot be read as `true` or `false` SHALL count in `CoreImports`, so an unclear entry is still checked by the core major check of `Render`. `AcquirePlatformFromDir` refuses such an entry earlier, in its shape gate, so only a platform that the caller built without acquire can carry one.

#### Scenario: An entry whose enable field is unclear is recorded

- **WHEN** `NewPlatformFromValue` builds a platform from a loaded package, built without the shape gate of acquire, whose one `#registry` entry names a catalog on `opmodel.dev/core@v2` and has an `enable` field that is not concrete
- **THEN** `CoreImports` gives exactly `opmodel.dev/core@v2` for that catalog module

### Requirement: A registry that cannot be walked counts every module of the load graph
When the `#registry` value of the platform cannot be walked as fields, `CoreImports` SHALL give every module of the load graph of `Package`, each with its core modules, as the failed-build check counts them, so that no catalog passes the core major check unchecked.

#### Scenario: A registry that cannot be walked records every module

- **WHEN** `NewPlatformFromValue` builds a platform from a loaded package, built without the shape gate of acquire, whose `#registry` value cannot be walked as fields and whose load graph holds a catalog module on `opmodel.dev/core@v2`
- **THEN** `CoreImports` gives `ok` true and exactly `opmodel.dev/core@v2` for that catalog module

### Requirement: AcquirePlatformFromDir refuses a platform when the kernel's core release is unknown
When the kernel cannot resolve its own core release, `AcquirePlatformFromDir` SHALL refuse a platform that builds with that error and return no platform.

#### Scenario: A kernel that cannot resolve its core release refuses the platform

- **WHEN** a Kernel whose schema loader is not pinned cannot resolve its core release, and `AcquirePlatformFromDir` loads a platform that builds
- **THEN** it returns no platform and an error that holds the resolution error

### Requirement: A platform records the core imports of its modules at construction
`platform.Platform` SHALL expose `CoreImports() (module string, byModule map[string][]string, ok bool)`. It SHALL give the module path of the platform module and, for the platform module and the catalog module of each `#registry` entry that is not disabled, the sorted core modules that its packages import, from the load graph of `Package`. `ok` SHALL be false when `Package` carries no load graph.

#### Scenario: A constructed platform names its module and its enabled catalog

- **WHEN** `NewPlatformFromValue` builds a platform from a loaded package that imports `opmodel.dev/core@v1` and registers one enabled catalog whose packages import `opmodel.dev/core@v2` and one disabled catalog
- **THEN** `CoreImports` gives the module path of the platform module, `ok` true, exactly `opmodel.dev/core@v1` for the platform module and exactly `opmodel.dev/core@v2` for the enabled catalog, and no entry for the disabled catalog

#### Scenario: A value with no load graph records none

- **WHEN** `NewPlatformFromValue` builds a platform from a value compiled from a string
- **THEN** `CoreImports` gives `ok` false

### Requirement: The core imports are recorded once and do not follow a later change to Package
`NewPlatformFromValue` SHALL record the core imports once, with the core floor and the contract inventory; a platform the constructor did not build SHALL record them on its first `CoreImports`, `CoreFloor` or `Contracts` call, once. Each call SHALL return a map that the caller may change without changing the record.

#### Scenario: The record does not follow a later change to Package

- **WHEN** a platform built by `NewPlatformFromValue` from a loaded package has its `Package` replaced by a value with no load graph
- **THEN** `CoreImports` still gives the imports recorded at construction

### Requirement: A platform that does not build is refused for a module on another core major
When the platform package does not build, `AcquirePlatformFromDir` SHALL read the load graph of the loaded package. When a module of that graph imports a core module other than the kernel's, it SHALL return a `*CoreMajorMismatchError` that lists each such module and holds the build error as its cause. The enable field of an entry is not known before the build, so every module of the graph SHALL count. When no module imports another core major, the build error SHALL be returned as it is today.

#### Scenario: A failed build on a catalog of another core major names both majors

- **WHEN** `AcquirePlatformFromDir` loads a platform that imports `opmodel.dev/core@v1` and registers a catalog whose packages import `opmodel.dev/core@v2`, and the build fails because the catalog does not fit the platform's `#Catalog`
- **THEN** it returns no platform and an error from which `errors.As` extracts a `*CoreMajorMismatchError` that names the catalog module, `opmodel.dev/core@v2` and `opmodel.dev/core@v1`
- **AND** `errors.Unwrap` on that error gives the build error, whose text holds the CUE error

#### Scenario: A failed build on one core major keeps its error

- **WHEN** `AcquirePlatformFromDir` loads a platform whose modules all import `opmodel.dev/core@v1`, and the build fails
- **THEN** the error names the platform package that failed to build and holds the CUE error
- **AND** `errors.As` extracts no `*CoreMajorMismatchError` from it

### Requirement: A failed build keeps its error when the core major cannot be read
When the platform package does not build and the kernel cannot resolve its own core release, or the load graph of the loaded package cannot be read, `AcquirePlatformFromDir` SHALL return the build error as it is, with no platform. The platform is refused either way, because it did not build.

#### Scenario: A failed build on a kernel with an unknown core release keeps its build error

- **WHEN** a Kernel whose schema loader is not pinned cannot resolve its core release, and `AcquirePlatformFromDir` loads a platform that registers a catalog on `opmodel.dev/core@v2` and does not build
- **THEN** it returns no platform and an error that names the platform package that failed to build and holds the CUE error
- **AND** `errors.As` extracts no `*CoreMajorMismatchError` from it

### Requirement: CoreMajorMismatchError carries the platform, the kernel core and each module on another core major
`opm/errors` SHALL export the type `CoreMajorMismatchError` with the fields `Platform` (the module path of the platform module), `KernelCore` (the core module of the kernel, for example `opmodel.dev/core@v1`), `Modules` (each module on another core major, sorted by module path) and `Cause` (the build error when the platform did not build, else nil). `Unwrap` SHALL return `Cause`.

#### Scenario: The cause is reachable through the error

- **WHEN** a `CoreMajorMismatchError` holds a cause
- **THEN** `errors.Unwrap` returns that cause, and `errors.Is` with the cause is true

#### Scenario: A refusal of a platform that builds holds no cause

- **WHEN** `AcquirePlatformFromDir` refuses a platform that builds
- **THEN** the `Cause` field of the `*CoreMajorMismatchError` is nil

### Requirement: Each module of CoreMajorMismatchError names its version and its cores
Each entry of `Modules` SHALL be a `CoreMajorModule` of `opm/errors` with the fields `Module` (the module path with its major), `Version` (the version that the platform module pins in its `cue.mod/module.cue`, or empty when it pins none) and `Cores` (the sorted core modules that the module imports).

#### Scenario: A module entry names the pin of the platform

- **WHEN** `AcquirePlatformFromDir` refuses a platform whose `cue.mod/module.cue` pins a catalog on `opmodel.dev/core@v2` at `0.3.0`
- **THEN** the entry of that catalog in `Modules` holds the module path with its major, the version `0.3.0` and exactly `opmodel.dev/core@v2` in `Cores`

### Requirement: CoreMajorMismatchError is never returned with no module and still prints without one
The kernel SHALL NOT return a `*CoreMajorMismatchError` whose `Modules` is empty: it returns the error only when at least one module is on another core major. A `CoreMajorMismatchError` that a caller builds with no module SHALL still print a message, which names the platform and the core module of the kernel and says that the platform is refused, and printing it SHALL NOT panic.

#### Scenario: An error with no module names the platform and the kernel core

- **WHEN** a `CoreMajorMismatchError` for the platform module `opmodel.dev/platforms/p@v0` and the kernel core `opmodel.dev/core@v1`, with no module in `Modules`, is printed
- **THEN** printing it does not panic, and the message holds `opmodel.dev/platforms/p@v0` and `opmodel.dev/core@v1` and says that the platform is refused

### Requirement: The message of CoreMajorMismatchError names the facts and one action
The first sentence of the message SHALL name the first module of `Modules` with its version and each of its core modules, and the core module of the kernel. It SHALL name one action: to use a release of that module that is built on the core module of the kernel. Each further module SHALL be named with its version and its core modules. When the error holds a cause, the message SHALL end with the message of the cause.

#### Scenario: The message names the facts and the action

- **WHEN** a `CoreMajorMismatchError` for the platform module `opmodel.dev/platforms/p@v0`, the kernel core `opmodel.dev/core@v1` and the module `opmodel.dev/catalogs/opm@v4` at `4.8.0` on `opmodel.dev/core@v2` is printed
- **THEN** its first sentence holds `opmodel.dev/catalogs/opm@v4`, `4.8.0`, `opmodel.dev/core@v2` and `opmodel.dev/core@v1`
- **AND** it says to use a release of `opmodel.dev/catalogs/opm@v4` that is built on `opmodel.dev/core@v1`

#### Scenario: Two modules on another core major are both named

- **WHEN** a `CoreMajorMismatchError` whose `Modules` holds two modules is printed
- **THEN** the message names both modules with their versions and core modules

#### Scenario: The message ends with the cause

- **WHEN** a `CoreMajorMismatchError` with a cause whose text is `field not allowed` is printed
- **THEN** the message ends with `field not allowed`

## MODIFIED Requirements

### Requirement: A platform the constructor did not build decodes Package once, on its first CoreFloor or Contracts call
A platform the constructor did not build SHALL decode `Package` once, on its first `CoreFloor()`, `Contracts()` or `CoreImports()` call ("A platform records its core floor and contract inventory at construction") (Requirement: A Platform the constructor did not build decodes the same facts from its Package once).

#### Scenario: A platform the constructor did not build decodes Package on its first call

- **WHEN** a platform the constructor did not build receives its first `CoreFloor()`, `Contracts()` or `CoreImports()` call
- **THEN** it decodes `Package` once

### Requirement: A Platform the constructor did not build decodes the same facts from its Package once
A `Platform` that the constructor did not build (a struct literal or the zero value) SHALL decode the recorded facts, the core imports included, from its `Package` on the first `Contracts()`, `CoreFloor()` or `CoreImports()` call, at most once, and every later call SHALL read that result. The zero `Platform` returns the `PlatformCoreTooOldError` with field `#contracts`.

#### Scenario: A struct-literal platform decodes its facts once

- **WHEN** a `Platform` that the constructor did not build receives its first `Contracts()`, `CoreFloor()` or `CoreImports()` call
- **THEN** it decodes the same facts from its `Package` at most once, and every later call reads that result
