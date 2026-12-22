## Why

The frontends need fixes and minors for library `1.x` after `main` holds the next major. The release
workflow and the checks of a pull request assume that `main` is the only release branch.

## What Changes

- `release.yml` releases from `main` and from a long-lived branch `v1`, with the same file.
- A release line check refuses a version that a branch may not release, on pull requests and before
  release-please.
- A release on `v1` starts the docs bundle on `main`.
- `cue.yml`, `lint.yml` and `test.yml` also run on a push to `v1`.
- A local `task api:diff` can name `v1` as its base branch.
- The cascade receiver and the docs edge build stay on `main`.

The branch `v1` is not cut by this change.

## User stories

- As an embedder of library `1.x`, I want fixes after the next major starts, so that I can upgrade
  without a break.
- As a maintainer, I want a release of the wrong major refused before its tag, so that no immutable
  tag has to be worked around.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `release-pipeline`: the two release branches, the release line check, the branch release-please
  works on, the docs bundle of a `v1` release, and the branches of the `release` Environment.
- `api-diff-check`: the base branch of a local run.

## Impact

**SemVer: no change to `opm/`; the change releases nothing.** No exported identifier, signature or
behaviour changes. Downstream consumers need no change.

## Enhancement

None.
