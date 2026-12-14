# Design

## Context

See `proposal.md` for the reason. This section holds the state of the code today.

`Kernel.ValidateConfigDetailed` is the one public door to layered validation. It compiles each source in the context of the schema, unifies the sources in stack order, reports each field that a closed schema does not allow, and checks the merged value for concreteness. It returns the merged value and an error. For no values (no source, a source with no bytes, a schema that does not exist) it returns the zero value and no error.

The method passes the result of the unexported `validateSources` on. That function calls `validateCompiled`, which calls `validateValues`. The acquire and synthesis verbs call `validateCompiled` and `validateValues` at four places for their own check of the values, and drop the value at each one.

Who reads the returned value:

| Reader | Call sites | Reads the value |
| --- | --- | --- |
| Production code of the library | none | no |
| Tests of `opm/kernel` | 36 calls of the method in 7 files, and 10 calls of `validateSources` in `validate_internal_test.go` | 16 calls of the method and 3 of `validateSources` keep it; 7 of them read a field of it |
| The cli, production code | 2 | no, both drop it |
| The cli, tests | 4 | 2 read one field |
| The controller | none | no |

## Goals / Non-Goals

**Goals:**

- The method MUST return `error` and no other result.
- Each value that the method refuses today MUST still be refused, with the same error.
- A test MUST fail when the method has another number or type of results.
- Each fact that a test of the library proves through the returned value today MUST still be proven.

**Non-Goals:**

- The type of the schema argument. It stays a `cue.Value`: the owner decided that the artifact values stay CUE values at 1.0.0.
- A new function that hands the merged values back. No consumer needs one, and `Instance.Values()` holds them after a build.
- A new name for the method.
- The validation that the acquire and synthesis verbs run inside their builds. They lose a result that they never read, and nothing else.
- The change in the cli. It is a pull request of the cli.

## Research & Decisions

The decisions stand in `decisions.md`. This section holds what the research found.

### Who reads the result

**Context**: The size of the break depends on who reads the merged value.
**Explored**: Every call of the method in the library, the cli, the controller and the portal, each at its `main`: `evidence/01-readers-of-the-result/README.md`.
**Finding**: No production code reads the value. The cli drops it at both call sites. The controller has no call: it removed its check before synthesis, and a comment in `opm/kernel/required_config_test.go` still says that it makes the check. Tests read a field of the value at 7 places in the library and at 2 in the cli.
**Decision**: The method returns only an error. A consumer that wants the merged values reads `Instance.Values()` of the instance that it builds, and no new function is added. The stale test comment about the controller is corrected in this change.
**Rationale**: No production code reads the value, so removing it breaks no reader, and after 1.0.0 the removal would need a new major. The instance already holds the merged values, and a new public symbol waits until a consumer needs it.

### How a test proves a fact without the value

**Context**: Seven tests of the library read a field of the merged value to show that sources were merged, that a top-level `values:` field was unwrapped, that the loaded bytes were the compiled bytes, or that an import resolved through the registry. Without the value they need another proof.
**Explored**: A probe that runs each form of proof against the method as it is today: `evidence/01-readers-of-the-result/probe_test.go.txt`, with its result in the `README.md` beside it.
**Finding**: Three forms work. A schema field with a type and no value shows that a source set the field, because the check for concreteness passes only then. An expected value passed as one more source shows the exact value: an equal value unifies, and another value is refused as a conflict. A closed schema of the inner fields shows the unwrap. One form does not work: a schema that pins the value itself is concrete already, so it passes when a source is missing.
**Decision**: The tests prove each fact through the method itself: a typed schema field shows that a source set it, an expected value passed as one more source shows the exact value, and a closed schema of the inner fields shows the unwrap. No test pins the value in the schema.
**Rationale**: These three forms ran against the method and worked, and the pinned form passes when a source is missing, so it proves nothing.

### What the API diff shows

**Context**: The change must break one signature and nothing else.
**Explored**: `.tasks/api-diff.sh`. It compares the branch with the nearest release tag that the base commit reaches.
**Finding**: The tag `v1.0.0-beta.12` stands on the base commit of this branch, so `task api:diff` lists only what this change alters. The tag is a prerelease, so the task warns and passes.
**Decision**: The change breaks the one signature of `ValidateConfigDetailed` and nothing else, and the pull request is a `feat(kernel)!` with a `BREAKING CHANGE` footer that is the migration note. `task api:diff` is the check that nothing else moved.
**Rationale**: The tag stands on the base commit, so the diff lists only what this change alters. A diff with one entry shows that the break is as small as the owner asked.

## Decisions

The decisions stand in `decisions.md`.

## The form in files

### The method

```go
// before
func (k *Kernel) ValidateConfigDetailed(schema cue.Value, sources []Source) (cue.Value, error)

// after
func (k *Kernel) ValidateConfigDetailed(schema cue.Value, sources []Source) error
```

The doc comment of the method loses its sentence on the returned value and its words `(zero, nil)`. It says that the method returns nil when the values satisfy the schema, and nil for no values.

### The functions behind it

`validateSources`, `validateCompiled` and `validateValues` in `opm/kernel/validate.go` return `error`. Each early return for no values becomes `return nil`. `validateValues` still builds the unified value, because it validates it.

The callers follow:

```go
// opm/kernel/acquire.go and opm/kernel/synth.go, four places
if err := validateCompiled(configSchema, compiled, false); err != nil {
```

### The tests

