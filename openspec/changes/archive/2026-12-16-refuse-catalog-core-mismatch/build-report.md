# Build report: refuse-catalog-core-mismatch

Base: main

The local `main` of the worktree stood behind the remote, so every range of this build was read against `origin/main` (932ecdbe, release 1.0.0-beta.13). The plan gate was recorded before the build (`gates.json`, approved by the owner on 2026-12-16). Autonomy: `run`, from `global.autonomy` of the workspace `i2c.yaml`. The build started at slice S1; it is no resume.

## Slices

### S1: The kernel reads core imports from a load graph

- Tests commit: f193f3c6 `test(coregraph): cover the core imports read from a load graph`
- Code commit: fc5a5dd2 `feat(kernel): read core imports of a platform from its load graph`
- Checks: red check passed (three tests red on the stub's not-implemented panic, the helper test red on its stub, one guard). Test lock clean. `task test` exit 0. `task check:commit` exit 0 (28 items). The code writer ran `task check` and `task cite-lint`: exit 0.

### S2: A failed render names a core major mismatch

- Tests commit: 5c6699d4 `test(kernel): cover the core major mismatch error of a failed render`
- Code commit: 65afdb34 `feat(kernel): name a core major mismatch in a failed render`
- Checks: red check passed (three `opm/errors` tests red on the stub, three render tests and the flow test red on the assertion that a `*CatalogCoreMismatchError` is in the chain, five guards). Test lock clean. `task test` exit 0. `task check:commit` exit 0. The code writer ran `task check`, `task api:diff` and `OPM_FLOW_TEST_FORCE=1 task cue:test:flow`: exit 0 each; the new flow test ran in the flow run.

### S3: A failed synthesis names a missing core

- Tests commit: 859acf24 `test(kernel): cover the missing-core error of a failed synthesis`
- Code commit: 78ef22e6 `feat(kernel): name a missing core in a failed synthesis`
- Checks: red check passed (three `opm/errors` tests red on the stub, three synthesis tests red on the assertion that a `*ModuleCoreMissingError` is in the chain, one guard). Test lock clean. `task test` exit 0. `task check:commit` exit 0. The code writer ran `task check` and `task api:diff`: exit 0.

## The API diff

`task api:diff` printed, at the S2 and at the S3 code:

```text
## API diff against v1.0.0-beta.13

mode: warn (v1.0.0-beta.13 is a prerelease: incompatible changes warn and pass)

This change adds no incompatible change since v1.0.0-beta.13.
```

The task wording expected the output to list the added types. The script runs `apidiff -incompatible`, so it prints no compatible change. To show the added types, the session ran the same `apidiff` build (from `.tasks/apidiff`) without `-incompatible`, between `v1.0.0-beta.13` and the work tree after S3:

```text
Compatible changes:
- ./opm/errors.CatalogCoreMismatchError: added
- ./opm/errors.ModuleCoreMissingError: added
```

## Guard tests

- `TestRequireLoadGraph_MessageNamesTheCueReleaseAndTheRenderError` (opm/internal/coregraph): guards "A CUE release that changes the load graph is noticed". It checks the test's own graph check with a recording fake: its failure message names the running `cuelang.org/go` version and the mismatch error of `Kernel.Render`. The two platform tests call that check. It covers test code, not product code, so no break check of product code applies.
- `TestRenderCoreMismatch_MissingValueOnOneCoreMajorStaysTransformError`: guards "A missing value on one core major stays a transform error".
- `TestRenderCoreMismatch_PlatformWithNoLoadGraphKeepsTransformError`: guards "A platform value with no load graph keeps the transform error".
- `TestRenderCoreMismatch_WorkingRenderOnTwoCoreMajorsIsNotRefused`: guards "A render that works on two core majors is not refused".
- `TestRenderCoreMismatch_DisabledCatalogOnAnotherCoreMajorChangesNothing`: guards "A disabled catalog on another core major changes nothing".
- `TestRenderCoreMismatch_OutputWithCueErrorStaysTransformError`: guards "An output that carries a CUE error stays a transform error".
- `TestKernel_SynthesizeInstance_OtherFailureHoldsNoMissingCoreError`: guards "Another failure of the synthesis keeps its error".

## Assumptions of the writers

- S1 tests. What is the helper's signature? `registrytest.NewRegistryFromDirWithCoreTwoCopy(t, dir, prefix, from, to Coordinate)`, with paths without the major. How is the CUE release read? With `debug.ReadBuildInfo`, as `opm/internal/cueregression` does. Which value is under test? `Platform.Package` after `Kernel.AcquirePlatformFromDir`. What does a read with no graph return? Zero values beside `ok == false`.
- S1 code. What means "no load graph"? A nil build instance, or one with an empty `Module` (a value compiled from a string has an instance with no module). How does the copy keep its package? Only `<path>@<major>`, the core import, the core pin and the version are rewritten; the package name stays.
- S2 tests. Which `Platform` value does the error carry? The name given to the helper, which is `Metadata.Name`. How do two catalogs avoid colliding contract keys? A test-only copy `alt` of the fixture catalog with its own path and package name. Which instance fails only the enabled catalog in the disabled-catalog test? One with only the failing component, so the gate does not refuse first. Which platform core in the two-core-paths message test? `opmodel.dev/core@v3`, so each catalog path can only come from the catalog list.
- S2 code. Where does the reword happen? `explainCoreMismatch` takes the per-pair error list (`decodeOutputs` returns it; `decodeRendered` keeps its signature for its locked internal test). What is the mark? A private cause type `notConcreteError` with the same text, which unwraps to the CUE error. What happens to a registry entry that cannot be read? It is skipped, and its pairs keep their transform errors. Which version does the error carry? The entry's `version` field, bare.
- S3 tests. What is `Module`? The module path with its major, as the test acquires it. Which module drives the other-failure guard? The body of the existing required-config test.
- S3 code. What does the message hold when no core is listed? The parenthesis is left out. Where does `Module` come from? The module path of the module's own `cue.mod/module.cue`. Which paths count as listed? Every dependency key that starts with `opmodel.dev/core@`.
- Docs pass. Should `docs/getting-started.md` change although the design did not name it? Yes: its two bullets described the old failures. Should the `errors/` line of `references/package-map.md` name the new types? Yes: that line lists the error types.

## Bugs, fix slices and leads

- No bug was fixed, no bug was left, and no fix slice was added.
- Lead: the second-path form of `NewRegistryFromDirWithCoreTwoCopy` keeps the package name of the source catalog, so a platform that imports the copy at a new path does not find the package. No test of this change uses that form; the two-catalog tests use a test-only copy.
- Lead: the doc comment of the private type `registryEntry` in `opm/kernel/render_core_mismatch.go` says that it holds the names of the transformers; the type holds only the key and the version.

## Disputed tests, failed checks and stops

- No disputed test.
- No check failed: every red check, test lock, test command and check command passed on its first run.
- No stop. No base failure and no checkout failure: before the first slice, `task test` and `task check:commit` exited 0 on the plan commit.
- Commands ran as written, with this machine setup on each call: `GOTOOLCHAIN=go1.26.10`, golangci-lint 2.11.4 first on `PATH` (the version that CI pins), zizmor 1.33.1 from an earlier install of the repo's own install task on `PATH`, and `CUE_REGISTRY` and `OPM_REGISTRY` set to the GHCR mapping. Task is 3.52.0. No local registry was started.

## Owner answers that hold for this build

The owner's standing answers for the V1 changes (commit scopes, a commit with no scope, an extra text-only fix round, leftover text findings, pin classes, branch commit titles) were read. None applied during the build.

## Rules and commits

- Project rules: i2c.yaml repo.rules.commit, i2c.yaml repo.rules.release, AGENTS.md ## Text rules
- Check command: `task check:commit`, exit 0 before each code commit and before the docs commit
- Docs commit: d3ba2222 `docs(kernel): name the core major errors in the guide and package map`. After it, `task test`, `task check` and `task check:commit` exited 0.

## Fix round

Base: main (ranges read against `origin/main`, as in the build). The first verify pass held these findings.

- Glossary not extended (code review, `AGENTS.md` Repository rules). Route: Fix. `GLOSSARY.md` gained "Core major mismatch", "Module core missing" and "Load graph", and the "Catalog skew" entry says that "mismatch" alone names another concept. Commit a3564010.
- A test comment cites a "Done when" line of a slice (code review, the Comments rule of `openspec/config.yaml`), at two places in `opm/internal/coregraph/coregraph_test.go`. Route: Test first. The comments say what the tests check. The search of the other test files of the change found no other place. Commit bd93986c (`Tests-For: verify`).
- Dead code: `decodeRendered` had only one caller, an internal test (OpenSpec comparison, WARNING). Route: Test first, then Fix. The test calls `decodeOutputs` and keeps its assertions (commit bd93986c); `decodeRendered` is removed, and the doc of `failedPairs` names `decodeOutputs` (commit a3564010).
- Commit scopes that the repo guide does not list, on four branch commits (code review, past commit). Route: Past commit. The owner's standing answer of 2026-12-12 on commit scopes ("Keep them") answers them; the records are below.

The two changed tests add no behaviour, so no red check applied to them: they passed before the code writer and after it. Test lock against bd93986c: clean. `task test` exit 0; `task check:commit` exit 0 before commit a3564010. The code writer also ran `task docs:bundle:check` and `task cite-lint`: exit 0.

Leads of the first pass, not fixed: the doc comment of the private type `registryEntry` names transformer names that the type does not hold; three copies of the CUE version read in tests; three test helpers that write and acquire a platform the same way; `coregraph` repeats the core module prefix that `modversion` holds; the godoc of `NewRegistryFromDirWithCoreTwoCopy` offers a copy at a new path, but that copy keeps the package name of its source. Suggestions of the OpenSpec comparison, not findings: the design snippet passes the joined error where the code passes the list of pair errors; the two `config-validation` scenarios are checked by a `go doc` read and have no test.

Fix-round commits: bd93986c `test(kernel): decode outputs directly and drop slice cites in comments`, a3564010 `refactor(kernel): drop the dead decode wrapper and name the new terms`.

Project rules: i2c.yaml repo.rules.commit, i2c.yaml repo.rules.release, AGENTS.md ## Text rules
Check command: `task check:commit`, exit 0

### Answers

- Answer: past | 9591ce9c06e9c9efb4be9225f0f56906654c48fe | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T09:16Z
- Answer: past | 9bc31bf3055dac786781a09f23c415a406205daf | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T09:16Z
- Answer: past | a5d320194c2ad3a867ed2979950dfe512b89c408 | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T09:16Z
- Answer: past | f193f3c61440479444dfa796558cbf5a6ae30316 | keep | scope coregraph is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T09:16Z
- Answer: past | 615b4d5a4dcca56d2ecf57680cb18124469c919e | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T09:22Z

## Fix round

Base: main (ranges read against `origin/main`, as in the build). This round followed the result review, and the owner's answer started it.

The owner's answer, 2026-12-16, to the question "Does the kernel read the core major from what CUE resolved, in this change?": "Yes, in this change: one more fix round, test first, then you see only that diff".

The finding. The reader `coregraph.Imports` read the import strings as the files write them (`build.Instance.ImportPaths`), and counted only a string that started with `opmodel.dev/core@`. CUE accepts four spellings of one import (`"opmodel.dev/core@v1:core"`, `"opmodel.dev/core@v1"`, `"opmodel.dev/core:core"`, `"opmodel.dev/core"`) and resolves all four to the same module. So a catalog that wrote `...@v1:core` under a platform that wrote `...@v1` got a false mismatch on the same major, and a spelling with no major was not counted. Route: Test first, then Fix.

- Plan text: a new requirement and scenario, "The spelling of a core import does not change the read". The first requirement says that the read gives the core modules that the imports resolved to. The requirement on the CUE-release test speaks of a resolved core module path. `design.md` (the reader section, the risk list, the seam map, the interface sheet, the S1 Delivers line), `proposal.md` and task 1.6 say the same. `openspec validate refuse-catalog-core-mismatch --strict` passed. The ledger entry on the source of the core major was replaced with the owner's answer, and the two entries that it opened were kept, because each still holds.
- Tests: all four spellings in the platform module, and the `:core` qualifier across two modules, with a fixture catalog in a tree of its own under `opm/internal/coregraph/testdata`. Red check: the three spellings other than `@v1` and the two-module test failed on the read's result. The `@v1` case and the changed guard of `requireLoadGraph` passed as guards: they restate a form that stays.
- Not covered: a catalog that writes core with no major. CUE 0.17.1 does not load such a dependency ("no dependency found for package"), with or without `default: true`. The spelling with no major is covered in the platform module only.
- Code: `Imports` takes the `Module` of each imported instance and keeps a module whose path is exactly `opmodel.dev/core` with a major. The prefix constant is gone. The signature and the form of the result did not change, and no error type changed. The doc comment of `registryEntry` now names only the key and the version.
- Docs: `GLOSSARY.md` "Load graph" and the `internal/coregraph` line of `references/package-map.md`.

Test lock against b43674f6: clean. Before each of the two commits that are not tests commits, `task check:commit` exited 0 (28 items). At the end of the round: `task test` exit 0; `task check` exit 0; `task api:diff` printed "This change adds no incompatible change since v1.0.0-beta.13."; `OPM_FLOW_TEST_FORCE=1 task cue:test:flow` exit 0, and `TestFlow_WebApp_OnOpmPlatform_PublishedCatalogOnCore2` passed.

Leads: the CUE version in the failure message of `requireLoadGraph` reads `(unknown version)` in a test binary, so that message does not name the running release. The fix did not cause this, and this round did not change it.

Fix-round commits: b43674f6 `test(kernel): cover the core module read for four import spellings` (`Tests-For: verify`), d3932680 `fix(kernel): read the core major from the resolved module of an import`, 5de54852 `docs(kernel): say the core read takes the module an import resolved to`.

Project rules: i2c.yaml repo.rules.commit, i2c.yaml repo.rules.release, AGENTS.md ## Text rules
Check command: `task check:commit`, exit 0

### Answers

Records of the verify pass after this round, by the owner's standing answer of 2026-12-12 on commit scopes:

- Answer: past | 62541e45b4fd1250db281105d67dfe5b5dacb957 | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T17:11Z
- Answer: past | 4dfe045a6433a962f6c8a3980675a7316fcc08ca | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T17:11Z

## Fix round

Base: main (ranges read against `origin/main`, as in the build). The verify pass after the second fix round held one finding of the code review and its docs finding.

The owner's answer, 2026-12-16, to the question "Four CUE paths are declared outside their home. Move them in this change?": "Move them in this change; merge when verify passes with no finding, without one more review".

- CUE paths declared outside their home (code review, the package doc of `opm/internal/corepath`). `opm/kernel/render_core_mismatch.go` declared four paths of its own, `#registry` and `#transformers` with `cue.ParsePath`, and `#transformers` was declared a second time beside `corepath.Transformers`. Route: Fix. `corepath` now declares `Registry` (`cue.MakePath(cue.Def("registry"))`), `RegistryEnable` and `RegistryEntryVersion` (`cue.ParsePath`, read relative to one entry). The render reads `corepath.Transformers` for the `#transformers` of an entry. The readers list of the `corepath` package doc names the new reader, and its first sentence says that only `Kernel.Render` reads the `#registry` paths, which have no accessor. No exported symbol changed, and no test changed. Commit 0ccc459d.
- The first comment of `opm/schema/paths.go` said that every other path is reached through an accessor (docs check). Route: Fix. It now says that only the `#registry` paths have no accessor and that only a failed render reads paths from Go, to name a core major mismatch. The line of `internal/corepath/` in `references/package-map.md` speaks of what a consumer reads, and it stays true. Commit 0ccc459d.
- The Render snippet of `design.md` said "after decodeRendered failed" and passed the joined error (a suggestion of the OpenSpec comparison in the first verify pass). Route: Fix, text only. The snippet shows the call of `decodeOutputs` and `executingTransforms(explainCoreMismatch(in.Platform, errs))`, and the paragraph under it speaks of the list of per-pair errors. The design named none of the four local path variables. Commit 9173ab52.

Behaviour is unchanged. The nine `TestRenderCoreMismatch_*` tests read the moved paths (an enabled and a disabled entry, the entry version, the transformers of an entry), and all passed with `-count=1`. Test lock against d9166d39: clean. Before each of the two commits, `task check:commit` exited 0 (28 items). At the end of the round: `task test` exit 0; `task check` exit 0 (golangci-lint "0 issues.", cite-lint 0 findings, 28 items passed); `task api:diff` printed "This change adds no incompatible change since v1.0.0-beta.13."; `OPM_FLOW_TEST_FORCE=1 task cue:test:flow` exit 0, and `TestFlow_WebApp_OnOpmPlatform_PublishedCatalogOnCore2` and `TestFlow_WebApp_OnOpmPlatform` passed.

Fix-round commits: 0ccc459d `refactor(kernel): declare the registry paths of the render in corepath`, 9173ab52 `docs(kernel): show the decodeOutputs call in the render snippet`.

Project rules: i2c.yaml repo.rules.commit, i2c.yaml repo.rules.release, AGENTS.md ## Text rules
Check command: `task check:commit`, exit 0

### Answers

Records of the verify pass after this round, by the owner's standing answer of 2026-12-12 on commit scopes:

- Answer: past | d9166d39620e4407e231f67657040cb55bfd3fc8 | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T17:42Z
- Answer: past | af3dc9d7ef59f7d7177e8d3ed43e1659b17bae04 | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T17:42Z

## Fix round

Base: main (ranges read against `origin/main`, as in the build). The verify pass after the third fix round held two warnings of the OpenSpec comparison.

The owner's answers, 2026-12-16. To "How do the two points get fixed?": "Fix both, one more full verify pass; merge if it has no finding, else I come back to you". To "The older regression test of the repo reads the CUE release the same way and has the same defect. Fix it too?": "Yes, in this round, with one shared helper".

- The test message never names the CUE release (the requirement "A test fails when a CUE release changes the load graph" and the scenario "The published catalog on core 2 gives the mismatch error on a core 1 platform"). The three test helpers read `debug.ReadBuildInfo().Deps`, which a `go test` binary does not record, so each message said "(unknown version)", and the guard test compared the message with the same function. Route: Test first. One shared helper, `schematest.CueRelease(t)` in `opm/internal/schematest/schematest.go`, gives the version of the `cuelang.org/go` require line of the repo's `go.mod` (read with `golang.org/x/mod/modfile`, a direct dependency already), and fails the test when it cannot find it. The coregraph guard, the kernel flow test and the toolchain canary in `opm/internal/cueregression` use it, and the three copies are gone. `requireLoadGraph` takes the release as a parameter. The guard test asserts the form `cuelang.org/go vN.N.N` in the message and the version of an independent scan of `go.mod`; the helper has its own test. The requirement and the two scenarios now say that the release is the version that the `go.mod` of the repo requires. Commits aa7a7844, 356ce1fa, b442745f.
- The live path inventory misses the new `corepath` paths (the requirement "Every path other than the exported three lives in opm/internal/corepath" and its scenario "The internal paths and their readers"). Route: Fix, spec text. The `schema-dispatch` delta modifies that requirement: the `#registry` paths have no accessor and only `Kernel.Render` reads them after a failed pair; the scenario lists `Registry`, `RegistryEnable` and `RegistryEntryVersion` and the new reader of `Transformers`. It also modifies "The paths of the retired matcher, executor and context builder stay removed": the retired paths stay removed from `opm/schema`, and only `#registry` is read from Go again, by `corepath.Registry`. "The inventory is exactly the exported and the internal paths", "Path inventory exposed as package-level vars" and the `corepath` reads of the accessors in `artifact-types` and `config-validation` stay true. To keep the modified requirement under the length limit of `--strict`, its text no longer lists the accessors; the package doc of `corepath` still lists them. Commit b442745f.

Red check by hand: with only the new assertion, the guard test failed on the old helper in its three cases (`Expect "cuelang.org/go (unknown version) changed the load graph: ..." to match "cuelang\.org/go v\d+\.\d+\.\d+ changed the load graph"`); with the stub, the guard test and the helper test failed on `panic: not implemented`. The other changed tests only call the helper (no new assertion). Not covered: the failure path of the helper, which would need a seam that the helper does not have. Test lock against aa7a7844: clean. `openspec validate refuse-catalog-core-mismatch --strict`: valid. Before each of the two commits that are not tests commits, `task check:commit` exited 0 (28 items). At the end of the round: `task test` exit 0; `task check` exit 0 (golangci-lint "0 issues.", cite-lint 0 findings, 28 items passed); `task api:diff` printed "This change adds no incompatible change since v1.0.0-beta.13."; `OPM_FLOW_TEST_FORCE=1 task cue:test:flow` exit 0, and `TestFlow_WebApp_OnOpmPlatform_PublishedCatalogOnCore2` and `TestFlow_WebApp_OnOpmPlatform` passed. `go test ./opm/internal/cueregression/ -count=1`: `TestTriggerForm_StillFails` and `TestHoistedForm_Clean` passed.

Fix-round commits: aa7a7844 `test(kernel): cover the go.mod CUE release in the load graph message` (`Tests-For: verify`), 356ce1fa `test(kernel): read the CUE release of the tests from go.mod`, b442745f `docs(openspec): list the corepath registry paths and the go.mod release`.

Project rules: i2c.yaml repo.rules.commit, i2c.yaml repo.rules.release, AGENTS.md ## Text rules
Check command: `task check:commit`, exit 0

### Answers

Records of the verify pass after this round, by the owner's standing answer of 2026-12-12 on commit scopes:

- Answer: past | c2ff03b7bec38cde07e2b01b1292283607775b96 | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T18:17Z
- Answer: past | b442745f93e2183256336438ef0864cde95d635c | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T18:17Z
- Answer: past | 7868372e381774fd843dc3ca16fe885ff9e11a55 | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-16T18:17Z
- Answer: past | fa73de74 and the commit of the section below | keep | scope openspec is not in the scopes of the repo guide, owner's standing answer of 2026-12-12 on commit scopes; no verify pass read these two commits | 2026-12-16T18:44Z

## After verify

The verify pass after the fourth fix round held two findings beside the commit scopes, both of text. It found none in code, in a test or in a spec.

The owner's answer, 2026-12-16, to "Both findings are text. How do I close them?": "I fix both texts, run the tests and the checks of the repo, and merge with no further verify pass". So that pass, with the two fixes below, is the verify of the change. The session made the fixes; no writer and no further verify pass ran.

- Docs check: the `internal/corepath/` line of `references/package-map.md` said that a consumer reaches the fields of `corepath` through the artifact accessors. The `#registry` paths have no accessor. Fix: the line names the exception, as the package doc of `corepath` and the doc of `opm/schema/paths.go` do.
- Unasked work: the toolchain test in `opm/internal/cueregression` names the release through the shared helper and fails when the helper finds none; no line of the plan asked for it. The owner asked for it on 2026-12-16 ("Yes, in this round, with one shared helper"). Fix: task 1.7 in `tasks.md` asks for the shared helper and names the three tests that use it.

Leads of that pass, not changed: `coregraph` declares the core module path that `modversion` holds; four test helpers write and acquire a platform the same way, and two tests hold the same scan of `go.mod`; the docs of `requireLoadGraph` and of its message test say "the running cuelang.org/go version" where the message names the version that `go.mod` requires; the `internal/schematest/` line of `references/package-map.md` does not name `CueRelease`; the godoc of `NewRegistryFromDirWithCoreTwoCopy` offers a copy at a new path that no platform can import. Suggestions of the OpenSpec comparison, not findings: three scenarios are checked by a read and have no test.

After the two fixes: `task test` exit 0; `task check` exit 0; `openspec validate refuse-catalog-core-mismatch --strict` valid.

Project rules: i2c.yaml repo.rules.commit, i2c.yaml repo.rules.release, AGENTS.md ## Text rules
Check command: `task check:commit`, exit 0

## After the first push

The first run of the pull request's checks was green on both required checks and red on `Cascade task (network)`: the cases of the cascade self-test that lower every core pin and run the cascade (older pins, frozen module, title and body) said that the result differs from the original tree at the module file of the spelling fixture catalog.

The cause. The self-test lowers the core pin of every tracked `cue.mod/module.cue`. The cascade moves the pins of the module folders of the Taskfile and of every tree under `testdata/render`, and no other. The fixture catalog of the second fix round stood under `opm/internal/coregraph/testdata`, so the cascade never moved its pin: after the next core release it would have stayed on the old release. No check of `task check` runs the self-test, so the build did not see it.

The fix. The fixture catalog stands under `testdata/render/registry_spellings`, a tree of its own beside the shared registry tree, and `spelling_test.go` reads it there. The cascade moves its pin with the other render trees, and the test that reads every module file under `testdata/render` holds it to the core release of the default kernel. No product code and no assertion changed. Where an earlier section or the design names the old folder, this section holds.

After the fix: `go test -count=1 ./opm/internal/coregraph/ ./opm/internal/registrytest/` passed; `task -x deps:cascade:test` with the full set exited 0, every case passed; `task test` exit 0.

Check command: `task check:commit`, exit 0
