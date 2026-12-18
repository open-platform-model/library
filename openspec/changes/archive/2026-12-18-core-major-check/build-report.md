# Build report: core-major-check

Base: main

## Slices

- S1, a failed platform build names both core majors:
  - afca8076 test(kernel): cover the core major refusal of a failed platform build
  - fc1551c6 feat(kernel): name both core majors when a platform build fails
- S2, a platform that builds on another core major is refused:
  - 7b6730ff test(kernel): cover the core major refusal of a platform that builds
  - 671e70f8 feat(kernel)!: refuse a platform on another core major at acquire
- S3, the old mismatch error is gone:
  - d7cbbca9 test(errors): pin the removal of the old core mismatch error
  - fbfc36d9 feat(errors)!: remove CatalogCoreMismatchError
- S4, the missing-core advice gives one action:
  - 5c0458c6 test(errors): cover the one-action missing-core advice
  - 4eed3741 fix(errors): give one action in the missing-core advice
- Docs: 24471f64 docs(kernel): describe the core major refusal at acquire
- Refine after the build (owner answer: Render also checks): a2001282 plan, 7ad8b060 plan gate record
- S5, Render refuses a platform on another core major:
  - 400308d1 test(kernel): cover the core major refusal at the start of Render
  - 9a36b5a5 feat(kernel): refuse a platform on another core major at the start of Render
- Spec fixes: bf8e8dd5 (Render reads the platform package for the check), 5f05b58b (Render reads the registry paths)
- Docs after S5: c305833f docs(kernel): name the Render core major check in the docs

## Assumptions

- Where is the read of a failed build tested? At the internal read `coregraph.InstanceImports`, beside the acquire seam.
- Which field makes the core 2 catalog fail to build? `misfit`, a field no core declares; the core 1 `#Catalog` already declares `provides`.
- What form does `Version` hold? The bare version (`0.3.0`), from the pin in the platform's `cue.mod/module.cue`.
- How is a lower core major tested? With a stand-in `opmodel.dev/core@v0` that has core 1's shape, served by the in-process registry, because the published core 0 cannot build on a core 1 platform.
- What if the kernel's core release cannot be resolved? A platform that builds is refused (fail closed); a failed build returns its build error unchanged.
- What if the `enable` field of an entry does not read as a bool? The entry counts.
- What if the platform value has no load graph? The check is skipped, as the old read did.
- Is the refusal wrapped? A refusal of a platform that builds is wrapped with `Kernel.AcquirePlatformFromDir: `; a refusal of a failed build is not, as acquire returns loader errors today.
- How does a test reach Render with a platform on core 2? It loads the platform package with the loader, constructs it with `platform.NewPlatformFromValue` and sets its Source by hand.
- How does a Kernel not built by `New` resolve its core? With the pin of the default loader.
- How is a module other than the platform module named in the message? `catalog module`, also for a dependency that is not a catalog.
- Where does the corepath surface test go? In the go/parser surface test of `opm/schema`, the nearest test that reads `opm/internal/corepath`.

## Bugs, fix slices and leads

- Bug fixed in S5: a Kernel not built by `New` panicked in `resolveCoreVersion` once acquire or Render ran the check (`TestRegistryClient_ZeroKernelStillRenders`); `kernelCore()` now falls back to the default loader's pin.
- No fix slice. S5 came from a refine after the build, by the owner's answer.
- Lead: `SynthesizeInstance` on a Kernel not built by `New` still panics in `resolveCoreVersion` (before this change).
- Lead: the two refusals are wrapped differently (a platform that builds gets the verb prefix, a failed build does not).
- `Platform.Source` is an exported field, so a caller can build a platform by hand and pass it to `Kernel.Render`. The docs pass found it; the owner answered that Render checks too, and S5 delivers it.

## Disputed tests

None.

## Guard tests

- `TestAcquirePlatformFromDir_FailedBuildOnOneCoreMajorKeepsItsError`: "A failed build on one core major keeps its error".
- `TestAcquirePlatformFromDir_DisabledCatalogOnAnotherCoreMajorIsNotRefused`: "A disabled catalog on another core major is not refused".
- `TestRender_MissingValueOnTheKernelsCoreMajorStaysTransformError`: "A missing value on the kernel's core major stays a transform error".
- `TestRender_AcquiredPlatformOnTheKernelsCoreMajorRenders`: "A platform on the kernel's core major renders".
- `TestRequireLoadGraph_MessageNamesTheCueReleaseAndTheAcquireRefusal`: "A CUE release that changes the load graph is noticed".
- The named-types guard in `opm/errors/surface_test.go`: "opm/errors carries no validation projections".

