# Proposal

## Why

`Kernel.ValidateConfigDetailed` returns two results: the merged CUE value and an error. No frontend reads the value. The cli calls the method at two places and drops the value at both, and the controller does not call the method. The library's change on the render output listed this signature among the CUE values of the public API, and the owner decided to drop the result in a small breaking change of its own before 1.0.0. The tools are on the road to 1.0.0 (tracker open-platform-model/.github#38). After 1.0.0 the signature can change only in a new major.

## What Changes

- **BREAKING**: `Kernel.ValidateConfigDetailed(schema cue.Value, sources []Source)` returns `error` in place of `(cue.Value, error)`. The merged value is no longer returned.
- Which values the method refuses, and with which error, does not change: a `*ConfigValidationError` for values that do not satisfy the schema, the raw error for a source that does not compile or load, and nil for no values.
- The method keeps its name. The schema argument stays a `cue.Value`: the owner decided that the artifact values stay CUE values at 1.0.0.
- The three unexported functions behind the method return only an error too. The acquire and synthesis verbs call two of them and drop the value at every call today.
- The tests of `opm/kernel` that read a field of the returned value prove the same fact through the schema, the sources and the error.
- The doc comments of the kernel package, the guide `docs/getting-started.md` and the plan of the site page on embedding show the call with one result.
- A comment in `opm/kernel/required_config_test.go` says that the controller calls this method before synthesis. The controller removed that call. The comment is corrected.

No function is added. A consumer that needs the merged values reads `Instance.Values()` of the instance that it builds.

## User stories

- As a maintainer of the cli, I want one note that says what to change at each call, so that I move to this release in the same pull request as the render output.
- As an embedder, I want a validation call that hands me nothing to hold, so that a check of values keeps no CUE value in my program.
- As a maintainer of this repo, I want a test that fails when the method returns a second result, so that the signature stays as decided after 1.0.0.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `config-validation`: the one validation method returns only an error; a scenario states that it has one result; no values give a nil error.
- `kernel-runtime`: the method returns no CUE value; a validated value is no longer among the values that keep a runtime alive.

## Impact

**SemVer: breaking, on the beta line.** The title is `feat(kernel)!: return only an error from ValidateConfigDetailed`, and the change releases as the next beta of the library, 1.0.0-beta.13. The module path stays.

**Public surface in `opm/`:** `opm/kernel`, one signature. No other package changes its surface, and no symbol is added or removed.

**What a consumer must change:** remove the first result at each call.

- The cli, two call sites: `internal/cmd/module/vet.go` and `internal/workflow/render/module.go`. Each drops the value today, so the edit removes one blank identifier. Four call sites in its tests change too, and two of them read a field of the value and must prove the fact another way: `internal/workflow/render/module_test.go` and `internal/workflow/render/render_test.go`.
- The controller: nothing. It does not call the method.
- The portal: nothing.

The cli takes this break in the hand-made pull request that moves it to the new render output, so that it meets both breaks at once. Until then the cli stays on library 1.0.0-beta.11, and its bot pull request for the library pin stays red. The `consumer-build` job of this repo for the cli fails by design; it is not a required check. The lookup is in `evidence/01-readers-of-the-result/README.md`.

**What does not change:** the values that are refused, the text and the positions of each error, the marker type, and the validation that the acquire and synthesis verbs run inside their builds.

**Complexity (Principle VII):** the public surface loses one result. No code is added outside the tests.

## Enhancement

None.
