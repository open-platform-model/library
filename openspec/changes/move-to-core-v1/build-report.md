# Build report: move-to-core-v1

Base: main

The local branch `main` of the build's checkout was behind `origin/main` (`cefa0d12`), so every range of the build used `origin/main`.

The build ran in two runs of one session. The first run built slices S1, S2 and S3 and stopped. The second run resumed at slice S4, step (a), and ended the build.

## Slices and commits

| Slice | Commit | Title | Role |
| --- | --- | --- | --- |
| S1 | `c15073e6` | `test(schema): move the tests of the kernel and the cascade to core 1` | tests commit |
| S1 | `afb4a6cd` | `test(fixtures): move the fixture trees under testdata to core 1.2.0` | tests commit (the fixtures) |
| S1 | `dd0418b2` | `feat(schema)!: build the kernel on core 1.2.0` | code commit |
| S2 | `1ae600cf` | `test(cascade): cover the crossing of a tree to the core key` | tests commit |
| S2 | `062dfe71` | `chore(openspec): close the cascade suite slice of move-to-core-v1` | closing commit (`tasks.md` alone, a tests-only slice) |
| S3 | `d581dff2` | `docs: name core 1 as the schema that the kernel builds on` | the one commit of the slice |
| S4 | `a515b795` | `test(cascade): cover the released catalog pin and the ended hold` | tests commit |
| S4 | `d9295e4a` | `test(fixtures): pin the released opm catalog v4.9.0 under testdata` | tests commit (the fixtures) |
| S4 | `1dd527a9` | `ci(deps): end the catalog hold and pin the org workflows at ab6d03c` | code commit |

The docs commit: `c4da1254`, `docs(cascade): say that a test tree crosses to the core 1 key`. It changed one sentence of `references/release-cascade.md`.

## Decisions of the build session

- **The fixtures have a tests commit of their own, in S1 and in S4.** The test-file patterns of the repo include `**/testdata/**`. Tasks 1.10 to 1.12 and task 4.3 change files under `testdata/`, and they need the code of the slice first (the cascade files and the Go default in S1, the removal of the hold in S4). So the code step of S1 ran in two parts with fresh writers. After the first part (tasks 1.8 to 1.12), the session checked every changed line under `testdata/` by a script: 56 import lines, 34 pairs of core key and version, 3 catalog pins, and 2 comment lines that named the core major of a fixture module, in 90 files. It committed those files with the trailer of the slice. The second writer then worked under the test lock against that commit. In S4 the same check found 3 changed lines, the catalog pin of three module files. Every commit that changes a test file carries a `Tests-For` trailer.
- **S3 was built without the test steps.** Its seam is "Docs and hand-run tasks", which the plan records as not proven by a test. One writer built the slice, and its report says how each part of the Done when line holds.
- **The red check of S1.** Many changed tests failed while their fixture was built, with `cannot find module providing package opmodel.dev/core@v1`, and not at their own assertion. The session took that as the right reason: the fixture text was on core 1 and the default of the kernel, which feeds the test harness, was still on core 2. For the scenario "Synthesis on a bare-major kernel resolves through the cache" no test was red at an assertion.
- **Task 4.3 ran with `CASCADE_ALLOW_DIRTY=1`.** The task says "on a clean tree". The tree could not be clean inside the slice: the removal of `.cascade-hold` was not committed, and the cascade task counts an untracked file of the flow as a change. The form is the one of task 1.11.

## How the pins moved

- Task 1.11: `CASCADE_ALLOW_DIRTY=1 task -x deps:cascade`, once, exit 0, with the resolver of the org workflow repo at the commit that this repo pinned (`70abeb08`). It changed `testdata/cue.mod/module.cue` and the 30 module files under `testdata/render`, and no other file.
- Task 1.12: `cue mod get opmodel.dev/core@v1.2.0 opmodel.dev/catalogs/opm@v4.8.0-0.dev.1797166409.g426c2a3` and `cue mod tidy` in the four catalog modules.
- Task 4.3: `CASCADE_ALLOW_DIRTY=1 task -x deps:cascade`, once, exit 0, with the same resolver (its files are equal at `70abeb08` and at `ab6d03ca`). It ran `cue mod get opmodel.dev/core@v1.2.0 opmodel.dev/catalogs/opm@v4.9.0` in the four catalog modules and changed only their four module files.
- Task 4.4: `task cue:deps:update`, exit 0. Every module reads `(unchanged)`; no file changed.
- No pin was edited by hand.

## The cascade files

