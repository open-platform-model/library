# Spec Delta

## MODIFIED Requirements

### Requirement: A module needs the core major of the kernel in its dependency list
The kernel SHALL make the instance of a module on the core major of its schema release (major 1 with the default loader) and SHALL resolve that import in the module's own dependency list. It SHALL NOT read the core major of the module's own imports. When the module's dependency list holds no `opmodel.dev/core` at that major, `Kernel.SynthesizeInstance` SHALL return an error that names the package `opmodel.dev/core@v<major>` and from which `errors.As` extracts a `*ModuleCoreMissingError`.

#### Scenario: A module without the core major of the kernel is refused with the name of the package

- **WHEN** a kernel whose loader pins a release of a core major that the module's dependency list does not hold synthesizes an instance of that module
- **THEN** `SynthesizeInstance` returns no instance and an error whose text holds `cannot find module providing package opmodel.dev/core@v` followed by the major of the kernel
- **AND** `errors.As` extracts a `*ModuleCoreMissingError` from that error, whose `Module` is the path of the module and whose `Core` is `opmodel.dev/core@v` followed by the major of the kernel

#### Scenario: The default kernel makes the instance on core major 1

- **WHEN** a kernel with the default loader synthesizes an instance of a module whose dependency list holds `opmodel.dev/core@v1`
- **THEN** the synthesized package imports `opmodel.dev/core@v1`

## ADDED Requirements

### Requirement: ModuleCoreMissingError carries the module, the missing core package and the cause
`opm/errors` SHALL export the type `ModuleCoreMissingError` with the fields `Module` (the module path with its major), `Core` (the package `opmodel.dev/core@v<major>` that the kernel makes the instance on), `Listed` (the sorted `opmodel.dev/core` paths that the dependency list of the module holds, empty when it holds none) and `Err` (the load failure, unchanged). `Unwrap` SHALL return `Err`.

#### Scenario: The missing-core error names the core paths that the module lists

- **WHEN** a kernel whose loader pins a release of core major 2 synthesizes an instance of a module whose dependency list holds `opmodel.dev/core@v1` and no other core
- **THEN** the `Listed` field of the `*ModuleCoreMissingError` holds exactly `opmodel.dev/core@v1`
- **AND** its `Core` field holds `opmodel.dev/core@v2`

#### Scenario: The missing-core error keeps the cause and its class

- **WHEN** `SynthesizeInstance` returns a `*ModuleCoreMissingError`
- **THEN** `errors.As` on the same error extracts a `*ResolutionError` of the kind `ResolutionImportUnprovided`
- **AND** the error is not a `*FetchError`, and `errors.Is` with `ErrTransient` is false

### Requirement: The message of ModuleCoreMissingError names the facts and one action
The message SHALL name the module, the package `opmodel.dev/core@v<major>` that its dependency list does not hold, and each core path that the list holds. It SHALL name one action: to pin a release of a catalog that is built on that package, or to add that package to the dependencies of the module. It SHALL end with the message of the load failure.

#### Scenario: The missing-core message names both core packages and ends with the cause

- **WHEN** a `ModuleCoreMissingError` for the module `example.com/modules/app@v1`, the core `opmodel.dev/core@v2`, the listed core `opmodel.dev/core@v1` and a cause with the text `load failed` is printed
- **THEN** the message holds `example.com/modules/app@v1`, `opmodel.dev/core@v2` and `opmodel.dev/core@v1`
- **AND** it says to pin a release of a catalog that is built on `opmodel.dev/core@v2`, or to add `opmodel.dev/core@v2` to the dependencies of the module
- **AND** it ends with `load failed`

### Requirement: The missing-core error is given only after a failed build with an unprovided import
The kernel SHALL give a `*ModuleCoreMissingError` only when the load of the synthesized package failed with a `*ResolutionError` of the kind `ResolutionImportUnprovided` and the dependency list of the module holds no `opmodel.dev/core` at the major of the kernel. It SHALL NOT check the dependency list before the build, and every other failure of the synthesis SHALL keep its error.

#### Scenario: Another failure of the synthesis keeps its error

- **WHEN** a kernel with the default loader synthesizes an instance of a module whose dependency list holds `opmodel.dev/core@v1`, with values that leave a required field of its `#config` unset
- **THEN** `SynthesizeInstance` returns an error from which `errors.As` extracts no `*ModuleCoreMissingError`
