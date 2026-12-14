# Design

## Context

See `proposal.md` for the motivation. The state of `main` that shapes the design:

- The default schema module is `opmodel.dev/core@v2.0.0-beta.4` (`opm/schema/loader.go`). A second constant holds the core path, built from two parts: `CorePath = CoreModule + "@v2"` in `opm/internal/modversion`. A search for the module path does not find it. It feeds the platform module helper and the provider set of a catalog.
- The synthesized instance does not use that constant. It imports core at the major of the core release that the kernel resolved, and resolves the import in the module's own dependency list.
- `schema.ProvidedBySince` (`2.0.0-alpha.12`) and `schema.ProvidesSince` (`2.0.0-beta.3`) are exported. `Catalog.Provides` compares the catalog's core pin with `ProvidesSince`. With a pin at `v1.2.0` and the old value, every catalog on core 1 would take the deprecated fallback, because 1.2.0 sorts below 2.0.0-beta.3.
- 35 `cue.mod/module.cue` files pin core 2. `cue` can resolve eight of them. The other 27 are test trees under `testdata/render` whose other deps exist only in memory at test time. The repo's cascade task already keeps the core version of `testdata/cue.mod` and of all 30 trees under `testdata/render` as text, by design.
- The cascade files name core under one key, `CORE_KEY` in `.tasks/cascade/lib.sh`. The org workflow repo holds a copy of the pin reader and the sha256 of four cascade files of this repo.
- `.cascade-hold` holds the catalog pin at 4.8.0. The catalog on core 1 exists as the dev build `v4.8.0-0.dev.1797166409.g426c2a3`; the owner decided that 4.9.0 is cut when this change is built and green on that dev build.
- The release-pin gate fails a release pull request on a `-0.dev.` pin in any tracked `cue.mod/module.cue`.

## Goals / Non-Goals

**Goals:**

- The kernel's default, its generated platform modules and its synthesized instances are on core 1.2.0.
- Every fixture and every test is on core 1, and the catalog pin is a catalog built on core 1.
- No pin is edited by hand: the repo's task and the `cue` module commands move every pin.
- The render gives the same objects as before the move.
- A consumer has one note that says what to change.

**Non-Goals:**

- The render output as plain data, the moves of the cli and the controller, and any change to core or the catalog.
- A new refusal for a catalog or a module on another core major. It is a follow-up.
- The removal of the deprecated provider fallback and of the code that tolerates a missing collision report.
- A lasting test for a module whose imports stay on core 2.
- The open pull requests of the release bot and of Dependabot.

## Research & Decisions

The decisions stand in `decisions.md`. This section holds what the research found.

### The kernel on core 1, with four mixes of core majors

**Context**: Nobody had rendered with the kernel on core 1, and the fleets stage needs to know what a module on core 2 does.
**Explored**: A trial move in a scratch copy and one render of the flow fixture for each mix: `evidence/01-kernel-on-core-v1/README.md`.
**Finding**: With everything on core 1 the fixture renders five objects. With only the module on core 2 it renders the same bytes. The kernel of `main` (core 2, catalog 4.8.0) gives the same bytes too: one sha256 for all three. With the released catalog 4.8.0 the render fails in the deployment transformer: `output is not concrete: ... error in call to list.Concat: non-concrete value _`. A module with no core 1 in its dependency list fails when the kernel makes its instance: `cannot find module providing package opmodel.dev/core@v1`.

### How the test trees move

**Context**: The workspace rule forbids a hand edit of a pin, and `cue` cannot resolve 27 trees.
**Explored**: The planned edit of the cascade task, run in the scratch copy with the real resolver: `evidence/01-kernel-on-core-v1/README.md`, with the edit in `evidence/01-kernel-on-core-v1/cascade/cascade-files.patch`.
**Finding**: The task moves 31 module files as text and exits 0. On the four of them that `cue` can resolve, its result equals the result of `cue mod get` and `cue mod tidy` byte for byte. The order matters: when the task runs after the dev build is pinned, it raises the dev build to 4.8.0, the newest release, which is on core 2.

### An older core on core major 1

