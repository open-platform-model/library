# Decisions

The ledger tool printed this file from questions.yaml. Do not edit it: the next print writes it again.

## Least confident

### What happens to each of the seven findings that the scanner reports in library?

> Fix the title check trigger and the Go module cooldown; except the docs-kit tag pin and the cascade gates trigger, each with its reason

**Doubt:** The README of the title check action says that a pull request from a fork fails under pull_request; the GitHub docs say that the read-only token is passed, and no fork pull request has shown which holds for this repo.

### How strict is the scan that gates a pull request?

> The default level, offline, and any finding fails

**Doubt:** An offline scan does not see an action with a known vulnerability or a commit that is not in the action's own repository; only Dependabot alerts watch for those.

### Where in CI does the scan run?

> As steps of the required Go tests job, after the docs-kit pin check

**Doubt:** A failed download of the scanner now stops the Go tests job before the tests run, and the name of the check does not say that a scan is inside it.

### How is the docs-kit tag pin excepted?

> A pin policy for the docs-kit repository only: a ref is enough there, and every other action needs a full commit SHA

**Doubt:** The policy accepts any ref of the docs-kit repository, a branch included; only the docs pin check holds the ref to a release tag.

### How is the trigger of the cascade gates excepted?

> An ignore of the trigger audit for that one file, in the config

**Doubt:** The ignore goes by file name, so the scanner would not report a second dangerous trigger in that file; only the wiring check refuses it.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| Which findings of the workflow scanner are fixed before 1.0.0? | Every scanner finding, in one change for each repo | owner |
| How is the docs-kit publish workflow pinned? | It stays pinned by release tag, and the scanner exception is recorded | owner |
| Do the hardening changes add a workflow scanner to CI? | Fixes, and the scanner as a check on every pull request | owner |
| What happens to each of the seven findings that the scanner reports in library? | Fix the title check trigger and the Go module cooldown; except the docs-kit tag pin and the cascade gates trigger, each with its reason | agent |
| How strict is the scan that gates a pull request? | The default level, offline, and any finding fails | agent |
| Does this change also make the floating Task version exact? | No, this change leaves it | agent |

### Which findings of the workflow scanner are fixed before 1.0.0?

> Every scanner finding, in one change for each repo

**Why:** The owner, on 2026-12-11, in the thread of the road to 1.0.0: "I would also do the hardening pass."

**Not chosen:**

- Only the findings on the release path: Known findings ship in 1.0.0

---

### How is the docs-kit publish workflow pinned?

> It stays pinned by release tag, and the scanner exception is recorded

**Why:** The owner, on 2026-12-11: "I believe we have immutable tags configured in github, which should garantuee this"

**Not chosen:**

- It moves to a commit SHA like every other action: The site would no longer trust the signed bundle

---

### Do the hardening changes add a workflow scanner to CI?

> Fixes, and the scanner as a check on every pull request

**Why:** recommendation: A fix that no check holds comes back, and the exception for the docs workflow pin needs a place that a tool reads.

**Not chosen:**

- Fixes only: Nothing stops a finding from coming back

---

### What happens to each of the seven findings that the scanner reports in library?

> Fix the title check trigger and the Go module cooldown; except the docs-kit tag pin and the cascade gates trigger, each with its reason

**Why:** The owner decided the docs-kit pin. The cascade gates trigger is a written requirement of the cascade, and that workflow checks out no code.

**Not chosen:**

- Also move the cascade gates off pull_request_target: A spec of this repo requires that trigger, the wiring check holds the file to one shape, and the file is the caller of an org workflow: a change of it is a change of the cascade contract, not a fix here

---

### How strict is the scan that gates a pull request?

> The default level, offline, and any finding fails

**Why:** The default level gives the seven findings of the gate and nothing else, and an offline run gives the same result on the same tree.

**Not chosen:**

- The pedantic level: It adds 14 findings of low severity on comments and concurrency groups, which the owner's gate does not name
- The default level with the online audits: A required job would then fail on a GitHub API error, or on an advisory of that day, in a pull request that changed no workflow

---

### Does this change also make the floating Task version exact?

> No, this change leaves it

**Why:** The gate is the scanner findings. A rule on tool versions for all six repos is one decision, not a side edit of this change.

**Not chosen:**

- Yes, in the six steps: It is no scanner finding in library, so it widens the change past what the owner gated