| File | sha256 |
| --- | --- |
| `.tasks/cascade/lib.sh` | `6e8972723694ea9a0ce4417ef4df63f5575f0336bdbf034b551da4aac0659253` |
| `.tasks/cascade/cascade.sh` | `d9deadcbb77a9884335bede1523758591a8e75fbb070996df489bfdc015576eb` |
| `.tasks/cascade/pins.sh` | `4b18bf587622e5a06276e8f92d32ab5658494367f259e0ef50f5a024cfd84382` |
| `.tasks/cascade/classes` | `e9c3926e0f2b7324e4d9770b553ecac24df39273813eb33cf60716ef43f54c10` |

The patch of the plan applied byte for byte. The four values equal the table of the design.

## Gates

Each gate ran alone, and the session read its exit code.

- Task 1.16: `task check` exit 0 (`Totals: 28 passed, 0 failed (28 items)`); `CASCADE_TEST_SET=offline task -x deps:cascade:test` exit 0 (11 cases pass); `task cue:check` exit 0; `OPM_FLOW_TEST_FORCE=1 task cue:test:flow` exit 0 (`--- PASS: TestFlow_WebApp_OnOpmPlatform`). `task test`: exit 0, 23 packages pass, 0 fail, 2 have no test files. That run was on core `v1.2.0` and the catalog dev build `v4.8.0-0.dev.1797166409.g426c2a3`.
- Task 2.2: the offline cascade suite exit 0 (13 cases pass, with the two new ones); `task check` exit 0.
- Task 3.4: `task docs:bundle:check` exit 0 (`opm-docs check: library OK (23 pages)`); `task cite-lint` exit 0 (`302 files checked, 1024 skipped, 0 findings`); `task check` exit 0.
- Task 4.6: `task deps:release-check` exit 0 (`Release-pin gate passed`); `task check` exit 0 (23 Go packages pass, 0 fail; `cascade wiring: ok, .github ab6d03ca8a2c131ad80dadf0c0172ff5d22fa5c5 (.github main)`); the offline cascade suite exit 0 (14 cases pass); `OPM_FLOW_TEST_FORCE=1 task cue:test:flow` exit 0. `task test` on the catalog `v4.9.0`: exit 0, 23 packages pass, 0 fail.
- After the docs commit: `task test` exit 0 (23 packages pass, 0 fail); `task check:commit` exit 0.

Where a run of `task test` or of the flow test was served from the Go test cache, the session ran it once more with `GOFLAGS=-count=1`, as evidence only; the result was the same.

### The full set of the cascade suite (task 4.6)

`task -x deps:cascade:test`, with `CASCADE_RESOLVER_REAL` set to the resolver of the org workflow repo, so that the title and body case runs. Exit 0. 18 cases pass: checksum, pins, older, S1, S3, S6, S7, S8, S9, S10, S11, S12, S13, S14, S2, S4, S4b, S5. No case was skipped.

### Scenarios of the full set that need a catalog on core 1 (task 1.7)

The cases S2, S4, S4b and S5 run `cue mod get` and `cue mod tidy` against the registry with the catalog that the tree pins, so they need a catalog on core 1. They run only in the full set. They cover the scenarios "Core moves and the examples follow", "A lagging example catches up on the next core move", "Another major is left alone", "A release named in prose is left alone", "A newer core is published", "A core move is recorded in a warning", "Every render tree follows", "Frozen module", "Tidy raises a frozen key", "A frozen module stays byte-unchanged", "A release of another major is not rewritten" and "A frozen docs file is left byte-unchanged". S2 and S4 also need the docs examples on core 1, which S3 delivers. The older catalog of the suite's data stays `v4.5.0`, which is on core 2: no older catalog on core 1 exists.

### The API diff (task 1.16)

`task api:diff`, exit 0:

```text
## API diff against v1.0.0-beta.10

mode: warn (v1.0.0-beta.10 is a prerelease: incompatible changes warn and pass)

Incompatible changes in this change (3):

- ./opm/helper/platformmodule.CorePath: value changed from "opmodel.dev/core@v2" to "opmodel.dev/core@v1"
- ./opm/schema.ProvidedBySince: value changed from "2.0.0-alpha.12" to "1.2.0"
- ./opm/schema.ProvidesSince: value changed from "2.0.0-beta.3" to "1.2.0"

A breaking change needs a `feat!` commit with a `BREAKING CHANGE:` footer that is its migration note (ADR-010).

Allowed (the release cascade's core pin, never charged):

- ./opm/schema.DefaultSchemaModule: value changed from "opmodel.dev/core@v2.0.0-beta.4" to "opmodel.dev/core@v1.2.0"
```