**Context**: Ten tests copy a fixture and pin the copy to an old core 2 prerelease.
**Explored**: The same tests with core 1.1.0 as the older core, and the floor tests with a hand-built platform value: `evidence/01-kernel-on-core-v1/README.md`.
**Finding**: Core 1.1.0 holds the schema of the old v1 generation. A platform fixture and a catalog fixture pinned to it do not build. So core major 1 has no older core. The four floor tests pass with a platform made by `platform.NewPlatformFromValue` from a value whose `#contracts` holds no `providedBy`.

## Decisions

The decisions of this change stand in `decisions.md`.

## The form in files

### Go constants

```go
// opm/schema/loader.go
const DefaultSchemaModule = "opmodel.dev/core@v1.2.0"

// opm/internal/modversion/modversion.go
CorePath = CoreModule + "@v1"

// opm/schema/paths.go
const ProvidedBySince = "1.2.0"
const ProvidesSince = "1.2.0"
```

In `opm/platform/contracts.go`, each release in the table of report fields and the release of a missing `#contracts` becomes `"1.2.0"`. The doc comments of these constants, of `PlatformCoreTooOldError`, of `Catalog.Provides` and of the packages that name a core 2 prerelease as the first release of a field say `1.2.0`, or drop the release where the sentence needs none.

### The cascade files

The build applies `evidence/01-kernel-on-core-v1/cascade/cascade-files.patch` byte for byte. The results are `evidence/01-kernel-on-core-v1/cascade/lib.sh.planned` and `cascade.sh.planned`.

| File | sha256 after the change |
| --- | --- |
| `.tasks/cascade/lib.sh` | `6e8972723694ea9a0ce4417ef4df63f5575f0336bdbf034b551da4aac0659253` |
| `.tasks/cascade/cascade.sh` | `d9deadcbb77a9884335bede1523758591a8e75fbb070996df489bfdc015576eb` |
| `.tasks/cascade/pins.sh` | `4b18bf587622e5a06276e8f92d32ab5658494367f259e0ef50f5a024cfd84382` (no change) |
| `.tasks/cascade/classes` | `e9c3926e0f2b7324e4d9770b553ecac24df39273813eb33cf60716ef43f54c10` (no change) |

The edit has three parts. `CORE_KEY` becomes `opmodel.dev/core@v1`. `set_dep_v` takes an optional fourth argument, the new key of the block. A new function, `other_core_key`, prints the first dependency key of `opmodel.dev/core` at another major. In the text step of `cascade.sh`, a tree with no block under `CORE_KEY` and a block of core at another major gets the key and the loader's version, unless `.cascade-frozen` lists the file.

### The order of the pin moves

1. The Go constants, the import text and the cascade files change.
2. `CASCADE_ALLOW_DIRTY=1 task -x deps:cascade` runs, with `.cascade-hold` still in place. It moves `testdata/cue.mod/module.cue` and the 30 files under `testdata/render` to `"opmodel.dev/core@v1"` at `v1.2.0`. It leaves the catalog at 4.8.0.
3. In `modules/opm_platform`, `testdata/modules/web_app`, `testdata/parity` and `testdata/parity/opm_platform`: `cue mod get opmodel.dev/core@v1.2.0 opmodel.dev/catalogs/opm@v4.8.0-0.dev.1797166409.g426c2a3`, then `cue mod tidy`.
4. In the last slice, `.cascade-hold` goes and `task -x deps:cascade` moves the catalog pin of the four modules to the release.

The cascade task MUST NOT run between the third and the fourth point. The hand-run task `task cue:deps:update` MUST NOT run there either: both would raise the dev build to 4.8.0.

### The tests on old cores

