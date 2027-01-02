# Proposal

## Why

An apply sets every field that the module renders. Sometimes another program, or a person, has to decide one of them: a policy gives each app five copies, or somebody holds an image back. Until now the next apply of the CLI or the controller puts the value of the module back, and nothing on the object can prevent it.

## What Changes

- A new annotation, `opmodel.dev/unmanaged-fields`, names fields of its object that OPM leaves alone, one in each line. A field is written as Kubernetes writes it in a conflict, such as `.spec.template.spec.containers[name="shop"].image`, so a line can be copied from there.
- `fieldowner.KeepUnmanaged` returns what a frontend applies so that these fields keep the value of the cluster. It names those that differ from the module, and the lines that it cannot follow.
- `labels.AnnotationUnmanagedFields` is the key.

Out of scope: the frontends call the function in changes of their own. Until then nothing changes for a user.

## User stories

- As an instance owner, I want to name a field that OPM leaves alone, so that a value set by hand or by a policy survives a new version.
- As an instance owner, I want to copy the field from the message of `kubectl`, so that I need not learn a second way to write it.
- As an instance owner, I want to hear of a typing error in such a line, so that I do not rely on it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: the annotation, its form, and the verdict on what an apply sends.

## Enhancement

None.

## Impact

- Packages: `opm/k8s/fieldowner` and `opm/k8s/labels`. Consumers: the CLI and the controller.
- SemVer: MINOR. Names are added, none is removed or changed.
