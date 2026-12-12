# Build report

Base: main

The build ran in one session on 2026-12-12, from the first slice to the docs pass, with no stop and no resume.

## Slices

### S1: The scan task, its config and its tests

- Tests commit: `0514be9f` test(workflows): cover the scan task, its install and its config
- Code commit: `af6d8df8` ci(workflows): add the scan task, its config and its CI steps

Red check: ten of the eleven new cases were red for the right reason, and one was a guard test. Test lock: no test file differed from the tests commit. At the code commit, `task workflows:scan:test` printed `workflows-scan-test: all cases passed` (eleven PASS lines), `task cascade:wiring:check` printed `cascade wiring: ok`, and `task test` exited 0.

### S2: The repository passes the scan, and CI holds it there

- Tests commit: `420ea742` test(workflows): cover the scan of the repository and the two fixes
- Code commit: `76a5e832` ci(workflows): fix the two scanner findings and scan the repository

Red check: the five new cases were red for the right reason, and the eleven cases of S1 still passed. The case of the repository scan named the two findings that the fixes remove: `dangerous-triggers` at `.github/workflows/pr-title.yml:12` and `dependabot-cooldown` at `.github/dependabot.yml:20`. Test lock: no test file differed from the tests commit. At the code commit, `task test` exited 0 and `task check` exited 0: sixteen PASS lines of the scanner tests, `No findings to report` from the scan of the repository, and `Totals: 28 passed, 0 failed` from the OpenSpec check.

## Docs

- Docs commit: `3df820b1` docs(workflows): describe the workflow scan and its exceptions

It adds the workflow scan to `references/ci-gates.md`, three rows and one changed row to the Commands table of `AGENTS.md`, and one row to `CONTEXT.md`. After the docs commit, `task test` and `task check:commit` both exited 0.

## Assumptions of the writers

Test writer, S1:

- How does the case of a wrong archive get an archive that differs from the pin? It uses the committed pin with no override, and an archive that the script packs. The case of a matching archive uses the `ZIZMOR_SHA256` override, as the interface sheet says.
- What shows that the download and the check ran in the case of a wrong archive? The stand-in for `curl` logs that it handed over the archive, and the target folder holds no `zizmor`. The case does not read the output of `sha256sum` or the place of the archive, because the interface hides both.
- Does a refused case check that its fault is the only one? Yes: each refused case also fails when the output names another audit than the expected one.
- What counts as the workflow file in the output? The path `.github/workflows/<file>.yml`, or `.github/dependabot.yml`, as a part of the scanner's location line.
- What counts as a step that runs a task? A step whose `run` text holds `task [flags] <name>` as a whole word, also in a `run` of several lines.
- Does the case of the config compare the whole file? No: it compares `.rules`, and reads no comment and no other top-level key.
- Where do the stand-ins for `curl` and `zizmor` live? Under `.tasks/workflows-scan/testdata/stand-ins/`. The script copies them into a temporary folder and makes them executable there, so their file mode in git does not matter.
- Does the Done when line need a new test for the wiring check? No: it maps to the existing `task cascade:wiring:check`.
- How does a caller see that the scan task failed before it scanned? The stand-in scanner of another version got no scan call.

Test writer, S2:

- Which step counts as the scan of the repository? A `run` line `task [flags] workflows:scan` with nothing after it. A step with `DIR=` scans another tree and does not count. The step must come after the first step that runs `task workflows:scan:test`.
- Must the `check` task run the two tasks in a given order? No: the spec names no order, so the case checks only that both `task:` entries are in its `cmds`.
- What is a checkout? A step whose `uses` holds `checkout` before the ref. A `git` command in a `run` line does not count.
- Does "only the grant `pull-requests: read`" also bind a job? Yes: a job of the title check with a `permissions` block of its own fails the case. The scenario names only the workflow permissions; the requirement says the file holds only that grant.
- Is another filter key beside `types` under `pull_request` allowed? Yes: the case checks that `on` has the one key `pull_request` and that its types are exactly the four.
- Must the cooldown be exactly 7 days? Yes, on every `gomod` entry, and at least one such entry must exist.

Code writer, S1:

- Does S1 add the step that scans the repository? No: the design lists three steps, and the third belongs to S2, because the repository still had two findings.
- Where do the pin variables stand? After `OPENSPEC_VERSION` in the top-level `vars` of `Taskfile.yml`, with a comment.

Code writer, S2:

- Where do the two tasks go in the `check` task? After `cascade:wiring:check` and before `cite-lint`.
- What is the step that scans the repository called? `Workflow scan`. The design example names it `Scan the workflows`; the interface sheet says that the names of the steps are hidden, and no test reads a step name.
- What does the header comment of `pr-title.yml` say? That the trigger is `pull_request`, and that the job reads the title from the event and checks out no code. The old header did not name the old trigger.