## Base and checkout failures

- Before the build, the commit check failed on this machine: golangci-lint was built with Go 1.26 and the local Go is 1.27.5. The session installed golangci-lint 2.15.0, the version CI pins. The check then ran as written and passed. No command ran in a changed form.

## Failed checks

- None in the build. The runner's `test_scope --tests` runs the whole `task test`, which stops at the first failing package, so each red check also ran each new test alone with `go test -run`.

## Stops

- After the build report, the build stopped for one owner question: does Render also check the core majors? The owner answered yes; the change went through a refine and a second plan gate, and the build resumed at S5.

## Breaks

- S2: six tests of the critical refusal, each broken once in `opm/kernel/acquire_core_major.go` or `opm/kernel/acquire.go`; each failed on its assertion, and each file was restored and compared with `cmp`.
- S5: two tests of the critical Render refusal, each broken once in `opm/kernel/render.go`; each failed on its assertion; files restored and compared with `cmp`.

## Owner answers in the build

- The two uncommitted edits in the tree (`i2c.yaml`, `openspec/verify.md`) stay out of every commit of the build.
- Render also checks the core majors of the platform it is given (a new slice, S5).

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: task check:commit, exit 0 at every code commit

## Numbers

| Slice | Scenarios | Tests | Seconds of its test list |
| --- | --- | --- | --- |
| S1 | 8 | 10 | 3.3 |
| S2 | 8 | 9 | 3.1 |
| S3 | 2 | 3 | 3.1 |
| S4 | 1 | 2 | 3.7 |
| S5 | 2 | 2 | 3.4 |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 151.3 |
| Whole suite and docs | 3.6 |
| Whole suite and docs | 123.3 |
| Whole suite and docs | 3.4 |

### Answers

## Fix round

Round 1, after verify pass 1 (full, a8c4a0a2..387556c1), which found 12 findings of the change.

### Findings

| Finding | Where | Route | Outcome |
| --- | --- | --- | --- |
| F7 | opm/kernel/render.go:402, Render read the platform Package for the core major check | test-first | fixed |
| F8 | opm/kernel/doc.go:60, the package doc said the check reads Package | test-first | fixed |
| F9 | docs/getting-started.md:17 restated the acquire contract | docs | fixed |
| F10 | commit bf8e8dd5, title over 72 characters | past-commit | answered |
| F11 | commit 9a36b5a5, title over 72 characters | past-commit | answered |
| F12 | eight commits with the scope openspec | past-commit | answered |
| F13 | an unknown kernel core refuses the platform | owner | answered |
| F14 | an unclear enable field counts | owner | answered |
| F15 | the message of an error with no module | owner | answered |
| F16 | a zero Kernel checks with the default core release | owner | answered |
| F17 | docs/site/embedding/embed-the-kernel.md:14 said a core 2 catalog fails at render | docs | fixed |
| F18 | opm/kernel/doc.go:59 said the verbs read only Metadata and Source | docs | fixed |

- F7 and F8: the owner chose that the platform records its core imports at construction (`Platform.CoreImports`, under the same once as the core floor), and Render reads that record, so ADR-007 holds. The spec and the design say so. Acquire now constructs the platform before the core major check.
- F13, F14, F15 and F16: the owner kept each behaviour. Each is a requirement of the delta specs now, with a test. F14 is stated for the recorded core imports, because the acquire shape gate refuses an unclear enable field before the check. F15 adds the rule that the kernel never returns the error with no module; the owner asked for research first, and kept the message after it.
- The stale Reason of the removed requirement on the mismatch as data (lead F19) is corrected in the spec edit.

### Commits

- 1cd1d412 test(platform): cover the core imports a platform records at build (spec edits, 5 red tests, 1 red Render test, 3 guards)
- f8156f12 test(errors): cover the core major error message with no module (spec edit, 1 guard)
- 6275fd6c fix(kernel): read the core imports a platform records at construction
- 14e6a0ab docs(kernel): say Render reads the core imports a platform records

