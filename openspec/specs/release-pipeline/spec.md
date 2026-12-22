# release-pipeline Specification

## Purpose
Defines what the library's release automation guarantees to downstream repos: a release never
ships a dev, pseudo-version or replaced pin, each release run publishes whether it released and
under which tag, and only changes a consumer can observe cut a release.

## Requirements

### Requirement: Release job publishes its outcome

The release workflow's release-please job SHALL expose the job outputs `releases_created` and
`tag_name`, taken from the release-please step, so a later job in the same workflow can act only
when a release was really cut and can name its tag.

Source: workspace RELEASING.md, section "The cascade".

#### Scenario: A release is cut

- **WHEN** a merged release PR makes release-please tag a new library version
- **THEN** the job output `releases_created` SHALL be `true` and `tag_name` SHALL be the new tag,
  for example `v1.0.0-beta.2`

#### Scenario: No release is cut

- **WHEN** a push to `main` only opens or updates the release PR
- **THEN** the job output `releases_created` SHALL NOT be `true`

### Requirement: Only consumer-visible commit types cut a release

The release configuration SHALL treat `feat`, `fix`, `perf`, `revert`, `deps` and `refactor` as
releasing types, and SHALL hide `docs`, `test`, `ci`, `build` and `chore`, so a range of commits
that holds only hidden types opens no release PR. `refactor` SHALL stay visible so library
rewrites reach downstream repos early.

Source: workspace RELEASING.md, section "Pin classes".

#### Scenario: Docs-only commits

- **WHEN** every commit on `main` since the last release has type `docs`
- **THEN** release-please SHALL NOT open or update a release PR for them

#### Scenario: Refactor still releases

- **WHEN** a `refactor` commit lands on `main`
- **THEN** release-please SHALL open or update the release PR and list the commit under
  "Code Refactoring"

### Requirement: The library's CI runs a release-pin check on every release PR
The library's CI SHALL run a release-pin check on every release PR, identified by a branch name (`github.head_ref`, falling back to `github.ref_name`) that starts with `release-please--`.
**Source**: workspace RELEASING.md, section "Gates" (G1).

#### Scenario: Ordinary PR is not gated

- **WHEN** a PR whose branch does not start with `release-please--` carries a dev pin
- **THEN** the release-pin step SHALL be skipped and SHALL NOT fail the `Go tests` check

### Requirement: The release-pin check fails the Go tests check on a replace directive, an OPM Go pseudo-version or a dev CUE pin
The release-pin check SHALL fail the PR's `Go tests` check when the PR head carries any of:
- a `replace` directive in `go.mod`;
- a requirement on a `github.com/open-platform-model/*` Go module at a Go pseudo-version;
- a CUE dependency pin whose version contains `-0.dev.` in any tracked `cue.mod/module.cue`.
**Source**: workspace RELEASING.md, section "Gates" (G1).

#### Scenario: Replace directive on a release PR

- **WHEN** a release PR's `go.mod` carries a `replace` directive
- **THEN** the release-pin step SHALL fail and its output SHALL print the replace directive

#### Scenario: OPM Go module at a pseudo-version

- **WHEN** a release PR's `go.mod` requires a `github.com/open-platform-model/*` module at a
  version such as `v1.0.1-0.20261001120000-abcdef123456`
- **THEN** the release-pin step SHALL fail and SHALL name that module and version

#### Scenario: Third-party pseudo-versions are allowed

- **WHEN** a release PR's `go.mod` requires a module outside `github.com/open-platform-model/`
  at a pseudo-version (as `cuelabs.dev/go/oci/ociregistry` is today)
- **THEN** the release-pin step SHALL NOT fail on that requirement

#### Scenario: Dev CUE pin in a cue.mod

- **WHEN** a tracked `cue.mod/module.cue` pins a dependency at a version containing `-0.dev.`
- **THEN** the release-pin step SHALL fail and SHALL print the file and line

### Requirement: The release-pin check fails the Go tests check on a dev core literal in Go source or a tracked cue.mod/local-module.cue
The release-pin check SHALL fail the PR's `Go tests` check when the PR head carries any of:
- a quoted version literal containing `-0.dev.` in a non-test Go source file under `opm/` (the shipped default core pin lives there);
- a tracked `cue.mod/local-module.cue` anywhere in the repository.
**Source**: workspace RELEASING.md, section "Gates" (G1).

#### Scenario: Dev core pin in the shipped default

- **WHEN** a non-test Go file under `opm/` carries a quoted version literal containing
  `-0.dev.`, such as a default core module `"opmodel.dev/core@v2.0.1-0.dev.3"`
- **THEN** the release-pin step SHALL fail and SHALL print the file and line

#### Scenario: Tracked CUE local replacement

- **WHEN** a file named `cue.mod/local-module.cue` is tracked anywhere in the repository
- **THEN** the release-pin step SHALL fail and SHALL print its path

### Requirement: The release-pin check names every offending file and line or module
On failure the release-pin check SHALL name every offending file and line or module.
**Source**: workspace RELEASING.md, section "Gates" (G1).

#### Scenario: The failing check names each offender

