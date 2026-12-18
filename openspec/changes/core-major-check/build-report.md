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