Docs writer:

- Do `README.md` and `CONSTITUTION.md` need a correction? No: they say that `task check` runs the four gates, which is still true.
- Is the sentence on `pull_request_target` in the consumer build paragraph of `references/ci-gates.md` false now? No: it is about the consumer build workflow.
- Does `references/release-cascade.md` need a correction? No: it lists no step of the `Go tests` job.
- Where does the correction of "non-required" go? The intro of `references/ci-gates.md` keeps the words for the two gates they are true for, and names the workflow scan as part of the required job.

## Guard tests

- `no workflow carries an ignore comment of the scanner` guards the scenario "No workflow carries an ignore comment". Break check: with ` # zizmor: ignore[unpinned-uses]` appended to line 66 of `.github/workflows/docs.yml` for one run, the case failed and named that line. The file was restored with `git checkout`.

## Bugs, fix slices and disputed tests

- Bugs fixed: none.
- Bugs left: none.
- Fix slices: none.
- Disputed tests: none.

## Leads

- The first code commit put a comment above the two scanner steps of `.github/workflows/test.yml` that started with "Offline:", although the install step downloads the release archive. The second code commit corrected the comment when it added the third step.
- `TestPrivateCacheDir_LinksSharedNamespace` in `opm/internal/schematest` fails when the checkout is reached through a path that holds a symbolic link. It showed in a side run of `task check` on a detached worktree in a scratch folder under a linked home folder. It is code from before the change, the change does not touch it, and the same test passes in the working checkout.

## Failed checks

None. No red check, no test lock, no test command and no check command failed in this build.

## Base failures and checkout failures

None.

## How the commands ran

Each command ran as `i2c.yaml` gives it. On the build machine, two tools came from a scratch folder that stood first on `PATH`, each a release archive checked against its sha256:

- golangci-lint 2.15.0, the version that `.github/workflows/lint.yml` pins, for every run of `task check:commit` and `task check`. The linter that the machine has on `PATH` is 2.11.3; no run used it.
- zizmor 1.33.1, the version that `Taskfile.yml` pins, for every run of `task workflows:scan`, `task workflows:scan:test` and `task check`.

The real `task workflows:scan:install` ran once, with the network: the committed sha256 matched the release archive, and the installed binary printed `zizmor 1.33.1`.

## Stops

None.

## Not proven by a test

The seam map of the design records that no test of the repo can start a workflow. Only the plan commits are pushed, so no run on GitHub has yet shown the three scanner steps in the `Go tests` job or the title check on the `pull_request` trigger. The first push of the built branch shows both.

## Rules

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: task check:commit, exit 0 before each code commit and before the docs commit; not run before the two tests commits

## Fix round

The first pass of verify ran on 2026-12-12 at commit `7713cd33`, with `Base: main`. It reported two findings. The test command, the check command, the test lock, the check for unasked work, the comparison of OpenSpec and the dead code search gave no finding.

### Findings

- **A false reason for the trigger of the title check.** Route: fix. `references/ci-gates.md` and the header comment of `.github/workflows/pr-title.yml` said that the title check only reads the title from the event. The pinned action reads the pull request with one API call under the workflow token, as `evidence/04-outside-facts/README.md` records. Both texts now say that the job checks out no code and makes one read call for the pull request, so a read-only token is enough. No other place of the diff held the statement. No test reads these texts, so no test changed. Outcome: fixed.
- **Commit scopes that the repo guide does not name.** Route: past commit. The commit rule says: when the repo guide names the scopes in use, pick one of them, and leave the scope out only for a change that spans the whole repo, such as a repo-wide CI change. The repo guide names package scopes only. Nine commits of the branch use another scope:
  - `workflows`: `0514be9f`, `af6d8df8`, `420ea742`, `76a5e832`, `3df820b1`
  - `openspec`: `c91e10ad`, `9879091d`, `f730907e`, `7713cd33`

  The flow never amends a commit, so no code can fix this finding. Only the owner's answer clears it: keep the commit as it is, or stop. Outcome: kept, by the owner's answer of 2026-12-12 (see Answers). The titles of these commits do not reach `main`: the pull request is squashed to its title with a blank message. The title of the pull request, which does reach `main`, takes the form that the rule gives for a repo-wide CI change: `ci: add the workflow scanner and fix its findings`, with no scope. The commits of this round carry no scope.

### Commits of the round

- `3bee87dc` docs: correct why the title check runs on pull_request