Red check: 6 new tests red for the right reason (the stub panics, or the Render assertion), 4 guards green, each red under its break. Test lock: no test file changed after f8156f12. Break check of the code writer: `TestRender_ReadsTheCoreImportsRecordedAtConstruction` failed with Render reading Package again, and passed after the restore. Whole suite: exit 0 after the fix commit and after the docs commit. Check command: task check:commit, exit 0 at the fix and docs commits.

### Leads

F1 to F6 (smells, debt D1 to D6), F19 (corrected in this round), F21 (same place as F18, corrected). Outside the change: F20, the cleanup skill that openspec/verify.md names does not load.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

### Answers

- Answer: past | 9a36b5a5df7bcb2353240d1176595fd8e3658467 | keep | title over 72 characters | 2026-12-18T14:56Z
- Answer: past | bf8e8dd57c1eb0dc67d8a520ebb8ba02d4a0e20a | keep | title over 72 characters | 2026-12-18T14:56Z
- Answer: past | bbde6a873be366e7df5aabeece006eba85c1e45b | keep | scope openspec is not a package scope | 2026-12-18T14:56Z
- Answer: past | 64f8faf26174e6c948a949c9e85ce6fa103e9d01 | keep | scope openspec is not a package scope | 2026-12-18T14:56Z
- Answer: past | 8a84927d3f6e686f5fcef847070f070f3ff7c13b | keep | scope openspec is not a package scope | 2026-12-18T14:56Z
- Answer: past | a20012822a749098c607fe4cd06381303ba2ec72 | keep | scope openspec is not a package scope | 2026-12-18T14:56Z
- Answer: past | 7ad8b06005978ea677f36fdbe0edb4e7d620f8e5 | keep | scope openspec is not a package scope | 2026-12-18T14:56Z
- Answer: past | bf8e8dd57c1eb0dc67d8a520ebb8ba02d4a0e20a | keep | scope openspec is not a package scope | 2026-12-18T14:56Z
- Answer: past | 5f05b58b5d2a3a9810a83af42b20e37f0c558d53 | keep | scope openspec is not a package scope | 2026-12-18T14:56Z
- Answer: past | 387556c19c57d4be8897ad43bd74673dabf13b98 | keep | scope openspec is not a package scope | 2026-12-18T14:56Z

## Fix round

Round 2, after verify pass 2 (full, a8c4a0a2..ca31d62a), which found 26 findings of the change. Most were the same three godoc places, which five readers reported.

### Findings

| Finding | Where | Route | Outcome |
| --- | --- | --- | --- |
| F22 | opm/internal/schematest/schematest_test.go:50, fails on main too | owner | answered |
| F39 | commit ca31d62a, scope openspec | past-commit | answered |
| F40 | opm/kernel/acquire_core_major.go:57, a failed build drops the resolution error | owner | answered |
| F55 | opm/kernel/acquire_core_major.go:107, dead counts parameter | fix | fixed |
| F37, F42, F44, F53, F57 | opm/kernel/doc.go:192, Render checks the Package load graph | docs | fixed |
| F38, F43, F45, F54, F56, F58 | opm/kernel/doc.go:94, the check only reads the Package | docs | fixed |
| F41, F46, F52, F59 | opm/kernel/acquire.go:304, checked before construction | docs | fixed |
| F47 | opm/platform/contracts.go:246, decode calls without CoreImports | docs | fixed |
| F48 | opm/internal/corepath/corepath.go:64, decode calls without CoreImports | docs | fixed |
| F49 | delta schema-dispatch spec, reader of the registry paths | docs | fixed |
| F50 | live platform-artifact spec, decode calls without CoreImports | docs | fixed |

- F22: the owner kept the base failure out of this change. The test depends on the `/home` to `/var/home` symlink of the host, and it needs its own fix.
- F40: the owner kept the behaviour. It is the requirement "A failed build keeps its error when the core major cannot be read" now, with a guard test.
- F49 and F50: the session corrected the delta schema-dispatch spec and added two MODIFIED requirements to the platform-artifact delta, so a first `CoreImports` call decodes too.
- Lead F51 is fixed too: the core major mismatch page names opm/platform/contracts.go.

### Commits

- 6b0c7d4a test(kernel): cover the build error of a kernel with an unknown core (spec edits, 1 guard)
- 13052c9e refactor(kernel): drop the unused counts parameter of offCoreModules
- ad9be88a docs(kernel): say the core major check reads the recorded core imports

