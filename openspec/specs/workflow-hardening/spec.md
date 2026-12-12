# workflow-hardening Specification

## Purpose
Defines what the library's GitHub Actions workflows guarantee about the credentials they hold:
explicit least-privilege token grants, no write token or persisted credential for code a PR
runs, CI tools pinned to a committed checksum, and code-owner review of the release and cascade
files.

## Requirements

### Requirement: Third-party CI tools are pinned and checksum-verified

A CI step that downloads a tool binary SHALL name an exact version and SHALL verify the download against a sha256 committed in this repository before running anything from it; no step SHALL pipe a script fetched from a mutable ref into a shell. Source: security pass, governance review missed item 1.

#### Scenario: The lint job installs golangci-lint

- **WHEN** the lint job installs golangci-lint
- **THEN** it downloads the v2.8.0 linux-amd64 release archive over HTTPS, checks it with `sha256sum -c` against the committed digest, and only then extracts and runs it

#### Scenario: The download does not match

- **WHEN** the downloaded archive's sha256 differs from the committed digest
- **THEN** the step fails before extraction and `task lint` does not run

### Requirement: Release and cascade files need a code owner's review

The repository SHALL carry `.github/CODEOWNERS` naming the repository owners for `/.github/`, `/.tasks/`, `/Taskfile*.yml`, `/release-please-config.json`, `/.release-please-manifest.json` and `/.cascade-frozen`, so the `main` ruleset's code-owner review applies to every change of the workflows, the cascade task, the Taskfiles, the release configuration and the cascade freeze list. Source: owner selection 28.

#### Scenario: A PR edits a workflow

- **WHEN** a pull request changes a file under `.github/workflows/`
- **THEN** GitHub requests a review from the code owners of `/.github/`

#### Scenario: A PR edits only library code

- **WHEN** a pull request changes only files under `opm/`
- **THEN** no code-owner review is required by this file

### Requirement: Every workflow declares permissions at the workflow level and no pull_request job holds a write grant
Every workflow file under `.github/workflows/` SHALL declare `permissions:` at the workflow level, either `{}` or read-only grants, and a job that needs more SHALL declare its own grants, naming only what its steps use. No job that runs on `pull_request` SHALL hold a write grant.
**Source**: owner selection 30; security pass findings N4 and GOV-3.

#### Scenario: The repo default token becomes read-only

- **WHEN** the repository's default workflow permissions are set to read-only
- **THEN** every workflow still runs as before, because none relies on the default grant

#### Scenario: A same-repo PR runs the tests

- **WHEN** a pull request from a branch in this repository, such as `deps/cascade`, runs `Go tests`, `golangci-lint` or `Validate CUE modules`
- **THEN** the job holds a `contents: read` token and `.git/config` carries no credential

