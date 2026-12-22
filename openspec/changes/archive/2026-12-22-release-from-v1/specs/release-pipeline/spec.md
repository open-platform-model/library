## ADDED Requirements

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

## MODIFIED Requirements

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
