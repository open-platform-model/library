# Proposal

## Why

After somebody went back from a broken version, the files of the instance still hold that version. The next apply of them breaks the app again without a word, for example in a job that runs every night. A frontend has to recognize such a version before it applies it.

## What Changes

- New function `LeftBehind`: whether the version that is about to be applied is one that somebody went back from, and which entry it is.

It decides only that. Whether an apply is stopped, and how a user goes on anyway, is the frontend's.

SemVer: MINOR. One new function.

Affected: `opm/k8s/revisions`. Consumers: the CLI.

## User stories

- As an operator, I want the version that I went back from not to return by accident.

## Enhancement

None.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `instance-revisions`: a version that somebody left is recognized.

## Impact

`opm/k8s/revisions`.