Red check: the one new test is a guard; it failed when the resolution error replaced the build error, and passed after the restore. Test lock: no test file changed after 6b0c7d4a. Whole suite: exit 0 after the fix commit and after the docs commit. Check command: task check:commit, exit 0 at the fix and docs commits.

### Leads

F23 (D10, gone with F55), F24 (D11), F25 (D12), F26 (D13), F51 (D14, fixed). Outside the change: F20, as in round 1.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

### Answers

- Answer: base | a8c4a0a254ec9eeb1d8a1a0aceca6a92eca2ade0 | keep | TestPrivateCacheDir_LinksSharedNamespace, EvalSymlinks gives /var/home while the cache dir is /home | 2026-12-18T16:06Z
- Answer: past | ca31d62a16ce01d572bd04a536818eb3ed29d3ed | keep | scope openspec is not a package scope | 2026-12-18T16:06Z

## Fix round

Round 3, after verify pass 3 (full, a8c4a0a2..5c71551d), which found 6 findings of the change.

### Findings

| Finding | Where | Route | Outcome |
| --- | --- | --- | --- |
| F72 | commit 5c71551d, scope openspec | past-commit | answered |
| F73 | live single-build-render decode requirements, through the delta | docs | fixed |
| F75 | opm/platform/contracts.go:286, a registry that cannot be walked records no catalog | test-first | fixed |
| F76 | openspec/specs/single-build-render/spec.md:668, decode calls without CoreImports | docs | fixed |
| F77 | openspec/specs/schema-dispatch/spec.md:370, the removed reason for reading #registry | docs | fixed |
| F78 | commits fbfc36d9 and 671e70f8, no BREAKING CHANGE footer | past-commit | answered |

- F75: the owner chose to fail closed. When `#registry` cannot be walked as fields, `CoreImports` gives every module of the load graph, as the failed-build check counts them. The requirement "A registry that cannot be walked counts every module of the load graph" holds it.
- F73 and F76: two MODIFIED requirements in the single-build-render delta name `CoreImports()` as a first decoding call. F77: a MODIFIED requirement in the schema-dispatch delta names the recording of the core imports as the reader of `#registry`.
- F78: the repo puts the breaking footer in the squash footer of the pull request body (`repo.rules.release.breaking_footer`), so Ship writes the migration note there.

### Commits

- b106c586 test(platform): cover the core imports of an unwalkable registry (spec edits, 1 red test)
- fb68f365 fix(platform): count every module when the registry cannot be walked

Red check: the new test failed on its assertion (no entry for the catalog). Test lock: no test file changed after b106c586. Break check of the code writer: the test failed with the fallback removed, and passed after the restore. Whole suite: exit 0 after the fix commit. Check command: task check:commit, exit 0 at the fix commit.

### Leads

F24 (D11), F25 (D12), F26 (D13), F60 (D15), F79 (D16). Outside the change: F20, as in rounds 1 and 2.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

### Answers

- Answer: past | 5c71551d3cfe4e640cb75c85902482ad384c082f | keep | scope openspec is not a package scope | 2026-12-18T17:07Z
- Answer: past | fbfc36d9da99f18edcee2274dee638c6dfcefe24 | keep | no BREAKING CHANGE footer, the footer goes in the squash footer of the pull request | 2026-12-18T17:07Z
- Answer: past | 671e70f8b4dc7757ac4683b84cf928d78d4b8da1 | keep | no BREAKING CHANGE footer, the footer goes in the squash footer of the pull request | 2026-12-18T17:07Z

## Fix round

Round 4, after verify pass 4 (full, a8c4a0a2..d92a6fcc). Three rounds had run, so the open findings went to the owner, who answered Fix it for each.

### Findings

| Finding | Where | Route | Outcome |
| --- | --- | --- | --- |
| F81, F101 | opm/kernel/acquire_core_major.go:75, restated which modules count | docs | fixed |
| F82, F102 | opm/platform/platform.go:27, the core imports of enabled catalogs only | docs | fixed |
| F83, F103 | opm/internal/corepath/corepath.go:34, the record covers the enabled entries | docs | fixed |
| F104 | GLOSSARY.md:128, every module counts only on a failed build | docs | fixed |
| F105 | docs/site/diagnostics/core-major-mismatch.md:8, the same counting rule | docs | fixed |
| F106 | no test with CoreImports as the first call on a struct literal | test-first | fixed |