| Tests | What they protect | What they become |
| --- | --- | --- |
| `TestDefaultSchemaModule_PinsVerifiedRelease`, `TestDefaultSchemaVersion_IsTheDefaultModulesVersion`, `TestDefaultCoreVersion_IsTheDefaultSchemaRelease` | The shape of the default and that the fixtures follow it | Kept; they assert core major 1 |
| `TestKernel_SynthesizeInstance_BareMajorKernelResolvesThroughCache` | A bare-major kernel resolves through the cache | Kept, with the bare major `opmodel.dev/core@v1` |
| `TestClosure_*`, `TestGenerate_*`, `TestFiles_WriteTo`, the module file tests and the local replacement tests of `renderstage`, `TestCatalog_Requires*`, `TestCatalog_Provides_ParityWithFold` | Module file mechanics on synthetic values, and that the field equals the fallback on the pinned core | Kept; a literal that must agree with the core path moves to core 1 with a core 1 version; a row of a parse table that shows another major stays |
| `TestRender_OlderCorePlatformRefusedBeforeStaging`, `TestRender_UnnamedOlderCorePlatformSameMessageAsContracts`, `TestRender_OlderCorePlatformFloorMatchesCoreFloor`, the older-core case of `TestRender_WritesNoStagingFile` | The floor refusal before staging, its typed error and its text | Kept on a hand-built platform value with no `providedBy`; the release in the error is `1.2.0` |
| `TestContracts_MissingInventoryErrors`, `TestContracts_InventoryPredatingTheReportErrors`, `TestContracts_InventoryPredatingProvidedByErrors`, `TestPlatformCoreTooOldError_*` | The typed error for each missing report field | Kept; the release is `1.2.0` |
| `TestContracts_InventoryPredatingTheCollisionReportReadsEmpty` | An absent collision report decodes as empty | Kept on a hand-built value |
| `TestCatalog_Provides_CorePinDecidesThePath` | The core pin decides the path of the provider set | Kept with `opmodel.dev/core@v1` and the older pin `v1.1.0`, never resolved; one new row for a pin on another major |
| `TestRender_OlderCoreWithoutCollisionReportRendersUnchanged`, `TestRender_HandBuiltOlderCoreCollidingPlatformNeverRenders` | A render with a platform module on a core without the collision report | Removed: no core 1 release lacks the report, so no platform module reaches the path. The requirement goes with them |
| `TestCatalog_Provides_OldCatalogFallsBackToFold` | The fallback for a real catalog on a core before `provides` | Removed: no core 1 release before 1.2.0 builds a catalog. `TestCatalog_Provides_CorePinDecidesThePath` keeps the rule offline |

### The frozen-pins file

`.cascade-frozen` keeps one entry for each test file that still holds a core or catalog literal on purpose, under the key that the file names after the change. The entries of `opm/kernel/render_collision_test.go` and `opm/kernel/render_core_floor_test.go` go when those files hold no such literal. `.cascade-hold` goes in the last slice.

### The breaking note

The title of the pull request: `feat(schema)!: build the kernel on core 1.2.0`. The footer block for the notes of the pull request body, which the merge passes as the squash message:

```text
BREAKING CHANGE: the kernel builds on opmodel.dev/core at major 1. schema.DefaultSchemaModule is "opmodel.dev/core@v1.2.0" (was "opmodel.dev/core@v2.0.0-beta.4") and platformmodule.CorePath is "opmodel.dev/core@v1". Each generated platform module and each synthesized instance is on core major 1. schema.ProvidedBySince and schema.ProvidesSince are "1.2.0", and PlatformCoreTooOldError names release 1.2.0. Core 1.2.0 holds the same schema as core 2.0.0-beta.4, so no definition changes. To migrate: first, pin a catalog that is built on core 1, opmodel.dev/catalogs/opm at v4.9.0 or later, in every platform and module; a render with catalog 4.8.0 or older fails in a transformer with "output is not concrete". Second, give every module opmodel.dev/core at major 1 in its dependency list, through its own imports or through a catalog on core 1; without it SynthesizeInstance fails with "cannot find module providing package". Third, move a platform module that imports core to opmodel.dev/core at major 1, version v1.2.0. Fourth, a consumer that passes its own schema.OCILoader names a core 1 release.
```

Every `@` in the block is glued to a word, and no line starts with a word and an opening parenthesis.

### The partner change in the org workflow repo

It merges before this change. It touches `wiring/lib.sh`, so the pin rule of that repo asks for a canary: this repo. Its content:

