# Proposal

## Why

Kubernetes refuses a server-side apply when somebody changed a port with `kubectl`. An entry leaves a list only when no field manager holds it. The apply adds the port of the module, `kubectl` still holds the other one, and both have the same name: `ports[1].name: Duplicate value: "http"`. No later apply gets out of that state, because the ownership only moves with an apply that goes through. The same happens when an app moved between the CLI and the controller and its first new version has another port.

## What Changes

- `opm/k8s/fieldowner` gains `TakeOverRefused`. From the live object, the rendered object and the refusal, it returns the patch of `metadata.managedFields` after which the apply goes through, and what it takes from whom.
- It gains `Kubectl`, which tells whether a field manager name is one that `kubectl` writes under.
- This change covers the refusal of a duplicate value in a list with keys, such as the port of a container or of a Service. Every other refusal gives no action.
- No existing verdict changes. The frontends use the function in changes of their own.

## User stories

- As an instance owner, I want an apply to go through after a port was changed with `kubectl`, so that I do not have to repair the object by hand.
- As an instance owner, I want what I added by hand beside it to stay, so that the repair does not undo more than it must.
- As an instance owner, I want an app that moved between the CLI and the controller to take a new port at once.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: a verdict on an apply that the API server refused.

## Enhancement

None.

## Impact

- Package: `opm/k8s/fieldowner`. Consumers: the CLI and the controller, when they adopt it.
- SemVer: it repairs a fault and goes out as a PATCH, although it adds exported names. The three products share their minor number, and a fault does not wait for the next one.
