# Proposal

## Why

Somebody whose app is broken wants the last version that worked, and does not know its number. Both frontends have to choose the same one. The list also has no limit for its size: ten versions with large values can make the record too large for the API server, and then no write of the record goes through.

## What Changes

- New function `LastHealthy`: the version that a way back without a number goes to, and the versions that it passes over.
- The list keeps at most 256 KiB of values. A version whose values do not fit keeps its entry without them, and says so.
- The entry that is never dropped is the one that `LastHealthy` chooses.

SemVer: MINOR. One new function. The package is not released yet, so the change of `Add` breaks nobody.

Affected: `opm/k8s/revisions`. Consumers: the CLI and the controller.

## User stories

- As an operator, I want to go back to the last version that worked without looking for its number.

## Enhancement

None.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `instance-revisions`: which version is chosen, and the limit for the size of the list.

## Impact

`opm/k8s/revisions`.