- **WHEN** the release-pin check fails
- **THEN** it names every offending file and line or module

### Requirement: The release-pin check runs as a step of the Go tests job
The release-pin check SHALL run as a step of the existing `Go tests` job, not as a job of its own, so it can never be reported as skipped while the job passes.
**Source**: workspace RELEASING.md, section "Gates" (G1).

#### Scenario: Clean release PR passes

- **WHEN** a release PR's head has no replace directive, no OPM Go pseudo-version, no `-0.dev.`
  pin and no tracked `cue.mod/local-module.cue`
- **THEN** the release-pin step SHALL succeed and the `Go tests` check SHALL depend only on the
  test results

### Requirement: The release-pin check is runnable locally through the Taskfile
The same check (Requirement: The library's CI runs a release-pin check on every release PR) SHALL be runnable locally through the Taskfile.
**Source**: workspace RELEASING.md, section "Gates" (G1).

#### Scenario: The check runs locally through the Taskfile

- **WHEN** a developer runs the release-pin check through the Taskfile
- **THEN** the check runs locally

### Requirement: The release workflow has a notify-downstream job that runs cascade-notify with the release tag
The release workflow SHALL have a job `notify-downstream`, the last job of the workflow, that runs the org's `cascade-notify` composite action, pinned to the library's `.github` `main` SHA, with the tag the release-please job reports in `tag_name`.
**Source**: workspace `RELEASING.md`, sections "Notify after publish" and "repository_dispatch"; owner decision 24; Phase 3 wiring contract (version 3.1) §4.6 and §10.1 items 1 and 9.

#### Scenario: A release is cut

- **WHEN** a merged release PR makes release-please tag `v1.0.0-beta.5` and `CASCADE_NOTIFY` is unset
- **THEN** `notify-downstream` runs after the release-please job in the `cascade` Environment and runs `cascade-notify` with `tag: v1.0.0-beta.5`

### Requirement: The notify-downstream job depends on the release-please job only and runs only for a release with CASCADE_NOTIFY not off
The `notify-downstream` job SHALL depend on the release-please job only, SHALL run only when that job's `releases_created` output is `true` and the repo variable `CASCADE_NOTIFY` is not `off`, SHALL run on `ubuntu-latest` with a 20-minute timeout, and SHALL be granted only `contents: read`.
**Source**: workspace `RELEASING.md`, sections "Notify after publish" and "repository_dispatch"; owner decision 24; Phase 3 wiring contract (version 3.1) §4.6 and §10.1 items 1 and 9.

#### Scenario: No release is cut

- **WHEN** a push to `main` only opens or updates the release PR
- **THEN** `notify-downstream` is skipped

#### Scenario: Notify is switched off

- **WHEN** a release is cut while the repo variable `CASCADE_NOTIFY` is `off`
- **THEN** `notify-downstream` is skipped and no dispatch is sent

### Requirement: Only the caller-owned notify-downstream job reads the cascade App key
`secrets.CASCADE_APP_PRIVATE_KEY`: the key SHALL be read only in the caller-owned `notify-downstream` job, which declares `environment: cascade` and passes `secrets.CASCADE_APP_PRIVATE_KEY` only as the `private-key` input of the SHA-pinned cascade action, with `vars.CASCADE_APP_CLIENT_ID` as `client-id`; that job SHALL have exactly that one step, no checkout or `run:` of its own, and no `env:`, `container:` or `services:`; no reusable call SHALL pass `secrets:` or `secrets: inherit`.
**Source**: workspace `RELEASING.md`, sections "Notify after publish" and "repository_dispatch"; owner decision 24; Phase 3 wiring contract (version 3.1) §4.6 and §10.1 items 1 and 9.

#### Scenario: The key is passed only to the cascade action

- **WHEN** the `notify-downstream` job reads `secrets.CASCADE_APP_PRIVATE_KEY`
- **THEN** it passes the key only as the `private-key` input of the SHA-pinned cascade action, the job has exactly that one step, and no reusable call passes `secrets:` or `secrets: inherit`

### Requirement: The documentation-bundle job does not gate the notify-downstream job
The documentation-bundle job SHALL NOT gate the `notify-downstream` job.
**Source**: workspace `RELEASING.md`, sections "Notify after publish" and "repository_dispatch"; owner decision 24; Phase 3 wiring contract (version 3.1) §4.6 and §10.1 items 1 and 9.

#### Scenario: The docs bundle fails

- **WHEN** a release is cut and the `publish-docs` job fails
- **THEN** `notify-downstream` still runs, because it does not depend on `publish-docs`

### Requirement: Which repos notify-downstream dispatches to and the Go proxy wait are the action's behaviour
Which repos `notify-downstream` dispatches to, and the Go proxy wait before it does, SHALL be the action's behaviour, not the library's.
**Source**: workspace `RELEASING.md`, sections "Notify after publish" and "repository_dispatch"; owner decision 24; Phase 3 wiring contract (version 3.1) §4.6 and §10.1 items 1 and 9.

#### Scenario: Dispatch targets and the Go proxy wait belong to the action

- **WHEN** `notify-downstream` dispatches after a release
- **THEN** which repos it dispatches to, and the Go proxy wait before it does, are the action's behaviour, not the library's

### Requirement: Every job that reads RELEASE_APP_PRIVATE_KEY declares the release Environment
Every job that reads `RELEASE_APP_PRIVATE_KEY` SHALL declare `environment: release`, the Environment whose deployment branch policy admits `main` and `v1` only, and no other job SHALL read it. Today that is the release workflow's release-please job, which SHALL run only on the ref `refs/heads/main` or `refs/heads/v1` and SHALL be granted no `GITHUB_TOKEN` permission (`permissions: {}`), since it acts with the App token alone.
**Source**: owner selection 29; security pass finding GOV-2.

#### Scenario: A workflow on another branch reaches for the key

- **WHEN** a workflow run on a branch other than `main` and `v1` runs a job that declares `environment: release`
- **THEN** the Environment's branch policy refuses the job before any step reads the key

#### Scenario: The secret is not yet in the Environment

- **WHEN** the owner has not yet stored `RELEASE_APP_PRIVATE_KEY` in the `release` Environment
- **THEN** the job reads the organization secret of the same name and the release still runs

#### Scenario: The organization secret still reaches the library

- **WHEN** the organization secret `RELEASE_APP_PRIVATE_KEY` still lists this repository, whether or not the `release` Environment holds the key
- **THEN** a workflow on any branch that does not declare the Environment can still read the organization secret, so the Environment gate closes only once the owner removes this repository from the organization secret or deletes it

### Requirement: The release workflow declares no workflow-level permissions and the release-please job mints a narrow App token
The release workflow SHALL declare `permissions: {}` at the workflow level, so each of its jobs carries only its own grants. The release-please job SHALL mint the App token for this repository only (`owner`, `repositories`) with `contents: write` and `pull-requests: write` and no other permission, rather than every permission the App's installation holds.
**Source**: owner selection 29; security pass finding GOV-2.

#### Scenario: A release run on main

- **WHEN** a push to `main` runs the release workflow
- **THEN** the release-please job runs in the `release` Environment, mints the App token and opens, updates or releases the release PR as before

### Requirement: The library releases from main and from v1
The release workflow SHALL trigger on a push to `main` and to `v1`, with the same file on both, and SHALL name `v1` as a branch and use no branch pattern. The workflows that hold the required checks of a pull request SHALL also run on a push to `v1`. The docs edge build SHALL stay on `main`.

#### Scenario: A push to v1
- **WHEN** a commit lands on `v1`
- **THEN** the release, test, lint and CUE workflows run, and no edge docs bundle is published

#### Scenario: A pull request into v1
- **WHEN** a pull request targets `v1`
- **THEN** the checks `Go tests` and `OpenSpec` report on it

### Requirement: A release line job refuses a version the branch may not release
`release.yml` SHALL run a `release-line` job before release-please, with `contents: read` and no Environment, that runs the release line script with the branch of the run. The `release-please` job SHALL need it. A branch `v<major>` SHALL release versions of its major only, and any other branch SHALL release no major that a branch `v<major>` holds.

#### Scenario: v1 refuses the next major
- **WHEN** a push to `v1` carries an untagged `2.0.0` in `.release-please-manifest.json`
- **THEN** the `release-line` job fails, release-please is skipped and no tag is made

#### Scenario: main refuses a major that has a branch
- **WHEN** the branch `v1` exists and a push to `main` carries an untagged `1.0.1` in the manifest
- **THEN** the `release-line` job fails and no tag is made

#### Scenario: main proposes a version that v1 released
- **WHEN** `v1.0.1` is tagged on `v1` and a push to `main` carries `1.0.1` in the manifest
- **THEN** the `release-line` job fails, because the tag is not in the history of `main`

### Requirement: The release line check runs on every pull request in the Go tests job
The `Go tests` job SHALL run the release line script on a pull request with the base branch, passed through `env:`, and SHALL run the tests of the script. The tests SHALL also run through the Taskfile and in `task check`.

#### Scenario: A release pull request of the wrong major
- **WHEN** a pull request into `v1` writes `2.0.0` to the manifest
- **THEN** the `Go tests` check fails

### Requirement: release-please works on the branch of the run
The release-please step SHALL set `target-branch` to the branch of the run, with the same configuration and manifest files on `main` and `v1`.

#### Scenario: A releasable commit on v1
- **WHEN** a releasable commit lands on `v1`
- **THEN** release-please opens or updates a release PR with base `v1`

### Requirement: The docs bundle of a v1 release is started on main
A release on `main` SHALL publish its docs bundle in the release run. A release on `v1` SHALL start the docs workflow on `main`, in release mode with its tag, from a job that checks out nothing and holds `actions: write` alone.

#### Scenario: A release on v1
- **WHEN** release-please makes a release on `v1`
- **THEN** the publish job is skipped and the docs workflow is dispatched on `main` with `mode=release` and the tag

#### Scenario: A release on main
- **WHEN** release-please makes a release on `main`
- **THEN** the release run publishes the bundle and dispatches no docs workflow
