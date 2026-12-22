## Context

A library release is a git tag that release-please makes. The docs bundle of a release publishes
from `refs/heads/main` only.

## Decisions

- **One workflow file for both branches.** `v1` is named explicitly, never as a pattern, so another
  branch name never gets a key. A fix to the workflows moves between the branches as a cherry-pick.
- **The line check is a job of its own** with `contents: read` and no Environment, so a refusal happens
  before any key is read. The same script runs in the required `Go tests` job against the base branch,
  after the cascade wiring step, which allows no `run:` step before it.
- **Docs bundles publish from `main` only.** A job with `actions: write` alone dispatches `docs.yml` on
  `main`.
- **The notify job keeps its condition.** It runs only when release-please made a release, and
  release-please runs on `main` and `v1` only. The wiring check values do not change.
- **The API diff needs no workflow change.** In CI its base is the base branch of the pull request.
  Only a local run assumed `origin/main`.

## Risks

- The dispatched docs run is a separate run: a failure there does not fail the release run.
- The `release` and `cascade` Environments must admit `v1`, and `v1` needs the protection of `main`,
  before its first release. These are repository settings, outside this change.