- The kernel and corepath docs now point to `Platform.CoreImports` for which modules count, so the contract has one home. The `Kernel.Render` godoc got the same fix. The glossary and the diagnostics page name the case of a hand-built platform whose `#registry` cannot be walked.
- F106 is a guard test: the code already shares one once across the three calls. It failed under two breaks (a decode on each call, and a read that skips the once) and passed after each restore.

### Commits

- 135bdee6 test(platform): cover CoreImports as the first call on a struct literal (1 guard)
- 360e9279 docs(platform): point the core major docs at the CoreImports contract

Whole suite: exit 0 after the docs commit. Check command: task check:commit, exit 0 at the docs commit.

### Leads

F80 (D17) is new in pass 4; F24, F25, F26, F60 and F79 stay in the debt log.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

## Fix round

Round 5, after verify pass 5 (full, a8c4a0a2..467fc12b). The owner answered Fix it for each open finding, with a sweep of the whole repo for each copy.

### Findings

| Finding | Where | Route | Outcome |
| --- | --- | --- | --- |
| F122 | opm/kernel/acquire.go:305, a copy of the counting rule | docs | fixed |
| F123 | opm/kernel/doc.go:189, a copy of the counting rule | docs | fixed |
| F124, F127 | adr/007-shares-nothing-verbs.md:5, no amendment for CoreImports | docs | fixed |
| F126 | opm/internal/corepath/corepath.go:6, only the constructor reads the registry paths | docs | fixed |

- Every copy of the counting rule outside `Platform.CoreImports` and `counted` now points to `CoreImports`. A grep for the rule and for a first-call list without `CoreImports` finds no copy left outside the contract homes and the older dated amendments of ADR-007.
- ADR-007 has a new amendment dated 2026-12-18: the platform records its core imports as a third fact, Render reads that record and still reads no Package, and a struct literal decodes on its first CoreFloor, Contracts or CoreImports call.
- The sentence on who reads the registry paths now names the platform, at construction or at the first decode, in corepath, opm/schema/paths.go, references/package-map.md, opm/platform/doc.go and the schema-dispatch delta spec.

### Commits

- 979b1079 docs(kernel): point every copy of the core import rule at CoreImports (spec edit included)

Whole suite: exit 0 after the docs commit. Check command: task check:commit, exit 0 at the docs commit.

### Leads

F107 (D18) is new in pass 5; F24, F25, F26, F60, F79 and F80 stay in the debt log.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

## Fix round

Round 6, after verify pass 6 (full, a8c4a0a2..15e1ab9a). The owner answered Fix it for the one open finding.

### Findings

| Finding | Where | Route | Outcome |
| --- | --- | --- | --- |
| F146, F150 | opm/internal/corepath/corepath.go:32 and :103, only the constructor reads the registry paths | docs | fixed |

- The reader list entry and the `RegistryEnable` doc now name the platform as the reader, when it records its core imports. The `Registry` doc no longer repeats itself. The lines on `Contracts` and `ContractsProvidedBy` predate the change and keep their wording.

### Commits

- 1847fd6e docs(kernel): name the platform as the reader of the registry enable path

Whole suite: exit 0 after the docs commit. Check command: task check:commit, exit 0 at the docs commit.

### Answers

- Answer: past | 1847fd6eb57025004023342fd4356c1e61f687da | keep | title over 72 characters | 2026-12-18T17:51Z

### Leads

F130 (D19) and F145 (D20) are new in pass 6; F24, F25, F26, F60, F79, F80 and F107 stay in the debt log.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

## Fix round

Round 7, after verify pass 7 (scoped, 15e1ab9a..7438e7df). The owner answered to fix the finding and to trim the comment of the lead beside it.

### Findings

| Finding | Where | Route | Outcome |
| --- | --- | --- | --- |
| F154 | openspec/changes/core-major-check/specs/schema-dispatch/spec.md:21, the registry read only at construction | docs | fixed |
| F170 | opm/internal/corepath/corepath.go:103, the RegistryEnable doc restates the reader rule (lead, D21) | docs | fixed |

- The delta requirement says the registry path is read when a platform records its core imports, with no time named; the reader scenario of the same file names both times.
- The `RegistryEnable` doc now points at `Registry` and restates no reader rule. Debt entry D21 is closed as fixed.

### Commits

- f9e0ade3 docs(kernel): drop the construction-only reader of the registry path (spec edit included)

Whole suite: exit 0 after the commit. Check command: task check:commit, exit 0 at the commit.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
