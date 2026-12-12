# Proposal

## Why

The library releases 1.0.0 soon, and its CI workflows still hold findings that a workflow scanner reports: the pull request title check runs on `pull_request_target`, Dependabot moves a Go module with no waiting time, and the docs-kit workflow is pinned by a tag with no recorded exception. No check runs a scanner today, so a fixed finding can come back unseen. The owner decided that every scanner finding is fixed before 1.0.0 and that the scanner runs on every pull request (tracker: open-platform-model/.github issue 38).

## What Changes

- The workflow scanner zizmor, at one exact version, scans the workflows and the Dependabot config through a new task, `task workflows:scan`. It runs offline. Any finding fails it.
- The required `Go tests` job installs the scanner, checks the download against a sha256 that this repo commits, runs the tests of the scanner config and scans the repository. `task check` runs the tests and the scan too.
- One config file, `.github/zizmor.yml`, holds every exception with its reason. There are two: the docs-kit workflow may be pinned by release tag, and the cascade gates workflow may run on `pull_request_target`.
- The pull request title check moves from `pull_request_target` to `pull_request`. Its types, its read-only grant and its rules for a title stay.
- Dependabot waits seven days before it proposes a new Go module version, as it does for an action.
- Not in this change: the Task version `3.x` that six workflow steps install. The scanner does not report it.

## User stories

- As the owner, I want a pull request that adds an unsafe workflow form to fail a required check, so that a fixed finding cannot come back unseen.
- As a reviewer, I want every scanner exception in one file with its reason, so that I can see what the repo accepts and why.
- As a contributor, I want one task that runs the same scan as CI, so that I see a finding before I push.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `workflow-hardening`: five added requirements. The workflow scanner runs in the required job. The scanner is pinned and checked before it runs. The scanner exceptions stand in one config file. The title check runs on `pull_request`. Dependabot waits seven days on Go modules. No existing requirement changes.

## Impact

**SemVer: no release.** No file under `opm/` changes, and no consumer of the library is affected. The commits of the build have the type `ci` or `test`, which release-please hides in this repo. No change is breaking.

**Files:** `Taskfile.yml`, `.github/zizmor.yml` (new), `.github/workflows/test.yml`, `.github/workflows/pr-title.yml`, `.github/dependabot.yml`, `.tasks/workflows-scan-test.sh` with its fixture trees (new), `AGENTS.md`, `CONTEXT.md` and `references/ci-gates.md`.

**New tool:** zizmor 1.33.1 runs in CI and in `task check`. A machine that runs `task check` needs that version on `PATH`. The install task covers linux amd64.

**Complexity (Principle VII):** the change adds one tool and about ten shell tests. The tool is the check that the owner asked for. The tests show that each rule still refuses and each exception still holds after a version bump of the tool.

**Open pull requests:** four Dependabot pull requests touch workflow files (260, 261, 263, 266). None changes a line that this change edits, and this change does not merge, close or edit them. The active change `publish-go-api-bundle` has no open task on a workflow.

**Risk:** a pull request from a fork has not run the title check on the new trigger. The design says what is known.

## Enhancement

None.
