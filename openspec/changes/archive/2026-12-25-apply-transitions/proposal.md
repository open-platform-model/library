# Proposal

## Why

Both Kubernetes frontends apply with server-side apply, and each meets the same three cases where an apply alone does the wrong thing. A workload that hands its replica count to an autoscaler drops to one replica for a moment. A key removed from a Secret that was written through stringData stays for ever. A Job that the cluster deleted after it finished is reported as missing by one frontend and as done by the other. The library also rounds a large whole number when it reads a rendered object.

## What Changes

- A new package `opm/k8s/fieldowner` judges, from the managed fields of the live object, the replica hand-over and the Secret keys a frontend removes itself.
- `opm/k8s/health` answers whether a recorded Job that is gone finished and was cleaned up.
- `opm/k8s/object` reads a rendered object with whole numbers inside int64 as int64, and offers a strict read for user values that refuses a whole number outside int64.

## User stories

- As an instance owner, I want my app to keep its replicas when I turn autoscaling on, so that it serves its load.
- As an instance owner, I want a removed secret key to leave the cluster, so that a withdrawn password is gone.
- As an instance owner, I want a finished task to stay finished, so that a migration does not run twice.
- As an instance owner, I want a large number to arrive as I wrote it, so that an id stays the same id.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: the field owner verdicts, the missing Job verdict and the exact number read.

## Enhancement

None.

## Impact

- Packages: `opm/k8s/fieldowner` (new), `opm/k8s/health`, `opm/k8s/object`.
- SemVer: additions, a MINOR release. `object.Export` now holds whole numbers as int64, where it held float64 before, as the Kubernetes API machinery does.
- Downstream: cli and opm-controller call the new verdicts in their apply paths.