- **The copy of the pin reader** (`pins_library` in `.github/scripts/cascade/wiring/lib.sh`). This repo reads its core pin from the Go constant, and the copy's pattern for the constant fits every major, so the reading code stays. Two texts change from `opmodel.dev/core@v2` to `opmodel.dev/core@v1`: the key in the row that the copy prints, and the name in its refusal of a malformed version. After the move the copy prints `opmodel.dev/core@v1`, `core`, `shipped`, `v1.2.0`, `need-human-review`, as `.tasks/cascade/pins.sh` does.
- **The rows of the table** (`mirror_sources`, receiver `library`): `.tasks/cascade/lib.sh` and `.tasks/cascade/cascade.sh` take the sha256 of the table above. The rows of `pins.sh` and `classes` stay.
- **The allow-list and the classes** stay: the task writes the same paths (any `cue.mod/module.cue`, `opm/schema/loader.go`, `docs/getting-started.md`, `AGENTS.md`). The comment that names the commit of this repo from which the allow-list was read names the file after the move.
- **The mirror case**, as for the catalog: byte copies of the four recorded files under `wiring/test/receivers/library/` (`pins.sh.copy`, `lib.sh.copy`, `classes.copy`, `cascade.sh.copy`). `lib.sh.copy` and `cascade.sh.copy` are the planned files of this change; the other two are the files of `main` today. The case proves each recorded sha256 against its copy, and runs this repo's reader beside the mirror on the same commits. The reader sources `lib.sh` from its own folder, so the case lays the two copies side by side under their real names.

The build holds the two files to the planned bytes with a sha256 check. When a review changes them, the rows of the partner change follow before either merges.

## Risks / Trade-offs

- A consumer with a catalog on core 2 gets CUE's error, which does not name the cause. The breaking note and the docs say it; a plain refusal is a follow-up.
- The record of equal bytes covers one fixture with five objects. The parity harness holds the kernel equal to the pure-CUE oracle on every shipped case after the move, on the catalog on core 1.
- The first slice is large: the default, about 90 fixture files and their tests are true only together.
- The scenarios of the full cascade suite that need the real registry run after the catalog release. The offline set is the gate of the first slice.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Schema default and constants | The exported constants and functions of `opm/schema` and of `opm/helper/platformmodule`, and `Kernel.SynthesizeInstance`, in the Go tests | A default on another core major or of another shape, a core path that disagrees with the default, a wrong first release in a constant, another error for a module that lacks the kernel's core major | Nothing that a consumer sees | The core schema: the real registry, through the shared module cache |
| Render on core 1 | `Kernel.Render`, `Platform.Contracts` and `Platform.CoreFloor` over the fixture trees, the parity harness and the flow test | A render that fails or changes on core 1, a floor refusal with another release or after staging, a wrong contract report | The equality with the render before the move; a module whose imports stay on core 2 | Core and the opm catalog: the real registry. The fixture modules and catalogs: the in-process registry |
| Catalog provider set | `Catalog.Provides` over catalogs from a directory and over values with a committed module file | The wrong path for a catalog on core 1, and for a catalog whose only core pin is on another major | A real catalog on an older core 1 release, which does not exist | Core: the real registry |
| Cascade task | The command `task -x deps:cascade` and the pin report `.tasks/cascade/pins.sh`, run by the repo's cascade suite | A tree that does not cross to the core key, a frozen tree that moves, a pin report under the wrong key, a dev build or a hold that stays after the last slice | The checksum check of the org workflow repo, which runs there; a live run of the bot | The resolver: the suite's stub. The full set of the suite: the real registry |
| Docs and hand-run tasks | Not proven by a test | A broken docs build (`task docs:bundle:check`) and a wrong citation (`task cite-lint`) | The words of the docs: verify reads the docs list. The task `cue:deps:update`: the repo has no test for it, and it cannot run while the catalog pin is a dev build | None |
| Record of the move | Not proven by a test | Nothing after the move: the comparison is made on the trial and again on the built branch, and kept in the change | A transformer that the flow fixture does not use; a later drift, which the parity harness covers only against the oracle | Core and the opm catalog: the real registry, at both pairs of versions |

## Interface sheet

Settled at Program design.

### Schema default and constants

- Names: `schema.DefaultSchemaModule`, `schema.DefaultSchemaVersion()`, `schema.ProvidedBySince`, `schema.ProvidesSince`, `platformmodule.CorePath`, `Kernel.SynthesizeInstance`.
- A caller must know: the default is `opmodel.dev/core@v1.2.0` and its version is `v1.2.0`. Both first-release constants are `1.2.0`. The core path is `opmodel.dev/core@v1`, on the major of the default. `SynthesizeInstance` makes the instance on the core major of the kernel's schema release. When the module's dependency list holds no core at that major, it returns no instance and an error whose text holds `cannot find module providing package opmodel.dev/core@v` and the major.
- Hidden: the internal constant behind the core path, and how the instance file is written.

### Render on core 1

