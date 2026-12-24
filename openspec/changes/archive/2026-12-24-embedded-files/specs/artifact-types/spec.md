## MODIFIED Requirements

### Requirement: A layered instance's Source is in overlay mode
The values sources are those of requirement "Values sources are unified in order". With one or more values sources (the `Source` type `ValidateConfigDetailed` accepts), the returned instance's `Source` (Requirement: An acquired instance's Source describes the directory) SHALL then be overlay mode: same `Root` and `Pkg`, `Overlay` carrying every on-disk `.cue` file under the module root, the files they embed and the rendered values file, as bytes.

#### Scenario: A layered instance carries an overlay source

- **WHEN** `AcquireInstanceFromDir` is invoked with one or more values sources
- **THEN** the returned instance's `Source` is overlay mode: same `Root` and `Pkg`, `Overlay` carrying every on-disk `.cue` file under the module root and every file an embed attribute in those names, plus the rendered values file, as bytes

### Requirement: An acquired module's Source has a Root and a Pkg
The kernel SHALL expose `AcquireModuleFromDir(ctx, dir) (*module.Module, error)`, which stamps `Source` in overlay mode: `Root` = the absolute path of the enclosing module root (the nearest ancestor holding `cue.mod/module.cue`, the directory itself when it is the root, or the directory itself when no ancestor holds one), `Pkg` = the package directory relative to `Root` (empty for the root package).

#### Scenario: Acquired module carries an overlay source

- **WHEN** a caller invokes `AcquireModuleFromDir` on a module root directory holding a valid module package
- **THEN** the returned `*Module` has decoded `Metadata`, `Source.Root` equal to the directory's absolute path, an empty `Source.Pkg`, and `Source.Overlay` holding every `.cue` file under the directory, every file an embed attribute in those names, and nothing else
- **AND** `HasSource()` reports true

### Requirement: An acquired module's Source Overlay holds every cue file under Root
The kernel SHALL expose `AcquireModuleFromDir(ctx, dir) (*module.Module, error)`, which stamps `Source` in overlay mode: `Overlay` = every `.cue` file under `Root` keyed by its absolute path, the module's own `cue.mod/module.cue` included, and every file an embed attribute in those names (Requirement: A package that embeds a non-CUE file acquires from a directory).

#### Scenario: The overlay holds every cue file under Root

- **WHEN** `AcquireModuleFromDir` stamps `Source` in overlay mode
- **THEN** `Overlay` is every `.cue` file under `Root` keyed by its absolute path, the module's own `cue.mod/module.cue` included
- **AND** the only other entries are the files an embed attribute in those names

### Requirement: An overlay-mode verb reads the cue files once and builds from that overlay
A verb that stamps its `Source` in overlay mode (`AcquireModuleFromDir`, `AcquireCatalogFromDir`, and `AcquireInstanceFromDir` with values sources) SHALL read the `.cue` files under the module root, and the files their embed attributes name, once, before the build, and SHALL build the package from that overlay, so `Package` and `Source.Overlay` come from the same read.

#### Scenario: Module and catalog are built from the overlay they carry

- **WHEN** a caller acquires a module with `AcquireModuleFromDir` or a catalog with `AcquireCatalogFromDir`
- **THEN** the package is built from the `.cue` bytes held in the returned `Source.Overlay`, read once before the build

### Requirement: A package that embeds a non-CUE file acquires from a directory
A package that embeds a non-CUE file SHALL acquire from a directory as it does from disk, and a later build from the artifact's overlay SHALL find the file (Requirement: An overlay carries the files that embed attributes name).

#### Scenario: A module embedding a non-CUE file acquires from a directory

- **WHEN** a module package uses the embed attribute to embed a JSON file stored beside it, and a caller invokes `AcquireModuleFromDir` on its directory
- **THEN** acquisition succeeds and `Package` carries the embedded data
- **AND** `Source.Overlay` holds the `.cue` files under the module root and the embedded files, and no other file

#### Scenario: A module that embeds a file renders

- **WHEN** a module that embeds a file by `file` and a set of files by `glob` is acquired from a directory or from the registry, synthesized into an instance and rendered
- **THEN** the rendered objects carry the embedded data

#### Scenario: A missing embedded file is a build error

- **WHEN** a module package embeds a file that does not exist and is acquired from a directory
- **THEN** acquisition fails with CUE's build error, which names the file

## ADDED Requirements

### Requirement: An overlay carries the files that embed attributes name
Every overlay-mode `Source` SHALL carry, beside its `.cue` files, the regular files that an embed attribute of those files names by `file` or `glob`, under CUE's rules for the attribute. It SHALL NOT carry any other non-CUE file. A missing file or an empty glob SHALL be reported by the build, with CUE's error.

#### Scenario: Only the named files are carried

- **WHEN** a module tree holds a file that an embed attribute names and a file that none names
- **THEN** the overlay holds the first and not the second

#### Scenario: A package in a subdirectory embeds beside itself

- **WHEN** a `.cue` file in a subdirectory of the module root embeds a file relative to itself
- **THEN** the overlay holds that file under its path in the module
