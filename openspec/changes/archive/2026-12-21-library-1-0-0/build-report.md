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

## Fix round

Round 1, after pass 1 of verify (base `main`).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F2: the ADR-004 amendment changed its decision | adr | docs | fixed: new ADR-017; ADR-004 marked Superseded by ADR-017 |
| F4: a sentence in `references/ci-gates.md` cited a source that does not hold it | code_review | docs | fixed |
| F5: `design.md` had no Research & Decisions section | code_review | docs | fixed |
| F7: ADR-012 still said the fallback is removed before GA | docs | docs | fixed: Status amendment line |
| F8: `references/ci-gates.md` said the beta line runs | docs | docs | fixed |
| F9: `.tasks/api-diff.sh` header said the beta line runs | docs | docs | fixed (comment only) |
| F10: the `i2c.yaml` beta-lines rule named library | docs | docs | fixed: the rule names no repo |
| F15: the texts said the api-diff check fails every break | openspec | owner, then docs | fixed |

- Question to the owner (F15): "The new texts say the api-diff check fails every break after 1.0.0. It fails only a break of a Go type or signature. Correct the spec and the texts?" Answer: "Yes: the api-diff check fails a break of a type or a signature, and review finds a break of documented behaviour, until library#290". The spec edit is in `876d18fb`.
- Commits: `876d18fb` (the spec edit of the owner's answer), `83206cc2` (the docs writer's corrections).
- After `83206cc2`: the test command and the check command exit 0.
- Lead: F1 (the `Deprecated:` marker on `providesFold`), debt entry D27.
- Outside the change: F3 (ADR-004 and ADR-010 record a policy, D28), F13 (ADR-012, D29, fixed in this round as F7), F14 (the coverage command takes no base word, D30).
- Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
- Check command: `task check:commit`, exit 0

Round 2, after pass 2 of verify (base `main`).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F16: the `api-diff-check` scenario said the check names the fragment | docs | owner (covered by the answer of round 1), then a delta | fixed |
| F17: the `api-diff-check` Purpose line claims a guard for every break | docs | owner | answered: kept as a known gap, a Risks line in `design.md` |
| F18: `AGENTS.md` said to fix a bad beta with the next beta | docs | docs | fixed |
| F23: the Research & Decisions section did not follow the config form | code_review | docs | fixed |
| F25: ADR-017 rejected an alternative that is no option of the decision | adr | docs | fixed |
| F29: round 1 changed the decision on where the rule lives, with no log entry | decisions | docs | fixed: a decision of phase verify replaces it |
| F30: round 1 changed the decision on the `ci-gates.md` sentence, with no log entry | decisions | docs | fixed: a decision of phase verify replaces it |
| F31: the `migration-docs` delta named ADR-004 for what ADR-017 now says | openspec | owner (follows the ADR rule), then a delta | fixed |
| F32: the proposal and tasks still described the ADR-004 amendment line | openspec | docs | fixed |

