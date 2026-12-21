# Build report: library-1-0-0

Base: main

## Slices

- S1 (text only): `6f3f8bf7` feat: release library 1.0.0 with true texts. Trailer `Text-Only: S1`. All 12 tasks of section 1 are ticked, and `openspec instructions apply` reads 12 of 12 done.

## Assumptions

- None. Every replacement text is word for word from `tasks.md`.

## Bugs, fix slices and leads

- No bug fixed, no fix slice.
- Lead: the Purpose line of `openspec/specs/migration-docs/spec.md` still says "dormant until GA". Deltas cannot change a Purpose line; `design.md` records this risk. The search of task 1.11 finds it, and the two other spec hits (`catalog-acquisition` line 75, `migration-docs` line 78) change when the archive syncs the deltas.

## Disputed tests and guard tests

- None. S1 is a slice of text only: no test writer, no tests commit, no red check and no test lock.

## Base failures and checkout failures

- `task lint` failed once in the slice gates with a `typecheck` error in `opm/k8s/inventory/digest_test.go` (`math/rand/v2`: "method must have no type parameters"). The cause is the checkout: the system Go is 1.27.5, and golangci-lint 2.15.0 reads its standard library. The change touches no Go code but one comment. With `GOTOOLCHAIN=go1.26.10`, the toolchain that `go.mod` pins and CI reads through `go-version-file`, `task lint` reports 0 issues. Every later command of the build ran in that form.

## Failed checks

- `task lint`, S1, round 1: the checkout failure above. Retried with the pinned toolchain: passed.

## Stops

- None.

## Project rules and commands

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, repo.rules.pull_request, repo.rules.merge, AGENTS.md ## Text rules

Check command: `task check:commit`, exit 0 at the plan record commit and at the S1 code commit.

## Docs

No doc changed. The docs pass searched `docs/` for the beta line, the prerelease state, GA as a future event and `v0.7.0`. The only hits are the HTML authoring comments of `docs/site/embedding/embed-the-kernel.md` and `docs/site/diagnostics/unresolved-demands.md`, which render no text and which the plan leaves for the owner's docs rewrite.

## Notes on the method

- The build ran in a fork of the session that cannot start sub-agents. The session wrote the S1 text itself, word for word from `tasks.md`, in place of a fresh code writer.
- No message went to the Inbox; the parent session sends the result review.

## Numbers

| Slice | Scenarios | Tests | Seconds of its test list |
| --- | --- | --- | --- |
| S1 | 0 | 0 | 131.6 |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 132.6 |
| Whole suite and docs | 2.7 |
