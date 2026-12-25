# Proposal

## Why

A StatefulSet gets a disk either from a claim that its pod template mounts by name or from a claim template. A new version of an app can change from one to the other. A forced apply then replaces the StatefulSet, and the app starts on a new, empty disk and is Ready, while its data stays on the old claim or is pruned with it. Both Kubernetes frontends need the same refusal before the first write.

## What Changes

- A new package `opm/k8s/disks` judges, from the rendered objects, the live StatefulSets and the claims a frontend has read, which volumes would leave their data behind, and words the refusal.
- `opm/k8s/labels` names the component name label and the volume label.

## User stories

- As an instance owner, I want an upgrade that would start my app on an empty disk to be refused, so that my data is not lost.
- As an instance owner, I want the refusal to say how to keep the data, so that I can finish the upgrade.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: the guard for disks.

## Enhancement

None.

## Impact

- Packages: `opm/k8s/disks` (new), `opm/k8s/labels`.
- SemVer: additions, a MINOR release.
- Downstream: cli and opm-controller call the guard in their apply paths. They need to list and get PersistentVolumeClaims.