- Question to the owner (F17): "The Purpose line of the `api-diff-check` spec says the check exists "so a breaking change cannot land unnoticed". A delta cannot change a Purpose line. Keep it as a known gap?" Answer: "Keep it: record it as a risk in the design, as for the `migration-docs` Purpose line".
- F16 applies the owner's answer of round 1 ("the api-diff check fails a break of a type or a signature, and review finds a break of documented behaviour, until library#290") to the live `api-diff-check` spec.
- Commits: `9daddc31` (the spec deltas), `907b8f5b` (the texts, ADR-017 and the printed `decisions.md`), `a766f739` (the Risks line of the owner's answer).
- After `907b8f5b`: the test command and the check command exit 0.
- The writer of this round wrote the new Research & Decisions section of `design.md` with a short script, not with the edit tool that its brief named; the session read the result and kept it.
- Lead: F21 (F1 met again, D27). Outside the change: F22 (a repeated error check in `opm/catalog/provides.go`, D31), F26 (ADR-017 calls the api-diff check a partial guard; it is not a required check, D32).
- Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
- Check command: `task check:commit`, exit 0

Round 3, after pass 3 of verify (base `main`).

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F36: `design.md` held no RFC 2119 keyword | code_review | docs | fixed |
| F37: `proposal.md` had no User stories section | code_review | docs | fixed |
| F42: ADR-017 said a consumer can rely on a fragment for each break | adr | docs | fixed: "a fragment or a stated reason" |

- Commit: `73f2f1cc`. The session changed one word group of the writer's first user story ("a module author" to "a Go developer"), because a module author writes CUE and does not embed the library.
- After `73f2f1cc`: the test command and the check command exit 0.
- Lead: F41 (the header comment of `.tasks/api-diff.sh` gives the wrong cause, D33). Answered again: F38 (scope `openspec`), F39 (D27), F40 (D31), F33 to F35, F43, F44.
- Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
- Check command: `task check:commit`, exit 0

## Fix round

Round 4, after pass 4 of verify (base `main`). The owner answered the four findings that pass 4 left open after the third round.

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F45: the live `migration-docs` requirement "From the first beta ..." had no end | docs | owner | fixed: a MODIFIED delta limits it to the beta line, up to `1.0.0` |
| F58: the README Stability promise said every break carries a fragment | openspec | owner | fixed: "or a stated reason when no migration is needed" |
| F52: past commit `73f2f1cc` has no scope | code_review | past-commit | kept (D34) |
| F53: past commit `907b8f5b` has no scope | code_review | past-commit | kept (D35) |

- Commit: `ba433bd9`. The session wrote the two fixes itself, because the owner's answer gave the words. `tasks.md` and `design.md` quote the README promise and take the same words.
- After `ba433bd9`: `openspec validate library-1-0-0 --strict` passes; the test command and the check command exit 0.

### Answers

- Answer: past | 73f2f1cce99e7e12089358a388c677ecedf9ffc5 | keep | commit title has no scope | 2026-12-21T13:25Z
- Answer: past | 907b8f5bb52b9073e31d47a27e7e49ed1de6a1fb | keep | commit title has no scope | 2026-12-21T13:25Z

- Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
- Check command: `task check:commit`, exit 0

## Fix round

Round 5, after pass 5 of verify (base `main`). The owner answered the five findings that pass 5 left open.

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F61: the `AGENTS.md` bullet named only a fragment | docs | owner | fixed: names the `Migration: none, <reason>` trailer and ADR-017 |
| F62: the api-diff fail message named only a fragment and cited ADR-004 | docs | owner | fixed in `.tasks/api-diff.sh` and `references/ci-gates.md`: names the trailer, cites ADR-017 |
| F63: the live `api-diff-check` remedy requirement named only a fragment | docs | owner | fixed: a MODIFIED delta names the trailer; the delta scenario "A breaking change after GA" too |
| F79: the plan files named three MODIFIED migration-docs requirements | openspec | owner | fixed: a changed decision in the log (owner), the proposal and the S1 Delivers line |
| F71: past commit `ba433bd9` uses the scope `migrations` | code_review | past-commit | kept (D39) |

- Commit: `4539cc00`. The session made the sweep itself, because the owner's answer gave the words. The clause "a deliberate break also needs the owner's sign-off, since the post-GA route is still open" stays: the owner's earlier answer on the route keeps it.
- The run log holds the changed decision as question `r-3pmmlkp5ya7b` with the owner's answer `r-3pmmlktomkab`. Question `r-3pmmlk5ov6ce` held no level, so `decisions.md` did not print it; `r-3pmmlkp5ya7b` restates it with its level.
- After `4539cc00`: `openspec validate library-1-0-0 --strict` passes; the test command and the check command exit 0.

### Answers

- Answer: past | ba433bd9bc1a463335e48cb2964ff98cabf822bf | keep | commit scope migrations is not a listed scope | 2026-12-21T15:31Z

- Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
- Check command: `task check:commit`, exit 0

## Fix round

Round 6, after pass 6 of verify (base `main`). The owner answered the two findings that pass 6 left open.

| Finding | Check | Route | Outcome |
| --- | --- | --- | --- |
| F96: the migration-docs delta cited enhancement 0021 twice in one sentence | code_review | owner | fixed: the repeated parenthesis is gone |
| F95: past commit `4539cc00` has no scope | code_review | past-commit | kept (D41) |

- Commit: `a3abed08`. After it: `openspec validate library-1-0-0 --strict` passes; the test command and the check command exit 0.
- Lead: F99 (the block-mode test checks only the folder name, not the trailer and MAJOR, D40).

### Answers

- Answer: past | 4539cc0007fccdddd05f1340a9d3abf6feabbac3 | keep | commit title has no scope | 2026-12-21T15:47Z

- Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules
- Check command: `task check:commit`, exit 0