### Requirement: Every checkout step sets persist-credentials false
Every checkout step in this repository's workflow files SHALL set `persist-credentials: false`, since none of their later steps fetches or pushes through the checkout's remote. (A reusable workflow called from another repository, such as docs-kit's `publish.yml`, owns its own checkouts.)
**Source**: owner selection 30; security pass findings N4 and GOV-3.

#### Scenario: A checkout does not persist credentials

- **WHEN** a workflow of this repository runs a checkout step
- **THEN** the step sets `persist-credentials: false`, since none of the later steps fetches or pushes through the checkout's remote

### Requirement: The workflow scanner runs in the required job of every pull request and a finding fails it
`task workflows:scan` SHALL scan the workflows and the Dependabot config of a tree with the workflow scanner, offline, and SHALL fail on any finding. The required `Go tests` job SHALL run it on the repository on every pull request and every push to `main`, after the tests of the scanner config. `task check` SHALL run both.
**Source**: the hardening pass before 1.0.0, tracker issue 38 of the org `.github` repository.

#### Scenario: An action pinned by a tag is refused

- **WHEN** `task workflows:scan` scans a tree whose workflow uses `actions/checkout` at a tag
- **THEN** the task fails, and its output names the audit `unpinned-uses` and the workflow file

#### Scenario: A dangerous trigger is refused

- **WHEN** `task workflows:scan` scans a tree whose workflow, in a file not named `cascade-gates.yml`, runs on `pull_request_target`
- **THEN** the task fails, and its output names the audit `dangerous-triggers` and the workflow file

#### Scenario: A Dependabot entry with no cooldown is refused

- **WHEN** `task workflows:scan` scans a tree whose `.github/dependabot.yml` holds an entry with no `cooldown`
- **THEN** the task fails, and its output names the audit `dependabot-cooldown` and the file

#### Scenario: The repository has no finding

- **WHEN** `task workflows:scan` scans the repository
- **THEN** the task passes

#### Scenario: The required job installs the scanner and runs the scanner tests

- **WHEN** the `test` job of `.github/workflows/test.yml` is read
- **THEN** after the step "Verify the cascade wiring" it holds a step that runs `task workflows:scan:install` and, after that step, a step that runs `task workflows:scan:test`

#### Scenario: The required job scans the repository

- **WHEN** the `test` job of `.github/workflows/test.yml` is read
- **THEN** after the step that runs `task workflows:scan:test` it holds a step that runs `task workflows:scan`

#### Scenario: The check task runs the scanner tests and the scan

- **WHEN** the `check` task of `Taskfile.yml` is read
- **THEN** it runs the tasks `workflows:scan:test` and `workflows:scan`

### Requirement: The workflow scanner is pinned in Taskfile.yml and checked before it runs
`Taskfile.yml` SHALL hold the one pin of the workflow scanner: its exact version, and the sha256 of its release archive for linux amd64. `task workflows:scan:install` SHALL download that archive and SHALL refuse it, before it extracts anything, when its sha256 differs from the pin. `task workflows:scan` SHALL refuse to scan when the scanner on `PATH` is not the pinned version.
**Source**: the requirement "Third-party CI tools are pinned and checksum-verified" of this capability.

#### Scenario: The downloaded archive matches the pin

- **WHEN** `task workflows:scan:install` gets an archive whose sha256 equals the pin
- **THEN** the task passes, and the target folder holds the scanner binary

#### Scenario: The downloaded archive does not match the pin

- **WHEN** `task workflows:scan:install` gets an archive whose sha256 differs from the pin
- **THEN** the task fails, and the target folder holds no scanner binary

#### Scenario: The scanner on PATH is another version

- **WHEN** `task workflows:scan` runs and the scanner on `PATH` reports another version than the pin
- **THEN** the task fails before it scans, and its message names `task workflows:scan:install`

### Requirement: Every scanner exception stands in one config file with its reason
`.github/zizmor.yml` SHALL hold every exception of the workflow scanner, each with its reason in a comment, and no workflow SHALL carry an ignore comment of the scanner. It SHALL hold exactly two: a `uses:` of `open-platform-model/docs-kit` may name a ref that is not a commit SHA, and `cascade-gates.yml` may run on `pull_request_target`.
**Source**: the owner's decision of 2026-12-11 on the docs-kit pin; the requirement on `cascade-gates.yml` in `cascade-wiring`.

#### Scenario: The docs-kit workflow at a release tag is accepted

- **WHEN** `task workflows:scan` scans a tree whose workflow calls `open-platform-model/docs-kit/.github/workflows/publish.yml` at a release tag
- **THEN** the task passes

#### Scenario: The cascade gates trigger is accepted

- **WHEN** `task workflows:scan` scans a tree whose workflow file `cascade-gates.yml` runs on `pull_request_target`
- **THEN** the task passes

#### Scenario: The config holds no other exception

- **WHEN** `.github/zizmor.yml` is read
- **THEN** its rules are the pin policy `ref-pin` for `open-platform-model/docs-kit/*` and the ignore of `dangerous-triggers` for `cascade-gates.yml`, and nothing else

#### Scenario: No workflow carries an ignore comment

- **WHEN** the files under `.github/workflows/` are searched for `zizmor: ignore`
- **THEN** no line matches

### Requirement: The pull request title check runs on pull_request
`.github/workflows/pr-title.yml` SHALL run on `pull_request` with the types `opened`, `edited`, `reopened` and `synchronize`, SHALL have no other trigger, and SHALL hold only the grant `pull-requests: read`. It SHALL check out no code.
**Source**: the hardening pass before 1.0.0, tracker issue 38 of the org `.github` repository.

#### Scenario: The title check has one trigger

- **WHEN** `.github/workflows/pr-title.yml` is read
- **THEN** its only trigger is `pull_request` with the types `opened`, `edited`, `reopened` and `synchronize`, its workflow permissions are `pull-requests: read` only, and no step of it is a checkout

### Requirement: Dependabot waits seven days on Go modules
`.github/dependabot.yml` SHALL give the `gomod` entry a cooldown of 7 days.
**Source**: the hardening pass before 1.0.0, tracker issue 38 of the org `.github` repository.

#### Scenario: The Go module entry has a cooldown

- **WHEN** `.github/dependabot.yml` is read
- **THEN** the `gomod` entry holds `cooldown` with `default-days: 7`
