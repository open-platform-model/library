# Build report: validate-config-returns-error

Base: origin/main

The local `main` of this clone stands behind the remote (`18a2700e`); the remote's `main` is `6e9dfcc3`, the base commit of the branch. The build compared against `origin/main`.

Autonomy: `run`, from `global.autonomy` in the workspace file `/var/home/emil/dev/open-platform-model/i2c.yaml`.

The plan gate was already recorded (`5e203e28`). The owner approved the plan on 2026-12-14 with no comments.

## Slices

### S1: ValidateConfigDetailed returns only an error

- Tests commit: `801d4860` test(kernel): cover the one-result ValidateConfigDetailed (trailer `Tests-For: S1`)
- Code commit: `540b3256` feat(kernel)!: return only an error from ValidateConfigDetailed

The tests commit holds a compile-only stub in `opm/kernel/validate.go`: `ValidateConfigDetailed` and `validateSources` with the one-result signatures, each returning `errors.New("not implemented")`. Go builds a test package only as a whole, so no test of `opm/kernel` compiles against the new call without it.

Checks:

- Red check, by hand: on the stub, 33 tests of `opm/kernel` fail, every other package passes. The new tests `ZeroSchemaIsNoOp` and `PositionsNameTheSource` fail on their assertions (`not implemented` received; `*errors.ConfigValidationError` not in the chain).
- Test lock (f), against `801d4860`: no test file differs.
- `task test`: exit 0, 23 packages ok.
- `task check`: exit 0 (fmt, vet, lint, test, `opm-docs check: library OK (23 pages)`, cascade wiring ok, `workflows-scan-test: all cases passed`, workflows scan clean, `enh cite-lint: 302 files checked, 1057 skipped, 0 findings`, api-diff tests ok, 28 openspec items passed).
- `OPM_FLOW_TEST_FORCE=1 task cue:test:flow`: exit 0, `TestFlow_WebApp_OnOpmPlatform` passes.
- A search of `opm/` and `docs/` for a call of the method with two results, and for `userValues`, `(zero, nil)`, `Returns the merged`, `a validated value` and `the controller checks one values source`: no hit.
- `go doc ./opm/kernel Kernel.ValidateConfigDetailed`: `func (k *Kernel) ValidateConfigDetailed(schema cue.Value, sources []Source) error`.
- `task api:diff` (exit 0):

```text
## API diff against v1.0.0-beta.12

mode: warn (v1.0.0-beta.12 is a prerelease: incompatible changes warn and pass)

Incompatible changes in this change (1):

- ./opm/kernel.(*Kernel).ValidateConfigDetailed: changed from func(cuelang.org/go/cue.Value, []Source) (cuelang.org/go/cue.Value, error) to func(cuelang.org/go/cue.Value, []Source) error

A breaking change needs a `feat!` commit with a `BREAKING CHANGE:` footer that is its migration note (ADR-010).
```

### The seven trials of task 1.3

Each test that read a field of the merged value before the change now proves its fact through the method. For each one, the session put another value in its source for one run, after the code commit's code was in the tree, and restored the file from `801d4860` afterwards. Each test refused the other value:

1. `TestKernel_ValidateConfigDetailed_TwoSourceUnifySuccess`, `replicas: 1` to `2`: `validate_test.go:107`, `replicas: conflicting values 1 and 2`.
2. `TestKernel_ValidateConfigDetailed_HappyPath`, `name: "demo"` to `"other"`: `kernel_test.go:129`, `name: conflicting values "demo" and "other"`.
3. `TestKernel_LoadSourceFromFile_AutoUnwrapsValuesField`, inner `replicas: 3` to `4`: `source_loader_test.go:128`, `replicas: conflicting values 3 and 4`.
4. `TestKernel_LoadSourceFromFile_PassesThroughWithoutValuesField`, `name: "flat"` to `"flatter"`: `source_loader_test.go:153`, `name: conflicting values "flat" and "flatter"`.
5. `TestKernel_LoadSourceFromFile_CompilesCarriedBytes`, loaded `replicas: 3` to `4`: `source_loader_test.go:203`, `replicas: conflicting values 3 and 4`.
6. `TestRegistryClient_FileBackedValuesResolveThroughTheClient`, fixture `sentinel: "from-registry"` to `"from-elsewhere"`: `registry_client_test.go:217`, `sentinel: invalid value "from-elsewhere" (out of bound =~"^from-registry$")`.
7. `TestKernel_LoadSourceFromFile_ImportsResolveThroughKernelRegistry/ValidateConfigDetailed`, the same fixture change: `source_registry_test.go:104`, the same message.

No test proves that a source set a field with a schema that pins the value of that field: presence is shown by a typed field with no value, the exact value by the expected value as one more source or by a constraint that one value satisfies, and the unwrap by a closed schema of the inner fields.

## Guard tests