### The record of equal bytes (task 1.15)

`evidence/01-kernel-on-core-v1/built-branch.md`: the built branch and `main` at `cefa0d12` both render 5 objects of the flow fixture, with the sha256 `cd83c34a524d1e59aab9d1aad0c5e9abc862220ff09ed53e4086dfee5a634543` for both. The record was made in S1, on the catalog dev build.

## Tests

- Removed, as the plan says: `TestCatalog_Provides_OldCatalogFallsBackToFold`, `TestRender_OlderCoreWithoutCollisionReportRendersUnchanged`, `TestRender_HandBuiltOlderCoreCollidingPlatformNeverRenders`.
- New Go tests: `TestOCILoader_CallerPinnedReleaseLoadsExactly`, `TestOCILoader_DefaultResolvesFromSharedCache`, `TestSinceConstants_NameRelease120`, `TestProvidedBySince_IsNotAboveTheDefault`, `TestCorePath_IsOnTheMajorOfTheDefault`, `TestKernel_SynthesizeInstance_DefaultKernelImportsCoreMajor1`, `TestKernel_SynthesizeInstance_ModuleWithoutTheKernelsCoreMajorIsRefused`.
- New cases of the cascade suite: S12 (a tree on another core major crosses to the core key), S13 (a frozen tree does not cross), S14 (the release-pin check passes, the pin report names a release, no hold entry for the catalog).

### Guard tests

Each passed before the code by design, and each failed on its break check.

| Guard test | Scenario that it guards |
| --- | --- |
| `TestCorePath_IsOnTheMajorOfTheDefault` | The core path and the default are on one major |
| `TestProvidedBySince_IsNotAboveTheDefault` | A platform between the floor and the default renders |
| `TestOCILoader_CallerPinnedReleaseLoadsExactly` | Caller-pinned earlier major still loads |
| `TestContracts_InventoryPredatingTheCollisionReportReadsEmpty` | An inventory that predates the collision report reads no collision |
| The older-core case of `TestRender_WritesNoStagingFile` | An older-core platform is refused before staging |
| `TestPlatformCoreTooOldError_*` (the form of the message) | The floor error names release 1.2.0 |
| Suite case S12 | A tree on another core major crosses to the core key |
| Suite case S13 | A frozen tree does not cross |

### Scenarios with no test, by the seam map of the plan

"The record shows equal bytes on the built branch", "Default advanced first", "A catalog built on a newer core", and the four docs scenarios of S3.

## Disputed tests, bugs, fix slices

None. No writer disputed a test, fixed a bug or left a bug. The build has no fix slice. No writer handed back a design flaw or an owner decision.

## Failed checks

- S4, a writer's run of the offline cascade suite: exit 2 while the removal of `.cascade-hold` was not staged. The suite archives the files that git lists, and git still listed the removed file. With the removal staged the suite passes. The session ran the gate with the code of the slice staged.
- No red check, test lock, test command or check command of the session failed. No failure of the default branch and no failure of the checkout came up, and no command ran in a changed form as its result.

## Stops

- After S3 the build stopped: slice S4 waited for the released catalog version and the commit of the partner change in the org workflow repo. The parent session named both (`v4.9.0` and `ab6d03ca8a2c131ad80dadf0c0172ff5d22fa5c5`), and the build resumed at S4, step (a). The same session ran both runs, so this report holds the assumptions and the checks of both.

## Assumptions of the writers

- S1 tests. Made-up pins of test data map each core 2 prerelease to the core 1 prerelease of the same number (question: which core 1 versions for made-up pins). The Go text that builds a fixture names `opmodel.dev/core@v1` as a literal (question: literal or derived). The suite case S11 sets the docs example whatever its major, so that the offline set passes before the docs slice (question: how does S11 pass at the end of S1). The hand-built platform value of the floor tests carries every report field but `providedBy` (question: which value stands in for an older-core platform). The bare-major test asserts a `v1.` release that is no dev build and is not below the default (question: how strong is the assertion).
- S1 code. Comment text that names a core 2 release as the first release of a field says `1.2.0` (question: does the task cover example text in comments). `.cascade-frozen`: an entry under each key that a test file holds on purpose; an expected floor release `1.2.0` in an error text is no pin, so `render_collision_test.go`, `render_core_floor_test.go`, `contracts_test.go`, `provides_parity_test.go` and `registrytest_test.go` lost their entries, and `classify_cue_test.go`, `closure_classify_test.go` and `synth_test.go` gained one (question: which files get an entry). The examples of `cue:deps:update` in `Taskfile.yml` read `DEFAULT_CORE=v1.1.0` (question: which value replaces a core 2 prerelease in an example).
- S2. The start state of the two cases is a render tree on `opmodel.dev/core@v2` at `v2.0.0-beta.4` (question: which major and version). S13 also asserts exit 3 and a clean tree (question: is that allowed; it follows the exit contract of the task).
- S3. The two diagnostics pages name `1.2.0` where they named a core 2 prerelease (question: what replaces the old first release). The Beta promise of `README.md` no longer lists the core 2 line beside the library (question: keep it). `references/release-cascade.md` held nothing of the lists Changed and Retired.
- S4 tests. A version with build metadata counts as a release with no prerelease part; the release check and the pin report run in the suite's throwaway copy; only a hold entry for the catalog key fails the case.
- Docs pass. The sentence on the crossing belongs in `references/release-cascade.md`, the one home of the cascade task's behaviour.

