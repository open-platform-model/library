# Design

## Context

Two versions are the same when module, module version and values are. The render digest is left out on purpose: a newer catalog changes it and makes no new version.

## Goals / Non-Goals

**Goals:** a version that only the files changed has an entry of its own.

**Non-Goals:** finding out which value of such a field changed. The entry holds names only.

## Research & Decisions

### How two such versions are told apart

**Options considered**:
1. By the names of the fields. A memory limit that goes from 64Mi to 1Mi has the same name.
2. By the render digest, when one of the two is `PackageFields` or `LocalModule`.

**Decision**: 2. **Rationale**: it sees every change. A newer catalog then gives such an instance a further entry too, which costs a place in the list and nothing else. An instance without such fields is not touched by this.

### One rule for all functions

**Decision**: the rule is a part of `SameVersion`. **Rationale**: else `Add` would keep the good version and `LastHealthy` would pass over it as the one that runs.

### The check comes later than the entry

An entry of an earlier release has no check. When the same version comes again with one, the entry takes it. An entry that is `TooLarge` stays so.
