## ADDED Requirements

### Requirement: The catalog modules pin a released catalog on the core major of the kernel default
Every tracked `cue.mod/module.cue` that pins `opmodel.dev/catalogs/opm@v4` SHALL pin a released version (no `-0.dev.` build) whose own core pin is on the major of `schema.DefaultSchemaModule`. The repository SHALL hold no `.cascade-hold` entry for the catalog once that release is pinned.

#### Scenario: The release-pin check passes and the pin report names the release

- **WHEN** `task deps:release-check` and `.tasks/cascade/pins.sh WORKTREE` run on the tree
- **THEN** the check exits 0, the report names `opmodel.dev/catalogs/opm@v4` at a release with no prerelease part, and `.cascade-hold` holds no entry for that key

## MODIFIED Requirements

### Requirement: The update task requests core at the release the kernel default names and core moves only together with the default
The update task SHALL request `opmodel.dev/core@v1` at the release `schema.DefaultSchemaModule` names, read from the Go source unless an explicit override names another release, never at the newest published core. Core in the test modules SHALL move only together with the default, never on its own.

#### Scenario: Default advanced first

- **WHEN** `DefaultSchemaModule` has been advanced to a newer core and the task runs
- **THEN** the core pin of every module in the task's discovered set (`CUE_MODULE_GLOBS`) moves to that release and the task exits zero; the text-pinned trees outside that set are not the task's to move

### Requirement: A held resolution that fails because a dependency requires a newer core exits non-zero and names the dependency
When the held resolution (Requirement: The update task requests core at the release the kernel default names and core moves only together with the default) fails because a dependency requires a newer core, the update task SHALL exit non-zero. The failure SHALL print the module directory and CUE's own error, and SHALL name each dependency whose own `opmodel.dev/core@v1` requirement is newer than the default, with that requirement and the default.

#### Scenario: A catalog built on a newer core

- **WHEN** the newest catalog build requires a core newer than the kernel default
- **THEN** the task exits non-zero, printing the module directory and CUE's error, and names the catalog build, the core it requires, and the default

### Requirement: The repository root carries a .cascade-frozen file listing every test file that keeps a version literal on purpose
The repository root SHALL carry a `.cascade-frozen` file listing every test file that keeps a version literal of an OPM-owned module path (`opmodel.dev/core`, `opmodel.dev/catalogs/opm`) on purpose. Each entry SHALL name a repo-relative `path`, the `pins` (module paths) frozen at that location, and a one-sentence `reason`.

#### Scenario: Floor test keeps its old core

- **WHEN** the default core advances
- **THEN** `opm/helper/platformmodule/generate_test.go` still holds its synthetic core and catalog versions, and `.cascade-frozen` names that file with the reason
