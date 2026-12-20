# Build report: core-major-docs

Base: main

## Slices

- S1, text only (not proven by a test): `560bae89 docs(errors): correct the controller report of the core major mismatch page`, with the trailer `Text-Only: S1`.

## Assumptions

- Where do the new "Check against" entries go? At the end of each list, as the peer pages order them.
- Does task 1.4 need its own run of `task check:commit`? No: the check command of the slice is `task check:commit`, so one run through the runner covers it.
- Docs pass: should the page also say that the controller keeps the last good platform? No: the decisions leave that to the Controller conditions entry, as the peer pages do.
- Docs pass: is the CLI wrap "building platform module <dir> (source <source>): " stale? No: it is a CLI statement and still true.

## Bugs, fix slices and leads

None.

## Disputed tests

None.

## Guard tests

None.

## Base and checkout failures

None. The test command and the check command passed at Set-up.

## Failed checks

None.

## Stops

None.

## Project rules

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `task check:commit`, passed (28 passed, 0 failed) before the code commit.

## Docs

No doc changed: the docs pass found no other text in the library repo that names the old controller report.

## Numbers

| Slice | Scenarios | Tests | Seconds of its test list |
| --- | --- | --- | --- |

| Stage | Seconds of the whole suite |
| --- | --- |
| Set-up | 139.8 |
| Whole suite and docs | 2.9 |
| Whole suite and docs | 2.9 |

## Fix round

Round 1, after verify pass 1. Base: main.

- F4 (code_review), route fix, outcome fixed: task 1.4 of `tasks.md` now names the validation gates `task fmt`, `task vet`, `task lint` and `task test`, then `task docs:bundle:check` and `task openspec:check`. Commit `10ff4579 chore(openspec): name the validation gates in the core-major-docs tasks`.
- Assumption of the code writer: the four gates, not `task check`, because `task check` stops at `workflows:scan:test` on this machine (the pinned `zizmor` scanner is not on `PATH`). Each other part of `task check` passed.
- Leads, for the owner: F1 (D22), F2 (D23), F3 (D24), all on the wording of the change records.
- Questions to the owner: none.
- Tool note: the coverage command `task test:coverage` exits 200 under the runner, because the runner passes the base commit as a bare argument, which Task reads as a task name.

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: `task check:commit`, passed (28 passed, 0 failed) before the fix commit.
