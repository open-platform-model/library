# Build report

Base: main

The ranges of this build are read against `origin/main` (commit `c642d9ce`), because the local `main` stands behind it. Both name the default branch.

## Slices

### S1: Render returns JSON and the tier reads it

- Tests commit: `bc44878e` test(kernel): cover each rendered object as json and its export
- Code commit: `81452f23` feat(kernel)!: return each rendered object as json bytes

The tests commit holds two compile-only stubs: the field `JSON []byte` on `kernel.Compiled` beside the old `Value`, and `object.Export(compiled []*kernel.Compiled)` with a body that panics "not implemented", with the new fields `Component` and `Transformer` on `ExportError`. The code commit replaces both.

Red check: every new or rewritten test failed for the right reason (an assertion on the empty `Compiled.JSON`, the "not implemented" panic of the `Export` stub, or the old `Duplicates` reading an empty CUE value), and no test failed on a build error.

Task 1.7, the lint trial: a throwaway non-test file under `opm/k8s/object/` that imported `cuelang.org/go/cue` made `task lint` fail with this line, and the file was removed:

```text
opm/k8s/object/trial_cue_import.go:3:8: import 'cuelang.org/go/cue' is not allowed from list 'k8s-tier-allow-list' (depguard)
```

Task 1.8: `task check` exits 0. `task api:diff` prints:

```text
## API diff against v1.0.0-beta.11

mode: warn (v1.0.0-beta.11 is a prerelease: incompatible changes warn and pass)

Incompatible changes in this change (11):

- ./opm/k8s/object.Export: changed from func([]*Resource) ([]Exported, error) to func([]*github.com/open-platform-model/library/opm/kernel.Compiled) ([]Exported, error)
- ./opm/k8s/object.ExportDecode: removed
- ./opm/k8s/object.ExportError.Resource: removed
- ./opm/k8s/object.ExportError.Step: removed
- ./opm/k8s/object.ExportMarshal: removed
- ./opm/k8s/object.ExportStep: removed
- ./opm/k8s/object.NewResource: removed
- ./opm/k8s/object.Resource: removed
- ./opm/k8s/object.Resources: removed
- ./opm/kernel.Compiled.Value: removed
- ./opm/kernel.Compiled: old is comparable, new is not

A breaking change needs a `feat!` commit with a `BREAKING CHANGE:` footer that is its migration note (ADR-010).
```

Only `opm/kernel` and `opm/k8s/object` appear.

### S2: The records and the docs say bytes

- Code commit: `e9baca91` docs(kernel): say in the records and docs that render output is json

S2 has no tests commit. The seam map says that its only seam, Records and docs, is not proven by a test, so no test writer ran. The session built the slice in the form of a slice without specs: one writer, with the Done when line checked by the commands of the tasks. `task check`, `task check:commit` and `OPM_FLOW_TEST_FORCE=1 task cue:test:flow` exit 0.

## Docs pass

- Docs commit: `b68e9065` docs(kernel): correct the docs that still named the cue value output

It corrects `README.md` (the package map line of `opm/k8s/object` and the Render paragraph), the `Compiled` entry of `GLOSSARY.md`, the field list in `.claude/skills/verify/SKILL.md`, the closing comment of `docs/site/embedding/embed-the-kernel.md`, and the wrap of one comment line in `opm/k8s/object/doc.go`. The test command and the check command pass after it.

## Assumptions of the writers

- Which function of the decode step do the tests call? The existing `splitOutput` for the failed export and the number literal, and `decodeRendered` with a hand-built value for the three objects.
- How do the tests show that a held result keeps no build alive? A cleanup on the `cue.Context` of the render's build must run while the result is held, within 5 seconds.
- How do the tests read a rendered object in a real render? By kind, name, data and the order of the top-level keys, because the exact bytes of the fixture carry labels of the context. Exact byte literals stand in the tests of the decode step.
- Is "No file under `opm/` names `Compiled.Value`" a text scan? No: the reflect test on the field set of `Compiled` and the compiler cover it, because a typed use cannot be found by text.
- Which cause does a failed export of a list item take? The same prefix as a struct, `exporting output to JSON`; the first failing item stops the pair.
- Which causes does `Export` give? `nil entry` for a nil entry, `the JSON is not an object` for JSON that is not an object, and the error of the JSON decoder for bytes that are not JSON.
- Which ADR does the security-audit skill cite for "a held `*Compiled` holds no build"? ADR-005, which records the move to bytes.
- Does the YAML step of the embedding page name a YAML library? No: the design asks only for a way that reads `Compiled.JSON`.
- `README.md` keeps "no `cue.Value` in Render output" as a GA criterion, because this change meets it.