- `TestKernel_NoValidationVariantExported` (new) guards "No single-value or partial variant is exported". Break check by the session: a temporary untracked file that declared `type ValidateOption int` in `opm/kernel` made it fail at `kernel_test.go:188`; the file was removed.
- `TestKernel_ExportedSurface` (unchanged) guards "ValidateConfig is a kernel method", "ValidateConfigPartial is a kernel method" and "ProcessModuleInstance is a kernel method". Break check by the session: a temporary method `ValidateConfigPartial` on `*Kernel` made it fail at `kernel_test.go:414`; the file was removed.
- `TestPackage_HeldValueStaysUsable` (unchanged) guards the first part of "A held value keeps its operation's runtime alive".
- `TestKernel_ValidateConfigDetailed_ReturnsOnlyAnError` (new, reflect: one result of type `error`, no option argument) passes on the stub, because the stub carries the new signature. It is the wiring of the stub, not a guard, and it covers "The method returns one result" and the "returns no CUE value" and "holds no value" parts of the kernel-runtime scenarios.
- Changed tests that check only that an error is returned (`SchemaErrorReturnsCueError`, `FieldNotAllowed`, `MissingRequiredFieldFails`, `CompileFailureIsNotMarked`, `PartialTypeErrorStillSurfaces`, and the `validateFails: true` rows of `RequiredConfigMatchesValidateConfigDetailed`) pass on the stub. They keep their old expectations, because task 1.2 says that no error expectation changes.

## Assumptions of the writers

- Test writer: how do the two registry tests prove the exact value with one call, so that the client's operation count stays 1? With the constraint `{ sentinel: =~"^from-registry$" }`, which shows both that the source set the field and its exact value.
- Test writer: how are "a source set it" and "the value is exactly this" kept apart? Two calls per test: the source alone against typed fields, then the source plus the expected value.
- Test writer: how does the unwrap test show that the outer `values:` field is gone? A closed schema of the inner fields, `close({ replicas: int, name: string })`.
- Test writer: what are "the exported identifiers of opm/kernel"? The top-level declarations of the non-test `.go` files, read with `go/parser`.
- Test writer: how many errors does a failed two-branch disjunction give? One per branch; the summary error is told apart by the text "empty disjunction".
- Test writer: may a test be renamed? `EmptySourcesReturnsZeroNil` became `EmptySourcesReturnsNil`, because the old name names the removed result.
- Test writer, points too vague to test: "documented as no values supplied" (doc text), the two "may carry no position" permissions, and "positions contributed by the schema carry the schema's own filenames" (the test schemas have no filename).
- Code writer: which texts name a returned value? Only the `Kernel` doc comment in `kernel.go` and the validation paragraph of `doc.go`, beside `validate.go`; `opm/helper/doc.go` and `acquire.go` only name the method.
- Code writer: does the site page need a note on `Instance.Values()`? No: the task asks the page only to show the one-result call; the guide carries the note.
- Code writer: the breaking note in `design.md` is still complete and true. Nothing to add.
- Docs writer: are the live specs under `openspec/specs/` docs of this pass? No: the archive applies the delta specs of the change, which correct the two stale lines of `openspec/specs/kernel-runtime/spec.md`.
- Docs writer: is ADR-015 now false where it says that the method "returned a bare CUE error tree"? No: the sentence describes the state before that ADR's decision.

## Decisions of the session

- Base is `origin/main`, because the local `main` stands behind the remote.
- The code writer's report did not give a place for tasks 1.1 to 1.5. The test writer's report gives the place of each (the tests commit `801d4860`), and the session checked them in the tree; no further code writer was started for it.
- The session repeated the seven trials of task 1.3 itself after the code, because on the stub every test fails first on "not implemented". The test writer had run them against a temporary one-result adapter with the logic of the base commit.
- The session ran the break checks of the two guard tests itself, with a temporary untracked file.
- `task check` needs the pinned workflow scanner on `PATH`: the session installed zizmor 1.33.1 with `task workflows:scan:install` into its scratch folder and put it first on `PATH`. golangci-lint 2.11.4 and `GOTOOLCHAIN=go1.26.10` came from the machine's env script.

## Bugs, fix slices, leads

- Bugs fixed: none. Bugs left: none. Fix slices: none. Disputed tests: none.
- Lead: the `consumer-build` job of the pull request fails for the cli by design until the cli moves to this release.

## Failed checks, stops

- No check failed. No base failure and no checkout failure. No stop.

## Project rules and check command

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `task check:commit`, exit 0 at the code commit (28 passed, 0 failed)

## Docs

No doc changed in the docs pass: the docs writer found no doc that the change made false or incomplete beyond those the code commit corrected (`docs/getting-started.md`, `docs/site/embedding/embed-the-kernel.md`, the doc comments of `opm/kernel`).

### Answers

None.
