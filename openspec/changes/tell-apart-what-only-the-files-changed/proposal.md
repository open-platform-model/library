# Proposal

## Why

The files of an instance can set more than its values, such as a memory limit, and a module can come from a folder. Two versions with the same module, version and values can then have other objects. Today they count as one version: the good one is overwritten by the broken one, and nobody can go back to it.

## What Changes

- `SameVersion` also compares the render digest when one of the two versions is `PackageFields` or `LocalModule`. `Add`, `LastHealthy` and `LeftBehind` follow it.
- `Add` takes the result of a check into the newest entry when the same version comes again.

Who checks a version, and what a user is told, is the frontend's.

SemVer: MINOR. No signature changes, and no release has these functions yet.

Affected: `opm/k8s/revisions`. Consumers: the CLI.

## User stories

- As an operator, I want to go back from a memory limit in the files that broke the app.

## Enhancement

None.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `instance-revisions`: versions that differ only in what the files set are told apart.

## Impact

`opm/k8s/revisions`.