## Leads

- `CONSTITUTION.md` and `openspec/config.yaml` list `opmodel.dev/core@v2` among the prerelease lines beside the library; `README.md` no longer does. The sentence is true of the core 2 line.
- `README.md`, API stability, says that the kernel loads older schema versions; core major 1 has no older core that builds today's fixtures.
- `pins.sh` reads the catalog version from one module file. A prerelease that is no dev build in one of the other three catalog modules would pass the release check and the pin report.
- The requirement on the catalog modules says that the catalog's own core pin is on the major of the default. No offline check sees that.
- The spec text of the bare-major scenario names `-0.dev.` builds; the snapshot tags of core have the form `-dev.`. The scenario name "Caller-pinned earlier major still loads" now covers an earlier release of the same major.
- `shellcheck .tasks/cascade/test.sh` prints warnings on lines from before this change; no check of the repo runs it on that file.
- One writer of S1 cut the end of `opm/catalog/provides_parity_test.go` with a script and not with an edit tool. The file vets and its tests pass.

## Where the plan did not fit the repo

- Tasks 1.10 to 1.12 and 4.3 change files that the test lock holds (see the decisions above).
- Task 1.7 says that the offline set covers scenarios that only the full set runs.
- Task 4.3 says "on a clean tree", which the slice cannot give.
- The gates of task 4.6 can run only when the removal of `.cascade-hold` is staged or committed.
- The docs list names searches (`re-pin`, `older core`) that match nothing in `references/testing.md`, and it names the doc comment of `Kernel.SynthesizeInstance` with no task; S3 wrote that comment.

## Rules and commands

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `task check:commit`, exit 0 before each commit that is not a tests commit; not run before a tests commit.

## Fix round

The first verify pass, on `d91a7e7f`, held no finding on behaviour or on a test. It held findings on text and two findings on past commits. This round corrects the text. One writer changed text only, and the session that runs the road checked each sentence and changed three of them. No test file, pin, workflow or cascade file changed.

### Findings

- `docs/getting-started.md` gave the error text of `Kernel.SynthesizeInstance`. The repo rule gives a runtime contract one home, the godoc, and this page links to it. A task of the plan asked for the error on the page; the repo rule wins. Outcome: the page keeps what a module must list and links to the function.
- The delta of `single-build-render` removes the requirement "The glue emits no collision row when the platform carries no collision report" while the guard stays in the code. Route: no change of form. The kept requirement "The glue emits collision rows only with a collision report" already says that the glue emits none without the report, and no platform module on core major 1 reaches the path, so a requirement of its own would hold a scenario that cannot run. Outcome: the Reason of the removal says so in two more sentences. The writer first rewrote it as a modified requirement; that was taken back for this reason.
- The docs list of the design names `references/testing.md` for how a test gets the value of an older schema, and the file held no such text. Outcome: one bullet says that core major 1 has no older core to pin a fixture to, and that such a test compiles a platform value by hand and gives it to `platform.NewPlatformFromValue`.
- Comments that the move made false. Checked against the core releases in the CUE cache: the core 1 releases before 1.2.0 hold no `#contracts`; core 1.2.0 holds it with the collision report; the core 2 prereleases before alpha.13 hold it without the report and fold `definedBy` over every enabled entry. Outcome:
  - `opm/platform/contracts.go`, the `Collisions` field: empty when no enabled entries collide, and when the value carries no collision report.
  - `opm/platform/contracts.go`, `Contracts`: an absent report comes only from a hand-built value or from a platform on a core 2 prerelease before alpha.13, which fails to evaluate a colliding platform.
  - `opm/schema/loader.go`: a platform on a core 1 release before 1.2.0 holds no `#contracts` and is refused; an absent collision report decodes as no collision.
  - `docs/site/diagnostics/colliding-contracts.md`, the page comment: such a platform has no contract inventory, and the render refuses it before this error.
  - `opm/internal/registrytest/registrytest.go`: the kernel builds on one core major, so no fixture pins another line.