---

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| The workflow scanner runs in the required job of every pull request and a finding fails it | security | It decides whether a workflow that can hold a write token or a secret merges with a known unsafe form. | agent |
| Every scanner exception stands in one config file with its reason | security | An exception that is wider than written lets an unpinned action or an unsafe trigger run with the rights of a publishing job. | agent |
| The pull request title check runs on pull_request | security | The trigger decides whether text that a stranger controls is handled in the context of the base repository. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Which scanner runs? | zizmor, at the exact version 1.33.1 | agent |
| How does CI get the scanner? | The release archive of the exact version, checked against a sha256 that this repo commits, before anything from it runs | rule |
| Where in CI does the scan run? | As steps of the required Go tests job, after the docs-kit pin check | agent |
| Where do the version and the sha256 of the scanner live? | In Taskfile.yml, read by the install task and by the scan task; CI calls the tasks | agent |
| Where are the scanner exceptions written? | In one config file of the scanner, each with its reason in a comment | agent |
| How is the docs-kit tag pin excepted? | A pin policy for the docs-kit repository only: a ref is enough there, and every other action needs a full commit SHA | agent |
| How is the trigger of the cascade gates excepted? | An ignore of the trigger audit for that one file, in the config | agent |
| Test seam of the workflow scan: where do its tests go? | Through the scan task: on small fixture trees, one for each rule and each exception, and on the tree of the repository | agent |
| Test seam of the scanner install: where do its tests go? | Through the install task, with a stand-in for the download | agent |
| Test seam of what GitHub runs: where do its tests go? | Not proven by a test | agent |
| Test seam of the workflow and config files: where do their tests go? | Through the files themselves, read as YAML by the test script | agent |

### Which scanner runs?

> zizmor, at the exact version 1.33.1

**Why:** It is the tool whose audits the gate is written in. The library check shows no flag: MIT, two years of releases, no vulnerability known.

**Not chosen:**

- actionlint: It checks workflow syntax and shell, and reports none of the seven findings

---

### How does CI get the scanner?

> The release archive of the exact version, checked against a sha256 that this repo commits, before anything from it runs

**Why:** The requirement on third-party CI tools says so for every tool binary that a CI step downloads. So the official action, a pip install and a container image are out.

---

### Where in CI does the scan run?

> As steps of the required Go tests job, after the docs-kit pin check

**Why:** The owner wants a new finding to fail the pull request. A step of a required job does that with no setting on GitHub, and it is the form the repo uses for its other config gates.

**Not chosen:**

- As a job of its own, which no rule requires: A red job that no rule requires does not stop a merge
- As a job of its own, which the owner adds to the required checks: The check counts only after a ruleset edit by the owner in each repo

---

### Where do the version and the sha256 of the scanner live?

> In Taskfile.yml, read by the install task and by the scan task; CI calls the tasks

**Why:** One pin serves CI and a local run, as the OpenSpec CLI pin does.

**Not chosen:**

- In the workflow step, as the linter has them today: The local task and the CI step would each hold the version, and nothing checks that the two agree

---

### Where are the scanner exceptions written?

> In one config file of the scanner, each with its reason in a comment

**Why:** A reviewer sees every exception of the repo in one place, and that file needs a code owner review.

**Not chosen:**

- As ignore comments on the workflow lines: The exceptions would spread over three workflows, a new docs-kit call would need its own comment, and one comment would go into the cascade gates file

---

### How is the docs-kit tag pin excepted?

> A pin policy for the docs-kit repository only: a ref is enough there, and every other action needs a full commit SHA

**Why:** The policy names the one repository and leaves the rule for every other action as strict as it is.

**Not chosen:**

- An ignore of the pin audit for the two workflow files: It would also hide any other action pinned by tag in those files, the release workflow among them
- An ignore of the four lines: Line numbers move with every edit of the two workflows

---

### How is the trigger of the cascade gates excepted?

> An ignore of the trigger audit for that one file, in the config

**Why:** The wiring check already holds the triggers of that file to one fixed value, so the ignore cannot hide a second trigger there.

**Not chosen:**

- An ignore comment in the cascade gates file: It edits a file of the cascade wiring for a reason that is not the cascade's
- An ignore of the one line by its number: A line added above the trigger moves the number, and the required job then fails with no new finding

---

### Test seam of the workflow scan: where do its tests go?

> Through the scan task: on small fixture trees, one for each rule and each exception, and on the tree of the repository

**Why:** The task is what CI and a person call. A fixture tree shows that a rule still refuses and an exception still holds, also after a version bump of the scanner.