Test-file check against `7713cd33`: no test file differed. Before the commit, `task test` exited 0, `task workflows:scan:test` printed `workflows-scan-test: all cases passed`, and `task cascade:wiring:check` printed `cascade wiring: ok`.

### Questions put to the owner

One, put by the session that started the build, in the Plannotator Inbox: the branch commits use scopes that the repo guides do not list; keep them, or stop. The question named the scopes `workflows` and `openspec`, and said that one answer covers every such commit of the seven hardening changes. The owner answered on 2026-12-12: "Keep them, in all seven changes". So the nine commits got one question together, and not one question each.

### Leads

- The `task check` row of the Commands table of `AGENTS.md` leaves out `consumer-build:test` and `openspec:check`, which the task runs. The gap is older than the change; the change edited the row and did not close it.
- `.tasks/workflows-scan-test.sh` holds the pattern for a step that runs `task workflows:scan:test` twice, and its case for the scan of the repository repeats the body of its `scan` helper without `DIR`.
- `task workflows:scan:install` leaves the downloaded archive in the target folder, which CI then puts on `PATH`. It is harmless.
- `references/release-cascade.md` says that every workflow except the release workflow declares `contents: read`, and `pr-title.yml` declares `pull-requests: read`. The sentence is older than the change, and the diff does not touch it.
- No run on GitHub has shown the title check on the new trigger or the three scanner steps yet: the built branch is not pushed.
- `TestPrivateCacheDir_LinksSharedNamespace` fails when the checkout is reached through a path that holds a symbolic link (see Leads of the build above).

### Second pass

The second pass of verify ran on 2026-12-12 at commit `ff8c21dd`, with `Base: main`. The test command, the check command, the test lock, the docs check, the check for unasked work, the comparison of OpenSpec and the dead code search gave no finding. The false reason for the trigger of the title check is gone. The pass listed the nine commits above as answered by their records.

It reported one finding, of the same kind as the one above: the three commits that this round made after the first pass carry no scope (`3bee87dc`, `64f6f7ae`, `ff8c21dd`), and the commit rule allows that only for a change that spans the whole repo. The repo guide names no scope that fits a docs or change-folder commit, so no form of the title keeps the rule. The owner's answer on the commit scopes of the branch holds for every hardening change, and the session that asked it applies it to the scope of each branch commit, a missing scope included. So the three commits are kept, and their records stand below. The commit that holds these records has the same form. No record can name it, because a commit cannot hold its own hash.

### Rules of the round

Project rules: i2c.yaml repo.rules.commit, repo.rules.release, AGENTS.md ## Text rules

Check command: task check:commit, exit 0 before the fix commit

### Answers

- Answer: past | c91e10adc41eebda7ef1ec4d1558c896e9be3b02 | keep | commit scope openspec is not named in the repo guide | 2026-12-12T16:59Z
- Answer: past | 9879091dafb5e36b4e2d020c2ca1aa974346723b | keep | commit scope openspec is not named in the repo guide | 2026-12-12T16:59Z
- Answer: past | f730907ee85446bd84d765371bf4af1ab95eb02c | keep | commit scope openspec is not named in the repo guide | 2026-12-12T16:59Z
- Answer: past | 0514be9f0c8ca4be5c3b21430c26b6f89934fdd5 | keep | commit scope workflows is not named in the repo guide | 2026-12-12T16:59Z
- Answer: past | af6d8df84436d338052d0f06ad074848468527a0 | keep | commit scope workflows is not named in the repo guide | 2026-12-12T16:59Z
- Answer: past | 420ea74217bcf20f6fcfdcbb5e87c718fdb132bf | keep | commit scope workflows is not named in the repo guide | 2026-12-12T16:59Z
- Answer: past | 76a5e8321b01de2c515f740c72775fda5d7efc45 | keep | commit scope workflows is not named in the repo guide | 2026-12-12T16:59Z
- Answer: past | 3df820b1bc46ec7ccd5323688bd61ac9753a8dd1 | keep | commit scope workflows is not named in the repo guide | 2026-12-12T16:59Z
- Answer: past | 7713cd331f9423e97be15a8a25b67a50b0eb1891 | keep | commit scope openspec is not named in the repo guide | 2026-12-12T16:59Z
- Answer: past | 3bee87dc09066d76e7b8f17b9f8eec8c2151055e | keep | commit has no scope and does not span the whole repo | 2026-12-12T17:07Z
- Answer: past | 64f6f7ae2a13f0ba5ea339da0938ecd895d6eae0 | keep | commit has no scope and does not span the whole repo | 2026-12-12T17:07Z
- Answer: past | ff8c21dd991bc94c2e0480c210145a0036593577 | keep | commit has no scope and does not span the whole repo | 2026-12-12T17:07Z
