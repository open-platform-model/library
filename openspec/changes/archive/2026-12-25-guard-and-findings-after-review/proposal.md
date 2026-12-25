# Proposal

## Why

A review found three gaps before release. A finding could list a value of the user, a secret one too, as an accepted choice. The guard for disks could refuse over a claim of another tool and offer to delete it. It let an app start on a leftover disk once its StatefulSet was deleted.

## What Changes

- A finding lists no arm of a choice and no bound of a function error that it cannot prove to be the schema's.
- The guard refuses with and without a live StatefulSet, also when the new claim exists, and with none counts only claims with the instance label.
- A delete command is given only for a claim with the instance label, one line for each claim.

## User stories

- As an instance owner, I want no error to show my secret, so that I can share the error.
- As an instance owner, I want OPM to offer to delete only its own claims, so that I do not lose the data of another app.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: the guard for disks.
- `error-findings`: what a finding shows.

## Enhancement

None.

## Impact

- Packages: `opm/k8s/disks`, `opm/errors`, neither change released yet.
- SemVer: part of the same MINOR release. `disks.Move` gains two fields.