---

### Test seam of the scanner install: where do its tests go?

> Through the install task, with a stand-in for the download

**Why:** The check of the sha256 is the one line that keeps a swapped archive out of a required job, and a stand-in for the download makes it testable with no network.

**Not chosen:**

- Not proven by a test: The line that checks the sha256 could be dropped with no test going red, and the build needs a test for each scenario

---

### Test seam of what GitHub runs: where do its tests go?

> Not proven by a test

**Why:** No test of the repo can start a workflow. The files that GitHub reads are tested in their own row, and the pull request of this change shows the title check and the scan steps in a real run from a branch of the repo.

**Not chosen:**

- A throwaway repository on GitHub that runs the workflows: It needs a second repository and a fork for one read-only API call that the GitHub docs already describe

---

### Test seam of the workflow and config files: where do their tests go?

> Through the files themselves, read as YAML by the test script

**Why:** The scan step is what makes the gate count, and the wiring check already tests workflow files this way with the yq of the runner.

**Not chosen:**

- Not proven by a test: A pull request could remove the scan step from the required job and nothing would go red

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| What does a caller of the scan use? | Three tasks: one that scans a tree, one that runs the fixture tests, one that installs the scanner into a folder | agent |
| How does a caller tell a finding from a scanner that is missing? | The scan task refuses to start when the scanner on PATH is not the pinned version, with a message that names the install task; a finding is the scanner's own output and a non-zero exit | agent |
| What are the tasks and the files called? | By what they do: tasks under workflows:scan, tests in .tasks/workflows-scan-test.sh with fixture trees under .tasks/workflows-scan/testdata/; only the pin and the config file carry the name of the tool | agent |
| Which local check tasks run the scan? | task check runs the fixture tests and the scan; task check:commit does not | agent |
| Which spec holds the new rules? | Five new requirements in the workflow hardening spec, and no changed requirement | agent |

### What does a caller of the scan use?

> Three tasks: one that scans a tree, one that runs the fixture tests, one that installs the scanner into a folder

**Why:** The tasks are short, and the Taskfile is where the pin of the OpenSpec CLI and its install task already are.

**Not chosen:**

- One script with subcommands, as the docs tool has: One more script for three short commands, and the pin would then live away from the other tool pin of the Taskfile

---

### How does a caller tell a finding from a scanner that is missing?

> The scan task refuses to start when the scanner on PATH is not the pinned version, with a message that names the install task; a finding is the scanner's own output and a non-zero exit

**Why:** A wrong version would scan with other rules than CI. The message says what to run.

**Not chosen:**

- The scan task installs the scanner itself when it is missing: A task that downloads by itself hides a network call inside a check that is offline by its contract

---

### What are the tasks and the files called?

> By what they do: tasks under workflows:scan, tests in .tasks/workflows-scan-test.sh with fixture trees under .tasks/workflows-scan/testdata/; only the pin and the config file carry the name of the tool

**Why:** Six repos get the same task names, and none of them says anything that only library has.

**Not chosen:**

- By the tool: tasks under zizmor: The task names would change with the tool, in six repos and in their CI steps

---

### Which local check tasks run the scan?

> task check runs the fixture tests and the scan; task check:commit does not

**Why:** task check is the gate before a merge and already needs the linter and the OpenSpec CLI.

**Not chosen:**

- Both: The check before every commit would then need the scanner on every machine, for commits that touch no workflow

---

### Which spec holds the new rules?

> Five new requirements in the workflow hardening spec, and no changed requirement

**Why:** The scanner, its pin, its exceptions, the title check trigger and the Go module cooldown are rules about the credentials and the supply chain of the workflows, which is what that spec is for.

**Not chosen:**

- Also widen the cascade wiring requirement on the Dependabot cooldown to Go modules: That requirement belongs to the cascade and is named after the actions entry; a new name is a removal and an addition

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | Two slices: first the scan task with its config, its fixture tests and their CI steps; then the two fixes and the scan of the repository in CI and in task check | agent |

### How is the change cut into slices?

> Two slices: first the scan task with its config, its fixture tests and their CI steps; then the two fixes and the scan of the repository in CI and in task check

**Why:** The first slice crosses every layer on fixture trees and ends green while the repository still has its two findings. The second slice starts with a scan of the repository that is red for those two findings, and ends green.

**Not chosen:**

- One slice: Every test would be red only because the task does not exist yet, so the red check would not show the two findings that the fixes remove