## Bugs, fix slices and leads

No bug was fixed or left, and no fix slice was added.

Lead: the line of `.claude/skills/security-audit/SKILL.md` that this change edits keeps an older citation with a decision number, `(0019:D8)`, which the repo's citation rule does not allow. It is older than this change.

## Disputed tests

None.

## Guard tests

- `TestOpm_CompiledIsDeclaredInTheKernelOnly` guards "One compiled-output type".
- `TestPackage_HeldValueStaysUsable` guards "A held value keeps its context alive".

## Base failures and checkout failures

None. Before the first slice, `task test` and `task check:commit` passed on the plan head.

## Failed checks

- S1, code writer, round 1: the writer's run of `task check` stopped at `workflows:scan:test`, because the workflow scanner `zizmor` was not on the path. It is no part of the check command. The session installed zizmor 1.33.1 with the repo's own task `task workflows:scan:install` into a folder outside the repo, put it first on the path, and ran `task check` again: exit 0.
- S1, code writer, round 1: the writer may not stage files, so its run of `task check:commit` failed in `fmt:check` on the two deleted files that the index still listed. The writer ran it once with a copy of the index, a changed form. The session staged the deletions and ran `task check:commit` as written before the code commit: exit 0.

No red check, test lock, test command or check command failed at a step of the build.

## Stops

None.

## Notes

- The S1 code writer made one edit of `opm/kernel/render_decode.go` with a script, which its brief forbids, and once staged and unstaged two deletions. The resulting file and the index are the same as with the allowed tools.
- The writers ran on the model that the session named for each writer.
- The commands ran with the Go toolchain go1.26.10 and golangci-lint 2.11.4, the version that CI pins. The test command passed with no `CUE_REGISTRY` set.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `task check:commit`, exit 0 before each commit that is not a tests commit

### Answers

None.

## Fix round

Base: main (ranges read against `origin/main`, commit `c642d9ce`).

The first verify pass reported eleven findings about text and one about past commits. No finding needed a change of behaviour or a spec change, and no finding went to the owner.

### Findings and their routes

- W1, Fix: `README.md` named `cuelang.org/go/cue` in the allow list of the tier. Removed.
- W2, Fix: `references/package-map.md` named the CUE SDK in the allow list of the tier. Removed.
- W3, Fix: `references/package-map.md` described `object/` with Kubernetes accessors and an export from CUE. It now names the decode of each compiled object's JSON.
- W4, Fix: ADR-011 named the CUE SDK in rule 2 and in its allow list. A dated amendment sentence in its Status, and rule 2 corrected; no option, driver or consequence changed.
- W5, Fix: row g1 of ADR-013 gains a dated amendment, in the form that the ADR's own rule asks for.
- W6, Fix: the plan comment of `docs/site/diagnostics/transform-failed.md` lists the cause `exporting output to JSON`.
- W7, Fix: the Render paragraph of `README.md` links to the homes of the `Compiled` contract and no longer restates it.
- W8, Fix: `docs/getting-started.md` links to the homes of the contract in two places, and keeps the snippet and the sentence on how to read `Compiled.JSON`, which task 2.3 asks for.
- W9, Fix: the statement that a held result keeps no build alive keeps its full text in the Goroutine safety section of the `opm/kernel` package documentation and in the doc comment of `Compiled`. The doc comments of `RenderResult` and `Render` keep a short clause with a link to `Compiled`, so task 1.5 still holds, and the package doc of `opm/k8s/object` links to `kernel.Compiled`. The same restating clause left the doc comment of `inventory.RenderDigest`.
- W10, Test first: three comments in the test files of S1 cited "the change". A fresh test writer rewrote them in their own words. Only comments changed, so the tests stayed green: no red check applies to a comment-only correction, and none was run.
- W11, Fix: the edited line of `.claude/skills/security-audit/SKILL.md` cites `(enhancement 0019, each render owns its context)` in place of a decision number.
- W12, Past commit: five branch commits use the scope `openspec`, which the scope list of the repo guide does not name. The owner's standing answer of 2026-12-12 on commit scopes for every V1 change keeps them; the records are below.