- Names: `Kernel.Render`, `Platform.Contracts()`, `Platform.CoreFloor()`, `PlatformCoreTooOldError` with its fields `Platform`, `Field`, `Since` and `Require`.
- A caller must know: a platform whose `#contracts` holds no `providedBy` is refused before staging with the typed error. `Since` and `Require` are `1.2.0`, and the text says to pin `opmodel.dev/core` at `v1.2.0` or later. A missing report field of the inventory gives the same error type with `1.2.0`. An absent collision report decodes as empty. The error is no `*RenderError`, and no result comes with it.
- Hidden: the render glue and the staging.

### Catalog provider set

- Names: `Catalog.Provides()`.
- A caller must know: a catalog whose committed module file pins `opmodel.dev/core@v1` at `v1.2.0` or later, and that carries `provides`, is read from that field. A pin of `opmodel.dev/core@v1` below `v1.2.0` runs the fallback, also over an authored field. A catalog whose only core pin is on another major, or that has no core pin, decides by the presence of the field. The result is sorted and has no duplicate.
- Hidden: the fallback walk and the read of the module file.

### Cascade task

- Command: `task -x deps:cascade`. It reads `CASCADE_RESOLVER` (the path of the resolver) and `CASCADE_ALLOW_DIRTY` (`1` lets it run on a tree with changes).
- Exit codes: 0, the working tree changed; 3, nothing to do. Any other exit code is an error, as before.
- A caller must know: the core key is `opmodel.dev/core@v1`. The task sets the core version of `testdata/cue.mod/module.cue` and of each `testdata/render/**/cue.mod/module.cue` as text. A file with no block under the core key and a block of core at another major gets the key and the loader's version; no other byte changes. A file that `.cascade-frozen` lists stays byte-unchanged.
- Pin report: `.tasks/cascade/pins.sh WORKTREE` or `.tasks/cascade/pins.sh <ref>` prints one row for each pin: key, display name, class, version, labels. The core row has the key `opmodel.dev/core@v1`.
- Suite: `task -x deps:cascade:test`; `CASCADE_TEST_SET=offline` runs the set with no network.
- Hidden: the shell functions of `lib.sh`.

## Libraries

Settled at Program design.

- CUE module `opmodel.dev/core`, version `v1.2.0` (was `v2.0.0-beta.4`), known. Not checked: it is OPM's own module, from OPM's own registry.
- CUE module `opmodel.dev/catalogs/opm`, version `v4.8.0-0.dev.1797166409.g426c2a3` until the last slice, then the released `v4.9.0` (was `v4.8.0`), known. Not checked: it is OPM's own module, from OPM's own registry.

No Go module is added and no Go module changes its version.

## Docs

Settled at Slices and tests.

### New

- A consumer must learn what the kernel needs after the move: a catalog built on core 1, and `opmodel.dev/core@v1` in the dependency list of each module, with the two errors that show when one is missing. `docs/getting-started.md` says it, and the doc comment of `Kernel.SynthesizeInstance` names the error for the module.

### Changed

- The core that the kernel builds on, in the repo guide, the readme, the glossary, the getting-started page, `references/testing.md` and `references/release-cascade.md`. Search for `opmodel.dev/core@v2`, `core@v2` and `v2.0.0-beta.4`.
- The release that a doc names as the first release of a field or as the render floor, in the doc comments and in the two site pages under `docs/site/diagnostics/`. Search for `2.0.0-alpha` and `2.0.0-beta`.
- The `OCILoader` example in `AGENTS.md` and `docs/getting-started.md`: it names `opmodel.dev/core@v1.2.0`.
- How a test gets the value of an older schema, in `references/testing.md`. Search for `re-pin` and `older core`.

### Retired

- `opmodel.dev/core@v2` as the kernel's schema module.
- `2.0.0-alpha.12`, `2.0.0-alpha.13` and `2.0.0-beta.3` as the first release of a field.

### Removed

none

## Slices

### S1: The kernel builds on core 1

