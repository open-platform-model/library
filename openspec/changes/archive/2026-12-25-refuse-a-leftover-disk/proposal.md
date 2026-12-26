# Proposal

## Why

The guard for disks passes when the claim the new version would mount exists. An earlier forced apply can leave such a claim, empty. The app then runs on the old claim again, and the next upgrade starts it on the empty leftover.

## What Changes

- A running StatefulSet on one claim refuses a new version that would mount another, also when that other claim exists. The message says so and never says to delete that claim.

## User stories

- As an instance owner, I want a leftover disk not to pass for my data, so that a second try does not start my app empty.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: the guard for disks.

## Enhancement

None.

## Impact

- Packages: `opm/k8s/disks`, which is not released yet.
- SemVer: part of the same MINOR release.