Leads of the first pass, not fixed: the two `TransformError` literals in `opm/kernel/render_decode.go` repeat one form; `errNotObject` is declared in `opm/k8s/object` and in `opm/k8s/inventory` with one message; `ExportError.Component` and `ExportError.Transformer` travel together as a pair; two main specs still name `Compiled.Value` until the archive syncs them; a resolved design note names the old symbols; the change folder holds an untracked ledger lock.

### Commits of the round

- `aa99a487` test(k8s): state what the plain-data tests hold in their comments (`Tests-For: verify`)
- `c292410b` docs(k8s): correct the docs that the verify of the json output found

The test lock against `aa99a487` printed no line. `task test` and `task check:commit` exit 0.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `task check:commit`, exit 0

### After the second verify pass

The second verify pass reported five findings. No finding needed a change of behaviour. The session corrected the texts, by the owner's standing answer of 2026-12-12 for every V1 change, and no further verify pass ran.

- The usage of the task `test:run` in `Taskfile.yml` named a test of the removed type. It names a test that exists (`030abcb7`).
- The comment of the snippet in `docs/getting-started.md` restated the contract of `Compiled`. It says only how to read the bytes, and the snippet uses its variable, so it compiles as written (`b4750609`).
- Lead: `kernel.Compiled` is no longer comparable, and the breaking note did not say so. The breaking note in `design.md` now says it.
- Two branch commits have a title finding, `3c123a92` (the scope `kernel` on a commit that changes only this report) and `aa99a487` (a tests commit title that says what the commit does). The owner's standing answers keep them; the records are below.
- ADR-013 holds a table of many decisions, and the ADR checklist of the flow names several decisions in one record as never an ADR. This change adds one dated amendment to one row, and did not cause the form. At the result gate the owner read the record and found that it is no ADR at all: it is a log of decisions. By the owner's answer the table moved to `references/walkthrough-decisions.md`, and ADR-013 stays as a pointer, so that every citation resolves. The session made the move; it changes records, one spec delta and the router, and no code and no test.

Leads of the second pass, not fixed: the leads of the first pass, and the test `TestTier_NonTestFilesImportNoCUESDK` checks what the lint rule enforces too, as the plan asks.

`task check:commit` exit 0 before each commit.

### Answers

- Answer: past | 40aa32f296f977ba3718fb814eebdde47a201c43 | keep | scope openspec is not in the scope list of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-14T17:22Z
- Answer: past | 0877902a2fc18f2106f70411b457a7019a582529 | keep | scope openspec is not in the scope list of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-14T17:22Z
- Answer: past | 67ef4946c1cddcda8bf61763fa599e27a542d6e2 | keep | scope openspec is not in the scope list of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-14T17:22Z
- Answer: past | d89629fab4a2e75b8550eb1bf98b5692e4e4fc5b | keep | scope openspec is not in the scope list of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-14T17:22Z
- Answer: past | df64c81fbae2bb7598189ded1bc08d8cb43edeec | keep | scope openspec is not in the scope list of the repo guide, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-14T17:22Z
- Answer: past | 3c123a92047faf6af70e6e505604e3cf555e3145 | keep | scope kernel on a commit that changes only the build report, owner's standing answer of 2026-12-12 on commit scopes | 2026-12-14T17:32Z
- Answer: past | aa99a487af7a31a6a7329fd20da819ae4f7ef62c | keep | a tests commit title that says what the commit does, owner's standing answer of 2026-12-14 on branch commit titles | 2026-12-14T17:32Z
