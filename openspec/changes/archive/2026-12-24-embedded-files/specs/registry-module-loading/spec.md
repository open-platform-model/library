## MODIFIED Requirements

### Requirement: The loader injects the fetched module's CUE files under a deterministic synthetic root and leaves load.Config.FS nil
The registry module loader SHALL inject every `.cue` file under the module root (`cue.mod/module.cue` included) and the files their embed attributes name, and nothing else, via `load.Config.Overlay` under a deterministic synthetic root, leaving `load.Config.FS` nil so the transitive dependencies resolve through the registry and CUE module cache. The overlay the loader returns on the module's `Source` SHALL be that same set of files.

#### Scenario: Staged overlay carries the module's CUE files only

- **WHEN** a fetched module's archive contains `.cue` files, a `cue.mod/module.cue`, and non-CUE files such as a license or a readme
- **THEN** the staged overlay on `Module.Source` holds every `.cue` file and `cue.mod/module.cue`, each keyed under the synthetic root
- **AND** the non-CUE files that no embed attribute names are not present in the overlay
- **AND** a fetch that stages no `.cue` file fails the load with an error wrapping `ErrInvalidPackage` (a defensive branch: a module zip CUE's fetch accepts always carries `cue.mod/module.cue`, so the empty case is exercised at the walker, not through a registry)

#### Scenario: Staged overlay carries the files an embed names

- **WHEN** a `.cue` file of a fetched module embeds a data file of the module's archive
- **THEN** the staged overlay holds that file, keyed under the synthetic root
- **AND** the module builds with the embedded data

### Requirement: AcquireModuleFromRegistry returns the module with its staged source attached
For modules that entry point (Requirement: Each artifact kind has one registry acquisition entry point) SHALL be `Kernel.AcquireModuleFromRegistry(ctx, path, version string) (*module.Module, error)`, which returns a `*module.Module` whose staged source is attached: `Source.Root` the deterministic synthetic root, `Source.Overlay` the module's `.cue` files (its own `cue.mod/module.cue` included) and the files their embed attributes name as bytes, and nothing else.

#### Scenario: Acquired module carries reusable staged source

- **WHEN** `Kernel.AcquireModuleFromRegistry(ctx, "<path>@v2", "v2.1.0")` is called against a registry serving the module
- **THEN** it returns a `*module.Module` whose staged source (overlay of bytes plus synthetic root) is populated and `HasSource()` reports true
- **AND** the staged source is the one used to build the module value (no second fetch is performed to obtain it)
- **AND** the process environment is not mutated
