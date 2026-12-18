## MODIFIED Requirements

### Requirement: Every path other than the exported three lives in opm/internal/corepath
Every path other than `Metadata`, `Module` and `CatalogProvides` SHALL live in the internal package `opm/internal/corepath`, where no consumer can import or reassign it. A frontend reaches those fields through the artifact accessors, except the `#registry` paths, which have no accessor and which only the platform reads, when it records its core imports. The paths and their readers are listed in scenario "The internal paths and their readers".

#### Scenario: The internal paths and their readers

- **WHEN** a developer reads the documentation of `opm/internal/corepath`
- **THEN** `Components`: `Instance.Components`.
- **AND** `Values`: `Instance.Values`, the values check and conflict attribution of an instance build, and the top-level `values:` unwrap of a file-backed values source.
- **AND** `Config`: `Module.ConfigSchema`, `Instance.ConfigSchema`, and values checking against `#config` at acquire and synthesis.
- **AND** `DebugValues`: `Module.DebugValues`, the documented frontend read of a module's debug overlay.
- **AND** `Contracts`: the contract-inventory decode `NewPlatformFromValue` records at construction, which `Platform.Contracts()` returns (on a `Platform` the constructor did not build, the first `Contracts()`, `CoreFloor()` or `CoreImports()` call runs the same decode).
- **AND** `ContractsProvidedBy`: the core-floor presence test `NewPlatformFromValue` records at construction, which `Platform.CoreFloor()` reports and `Kernel.Render` checks before staging. The inventory decode reads the same field relative to `Contracts`, and the render glue reads it in CUE.
- **AND** `ContractsCollisions` and `ContractsCollidingEntries`: they name fields that the inventory decode reads relative to `Contracts` and the render glue reads in CUE. In Go only tests read the variables, which document the collision report.
- **AND** `Registry` and `RegistryEnable`: the core imports that `NewPlatformFromValue` records at construction (or the first decode of a `Platform` the constructor did not build), which `Platform.CoreImports()` returns and the core major check of `Kernel.AcquirePlatformFromDir` and of `Kernel.Render` runs on; it reads the entries that are not disabled, and `RegistryEnable` reads relative to one entry of `Registry`.
- **AND** `Transformers`: `Catalog.Provides()` reads it on both of its paths, to refuse an unevaluated `#transformers`, and the deprecated provider-set fold, for a catalog built against a core older than `schema.ProvidesSince`, reads every transformer through it.
- **AND** `RequiredResources`, `RequiredTraits` and `Fulfilment`: the deprecated fold reads them relative to a transformer and to its demand entries, not from an artifact root.

### Requirement: The paths of the retired matcher, executor and context builder stay removed
The paths the retired Go matcher, executor and context builder read (listed in scenario "Matcher and transformer paths are gone") and `ModuleMetadataPath` SHALL stay removed from `opm/schema`: the render glue reads the components, `#composedTransformers` and `#contracts` in CUE. Only `#registry` is read from Go again, by the internal `corepath.Registry`, when a platform records its core imports at construction. A path that no kernel code reads is removed, not retained for a possible consumer.

#### Scenario: A path no kernel code reads is removed

- **WHEN** no kernel code reads a path, by variable or relative to an inventory path
- **THEN** A path that no kernel code reads, by variable or relative to an inventory path, is removed, not retained for a possible consumer.

### Requirement: The message of ModuleCoreMissingError names the facts and one action
The message SHALL name the module, the package `opmodel.dev/core@v<major>` that its dependency list does not hold, and each core path that the list holds. It SHALL name one action that both the instance owner and the module author can follow: to use a release of the module that lists that package, which its author makes by adding that package, directly or through a catalog that is built on that major. It SHALL end with the message of the load failure.

#### Scenario: The missing-core message names both core packages and ends with the cause

- **WHEN** a `ModuleCoreMissingError` for the module `example.com/modules/app@v1`, the core `opmodel.dev/core@v2`, the listed core `opmodel.dev/core@v1` and a cause with the text `load failed` is printed
- **THEN** the message holds `example.com/modules/app@v1`, `opmodel.dev/core@v2` and `opmodel.dev/core@v1`
- **AND** it says to use a release of the module that lists `opmodel.dev/core@v2`, and that its author adds `opmodel.dev/core@v2` directly or through a catalog that is built on it
- **AND** it ends with `load failed`