- A new test in `opm/kernel/kernel_test.go`, beside the test of the exported surface, reads the type of the method with `reflect`: one result, of type `error`.
- Each call in a test drops the first result.
- A test that checked only that the value exists keeps its check of the error.
- A test that read a field of the value proves the fact in one of the three forms of the research above. It MUST NOT prove that a source set a field with a schema that pins the value of that field.
- The two tests for no values check that the error is nil.
- The tests inside the package (`validate_internal_test.go`) follow the functions behind the method in the same way.
- No test-only door is added to `export_test.go`.

### The breaking note

The merger passes this text as the squash message. It holds no `@`.

```text
BREAKING CHANGE: Kernel.ValidateConfigDetailed returns only an error and no longer returns the merged CUE value. At each call, remove the first result: write err := k.ValidateConfigDetailed(schema, sources). The values that the method refuses and its errors are unchanged, and a call with no values still returns nil. A caller that needs the merged values reads Instance.Values() of the instance that it builds.
```

### What follows in the frontends

- The cli: its hand-made pull request for the new render output pins the release of this change, 1.0.0-beta.13, and removes the first result at two call sites and in four tests. Two of those tests read a field of the value and take one of the three forms of proof.
- The controller: no edit. Its hand-made pull request for the render output may pin 1.0.0-beta.12 or 1.0.0-beta.13.
- The bot pull requests for the library pin in both frontends move to 1.0.0-beta.13 when it is released. Each stays red until the hand-made pull request of its repo merges.

## Risks / Trade-offs

- **An embedder outside the two frontends reads the merged value.** No search can show such a reader. It must build an instance and read `Instance.Values()`. The breaking note says so.
- **A rewritten test proves less than before.** A test that pins the value in the schema passes with a missing source. The plan names the trap, the tasks name the form for each test, and verify reads each rewritten test against the scenario that it covers.
- **The cli does not compile against this release.** That is the same state as after the change on the render output, and the cli moves once for both.
- **One more beta.** The change releases 1.0.0-beta.13 for one signature. After 1.0.0 the same edit is a new major.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Validation entry | `Kernel.ValidateConfigDetailed` with schemas and sources built in the test, a read of the method's type with `reflect`, and the tests inside the package for the mode without concreteness | A second result, a value that is refused or accepted differently, a lost origin in a position, a lost marker on a validation failure, a `values:` field that is not unwrapped, sources that are not merged, an import that does not resolve through the kernel's registry | That the cli compiles against the new signature: the `consumer-build` job of the pull request shows it, and it fails by design until the cli moves | The in-process registry for the two tests of imports. Core and the catalog for the flow test: the real registry, through the shared module cache |
| Records and docs | Not proven by a test | A broken docs build (`task docs:bundle:check`) and a wrong citation (`task cite-lint`), both in `task check` | The words of the docs: the repo has no test that reads them. Verify reads the docs list | None |

## Interface sheet

Settled at Program design.

### Validation entry

- Names: `Kernel.ValidateConfigDetailed`, `kernel.Source`, `Kernel.LoadSourceFromFile`, `Kernel.LoadSourceFromBytes`, and `ConfigValidationError` of `opm/errors`.
- A caller must know: the method takes the schema and the sources in stack order, and returns one result, an `error`. A nil error means that the merged sources satisfy the schema and are concrete. No sources, a source with no bytes and a schema that does not exist give nil with no validation. The method returns no CUE value: a caller that needs the merged values reads `Instance.Values()` of an instance that it builds.
- Errors: values that do not satisfy the schema (a field that the schema does not allow, a type or constraint violation, a field left without a concrete value) give an error in which `errors.As` finds a `*ConfigValidationError`, and each position of a field that a source sets names the origin of that source. A source that does not compile or load gives the raw error, with no marker.
- Hidden: the functions behind the method, the mode without concreteness, and the merged value.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

- An embedder must learn where the merged values are when the check no longer returns them. The godoc of `Kernel.ValidateConfigDetailed` holds that contract; `docs/getting-started.md` points to it in its part on validation and does not restate it.

### Changed

- The call of the method has one result. Search for `ValidateConfigDetailed(`, `userValues`, `Returns the merged`, `(zero, nil)` and `a validated value`. It stands in the doc comments of `opm/kernel/validate.go`, the doc comment of `Kernel` in `opm/kernel/kernel.go`, the example of `docs/getting-started.md`, and the plan of step 3 in `docs/site/embedding/embed-the-kernel.md`.

### Retired

- The result name `userValues` in the example of `docs/getting-started.md`.

The records of the past keep the old signature: `CHANGELOG.md` and the archived changes.

### Removed

none

## Slices

### S1: ValidateConfigDetailed returns only an error

Delivers: ValidateConfigDetailed signature and behavior; The method returns one result; No single-value or partial variant is exported; Empty inputs short-circuit to success; Errors carry source positions when filename was set at compile time; ValidateConfigDetailed is a kernel method; ValidateConfig is a kernel method; ValidateConfigPartial is a kernel method; ProcessModuleInstance is a kernel method; A held value keeps its operation's runtime alive
Seam: Validation entry; Records and docs
May affect: opm/kernel/validate_test.go; opm/kernel/validate_internal_test.go; opm/kernel/kernel_test.go; opm/kernel/source_loader_test.go; opm/kernel/source_registry_test.go; opm/kernel/registry_client_test.go; opm/kernel/required_config_test.go; opm/kernel/flow_integration_test.go
Depends on: none
Done when: `task check` passes, `task api:diff` lists the signature of `Kernel.ValidateConfigDetailed` as its one incompatible change, and no file under `opm/` or `docs/` shows a call of the method with two results.
Evidence: `evidence/01-readers-of-the-result/README.md` (who reads the result, and the three forms of proof for a test); `evidence/01-readers-of-the-result/probe_test.go.txt` (the probe of the three forms and of the trap)
