# Proposal

## Why

A duplicate name is not the only refusal that a change with `kubectl` leaves behind. A variable that was pointed to a Secret then has a value and a source. A volume then has two sources, and a probe two kinds. A mount can name a volume that the new version no longer has, and two ports of a Service need names that they do not have. In each case another field manager holds what the render replaced, and no later apply goes through.

## What Changes

- `TakeOverRefused` answers these refusals too, with the same types and the same limits.
- It takes only the entry or the field that is in the way. What else was added by hand to the same container, volume or variable stays.
- A refusal that names two values which both may be meant, such as a request above a limit, still gives no action.

## User stories

- As an instance owner, I want an apply to go through after a variable, a volume, a mount or a probe was changed with `kubectl`, so that I do not have to repair the object by hand.
- As an instance owner, I want a limit that I set by hand to stay, and to be told that it is in the way.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `kubernetes-tier`: further refusals that a takeover answers.

## Enhancement

None.

## Impact

- Package: `opm/k8s/fieldowner`. No exported name changes.
- SemVer: PATCH, in the same release as the takeover of a duplicate entry.