- The delta of `deps-cascade` said that the task rewrites only the `v:` inside the `core@v1` block, which did not agree with the added requirement on the crossing. Outcome: the sentence holds for a file that already has that block.
- `README.md`, the beta promise: the docs pass had taken `opmodel.dev/core@v2` out of the list of prerelease lines. Nothing asked for it, and `CONSTITUTION.md` and `openspec/config.yaml` still list it. Outcome: the sentence reads as on the default branch again.

### Answers

The owner answered the two findings on past commits in the Plannotator Inbox on 2026-12-13: "Keep them, here and for the same finding in the later V1 changes".

- Answer: past | dd0418b28908d9b795a9a287557bfefdefec61fb | keep | moves the shipped core default and the test pins under modules/ in one commit | 2026-12-13T21:17Z
- Answer: past | 1dd527a9fd4292f5b1fa1e0bc318f3d60737efa9 | keep | carries the test pin of catalog 4.9.0 under the type ci(deps) | 2026-12-13T21:17Z

The owner answered the finding on the third past commit in the Plannotator Inbox on 2026-12-14: "Keep it".

- Answer: past | aa42e83d60f4d3a49101ada9b1344cc5ea3a39b7 | keep | its title has 72 characters, and the rule asks for under 72 | 2026-12-14T07:13Z

### Checks of the round

- `task test`: exit 0, 23 packages `ok`, none failed.
- `task check:commit`: exit 0, `0 issues.`, `Totals: 28 passed, 0 failed (28 items)`.
- `openspec validate move-to-core-v1 --strict`: the change is valid.
- `task docs:bundle:check`: `opm-docs check: library OK (23 pages)`. `task cite-lint`: 0 findings.
- `gofmt -l opm/` prints nothing and `go build ./...` passes. The Go files changed in comments only.
- No test file and no file under a `testdata` folder changed in the round.

### The verify pass after the round

One pass on `aa42e83d`. It held no finding on behaviour or on a test. It named the two answered past commits as answered. It held four findings on text and one on a past commit. By the owner's standing answer for text findings that are left after the extra round, the session corrected the text in one commit, ran the test command and the check command again, and started no further verify pass.

- `docs/getting-started.md`: the example of the platform helper subscribed the catalog at `4.0.1`, while the same page now asks for `v4.9.0` or later. Outcome: the example names `4.9.0`.
- `docs/site/embedding/embed-the-kernel.md`: the page brief built the tutorial on the catalog at `4.4.1`, which the kernel on core 1 cannot render. Outcome: the brief names `4.9.0`, says why, and tells the writer of the page to check that the module version renders with that catalog. No render of the tutorial was run for this.
- `openspec/specs/schema-dispatch/spec.md`, the Purpose: it named `opmodel.dev/core@v2` as the one schema. A delta cannot change a Purpose. Outcome: the line names `opmodel.dev/core@v1`, by a direct edit.
- The removed requirement of `single-build-render`, named again as still in the code. Route: no change, as in the round above. The owner sees it in the result review.
- Past commit `aa42e83d`, the build report commit of the round: its title has 72 characters, and the rule asks for under 72. It was written by the session that runs the road. The owner answered it at the result review: keep (see `### Answers`).

New leads of this pass, none changed: a test helper keeps a parameter that only one value reaches now (`writeParityCatalogDir` in `opm/catalog/provides_parity_test.go`); examples in four main specs still name a core 2 release.

### Leads of the first pass

None was changed.

- A comment in `opm/platform/contracts_test.go` says that a schema without the report cannot evaluate a colliding platform. It holds for the core 2 prereleases only. It is in a test file, which this round does not touch.
- `Taskfile.yml` gives `DEFAULT_CORE=v1.1.0` as an example, a core that builds no fixture.
- `opm/platform/contracts.go` holds the literal `1.2.0` nine times beside `schema.ProvidedBySince`.
- The words "core v2's shape" stay in a few comments. They name the schema generation, which core major 1 now publishes.
- The record of equal bytes was made on the catalog dev build, not again on 4.9.0. The flow test passes on 4.9.0.
- Scenarios with no test, as the seam map of the plan says: the two of `cue:deps:update` and the record of equal bytes.
