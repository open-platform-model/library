# Proposal

## Why

The guard for disks refused to bring back an app whose StatefulSet was deleted when another disk of the volume was left over, although nothing else changed. A claim from which the user took every label was still taken for one of the instance.

## What Changes

- A caller can say that the render is the one last applied. The guard then lets a restore go on when the claim it mounts exists.
- A listed claim without the instance name label is released, whatever its other labels say.

## User stories

- As an instance owner, I want an app to come back after its StatefulSet was deleted, so that a leftover disk does not keep it down.
- As an instance owner, I want a disk I took the label off to stay, so that I do not lose its data.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: the guard for disks and the released claim.

## Enhancement

None.

## Impact

- Package: `opm/k8s/disks`, not released yet.
- SemVer: part of the same MINOR release. `disks.Input` gains one field.
