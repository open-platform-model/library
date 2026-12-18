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

## Assumptions

- Where is the read of a failed build tested? At the internal read `coregraph.InstanceImports`, beside the acquire seam.
- Which field makes the core 2 catalog fail to build? `misfit`, a field no core declares; the core 1 `#Catalog` already declares `provides`.
- What form does `Version` hold? The bare version (`0.3.0`), from the pin in the platform's `cue.mod/module.cue`.
- How is a lower core major tested? With a stand-in `opmodel.dev/core@v0` that has core 1's shape, served by the in-process registry, because the published core 0 cannot build on a core 1 platform.
- What if the kernel's core release cannot be resolved? A platform that builds is refused (fail closed); a failed build returns its build error unchanged.
- What if the `enable` field of an entry does not read as a bool? The entry counts.
- What if the platform value has no load graph? The check is skipped, as the old read did.
- Is the refusal wrapped? A refusal of a platform that builds is wrapped with `Kernel.AcquirePlatformFromDir: `; a refusal of a failed build is not, as acquire returns loader errors today.
- How is a module other than the platform module named in the message? `catalog module`, also for a dependency that is not a catalog.
- Where does the corepath surface test go? In the go/parser surface test of `opm/schema`, the nearest test that reads `opm/internal/corepath`.

## Bugs, fix slices and leads

- No bug fixed and no fix slice.
- Lead: the two refusals are wrapped differently (a platform that builds gets the verb prefix, a failed build does not).
- Lead: `Platform.Source` is an exported field, so a caller can build a platform by hand and pass it to `Kernel.Render` without `AcquirePlatformFromDir`. The docs pass rewrote three sentences that said no platform on another core major can reach the render. The spec delta of single-build-render says acquire is the only way to obtain a platform with a source, which holds only for callers that follow the `RenderInput` doc.

## Disputed tests

None.

## Guard tests

- `TestAcquirePlatformFromDir_FailedBuildOnOneCoreMajorKeepsItsError`: "A failed build on one core major keeps its error".
- `TestAcquirePlatformFromDir_DisabledCatalogOnAnotherCoreMajorIsNotRefused`: "A disabled catalog on another core major is not refused".
- `TestRender_MissingValueOnTheKernelsCoreMajorStaysTransformError`: "A missing value on the kernel's core major stays a transform error".
- `TestRequireLoadGraph_MessageNamesTheCueReleaseAndTheAcquireRefusal`: "A CUE release that changes the load graph is noticed".
- The named-types guard in `opm/errors/surface_test.go`: "opm/errors carries no validation projections".

## Base and checkout failures

- Before the build, the commit check failed on this machine: golangci-lint was built with Go 1.26 and the local Go is 1.27.5. The session installed golangci-lint 2.15.0, the version CI pins. The check then ran as written and passed. No command ran in a changed form.

## Failed checks

- None in the build. The runner's `test_scope --tests` runs the whole `task test`, which stops at the first failing package, so each red check also ran each new test alone with `go test -run`.

## Stops

None.

## Breaks

- S2: six tests of the critical refusal, each broken once in `opm/kernel/acquire_core_major.go` or `opm/kernel/acquire.go`; each failed on its assertion, and each file was restored and compared with `cmp`.

## Owner answers in the build

- The two uncommitted edits in the tree (`i2c.yaml`, `openspec/verify.md`) stay out of every commit of the build.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: task check:commit, exit 0 at every code commit

## Numbers

| Slice | Scenarios | Tests | Seconds of its test list |
| --- | --- | --- | --- |
| S1 | 8 | 10 | 3.3 |
| S2 | 8 | 9 | 3.1 |
| S3 | 2 | 3 | 3.1 |
| S4 | 1 | 2 | 3.7 |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 151.3 |
| Whole suite and docs | 3.6 |
| Whole suite and docs | 123.3 |

### Answers