Delivers: Empty Module resolves the default; ResolvedVersion reports the resolution of the default; The default is on core major 1; The core path and the default are on one major; The constants name release 1.2.0; The floor error names release 1.2.0; Default resolves the pinned release; A bare major resolves within its major (opt-in); A module without the core major of the kernel is refused with the name of the package; The default kernel makes the instance on core major 1; A platform between the floor and the default renders; The pin assertion checks shape, not the release; Served fixtures pin the default release; An older-core test survives a default move; Synthesis on a pinned kernel loads no schema; Synthesis on a bare-major kernel resolves through the cache; Schema resolved via the default module identifier; Caller-pinned earlier major still loads; A current-core platform is not affected; An older core raises the typed error; An older-core platform is refused before staging; An older-core platform constructs and is refused later; Contracts and the floor no longer read Package; Each call returns its own inventory; Concurrent reads of one platform are race-free; A hand-built platform keeps its results; A contracts value that does not evaluate still constructs; The zero platform reports no contracts; An inventory that predates the comparable-predicate report is refused; An inventory that predates the provider count is refused; An inventory that predates the collision report reads no collision; A core pin on another major decides by presence; Core's provider set is read when the catalog carries it; A catalog built against an older core falls back; Default core pin; Schema cache test; The record shows equal bytes on the built branch; Core moves and the examples follow; A lagging example catches up on the next core move; No core move, no docs edit; Another major is left alone; A release named in prose is left alone; A newer core is published; The resolver keeps core where it is; The resolver warns of a new core major; A frozen loader holds back the catalog; A core move is recorded in a warning; Every render tree follows; A lagging tree catches up; Frozen module; Tidy raises a frozen key; pins.sh reports two pins; A frozen module stays byte-unchanged; A release of another major is not rewritten; A frozen docs file is left byte-unchanged; Default advanced first; A catalog built on a newer core; Floor test keeps its old core
Seam: Schema default and constants; Render on core 1; Catalog provider set; Cascade task; Record of the move
May affect: opm/schema/loader_test.go; opm/schema/cache_test.go; opm/errors/coretooold_test.go; opm/errors/classify_cue_test.go; opm/catalog/provides_test.go; opm/catalog/provides_parity_test.go; opm/catalog/requires_test.go; opm/helper/platformmodule/closure_test.go; opm/helper/platformmodule/generate_test.go; opm/helper/platformmodule/write_test.go; opm/internal/registrytest/registrytest_test.go; opm/internal/renderstage/modfile_test.go; opm/internal/renderstage/stage_test.go; opm/internal/synth/instance_test.go; opm/internal/synth/render_test.go; opm/internal/loader/load_test.go; opm/kernel/render_core_floor_test.go; opm/kernel/render_collision_test.go; opm/kernel/render_no_staging_test.go; opm/kernel/synth_test.go; opm/kernel/render_test.go; opm/platform/contracts_test.go; opm/platform/contracts_record_test.go; .tasks/cascade/test.sh
Depends on: none
Done when: `task check` passes, `CASCADE_TEST_SET=offline task -x deps:cascade:test` passes, no tracked `cue.mod/module.cue` names `opmodel.dev/core@v2`, and the two cascade files have the sha256 of this design.
Evidence: `evidence/01-kernel-on-core-v1/README.md` (the four mixes of core majors, the equal bytes, the move of the test trees by the task, core 1.1.0 as an older core, the floor tests on a hand-built value); `evidence/01-kernel-on-core-v1/cascade/cascade-files.patch` (the planned bytes of the cascade files)

### S2: The cascade suite proves the crossing

Delivers: Tests only: A tree on another core major crosses to the core key; A frozen tree does not cross
Seam: Cascade task
May affect: .tasks/cascade/test.sh
Depends on: S1
Done when: `CASCADE_TEST_SET=offline task -x deps:cascade:test` passes with the two new scenarios, and `task check` passes.
Evidence: `evidence/01-kernel-on-core-v1/README.md` (the task crossed 31 files in the scratch copy)

### S3: The docs name core 1

Delivers: No front-door list names three kinds; The schema is named by its module; The API stability section says pinned by default; The schema versioning section says pinned by default
Seam: Docs and hand-run tasks
May affect: none
Depends on: S1
Done when: the docs list of this design has no open item, and `task check` passes.
Evidence: none

### S4: The released catalog and the pin of the org workflows

Delivers: The release-pin check passes and the pin report names the release
Seam: Cascade task
May affect: .tasks/cascade/test.sh
Depends on: S1; S2
Done when: `task deps:release-check` passes, `.cascade-hold` is gone, the pin report names the catalog at the release that the parent session named, all six workflow references name the commit that the parent session named, and `task check` passes.
Evidence: `evidence/01-kernel-on-core-v1/README.md` (the order of the pin moves; the task leaves a module alone until the hold goes)
