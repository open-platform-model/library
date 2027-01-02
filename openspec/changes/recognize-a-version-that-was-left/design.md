# Design

## Context

`LastHealthy` already knows when a version was left: the latest entry of that version has a way back right after it.

## Goals / Non-Goals

**Goals:** the same rule for the version that is not chosen and for the one that is not applied again by accident.

**Non-Goals:** a version whose entry was dropped from the list. Nobody can recognize it.

## Research & Decisions

### What is compared

**Options considered**:
1. The render digest. A newer catalog alone changes it, and the broken version would return.
2. Module, module version and values.

**Decision**: 2. When the files of the instance set fields beside the values, `Restore` is `PackageFields`, and the digest has to be equal too. **Rationale**: any change that somebody makes in the files has to go through, and a change of such a field shows only in the digest.

### How long a version counts as left

**Decision**: until somebody applies it again. **Rationale**: that is then a new entry without a way back after it. Another version in between changes nothing: the files can come back to the broken one by accident later too.

## Interfaces

```go
// LeftBehind reports the revision that somebody went back from, when next is
// the same version and does not run already.
func LeftBehind(list []Revision, next Revision) (left Revision, ok bool)
```
