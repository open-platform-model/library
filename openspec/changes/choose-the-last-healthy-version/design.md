# Design

## Context

`Add` keeps the list, and `MarkHealthy` notes when a version was seen healthy. An entry with `RestoredFrom` is a way back.

## Goals / Non-Goals

**Goals:** one rule for the version that somebody in a hurry wants, and a list that always fits into the record.

**Non-Goals:** building that version, and refusing one that cannot be built.

## Research & Decisions

### Which version is the last healthy one

**Decision**: the newest entry that was seen healthy, without the version that runs now and without those that somebody went back from.
**Rationale**: a broken app can look healthy to Kubernetes, for example when it listens on another port than its Service. Without the last condition, a second way back would go forward to the version that was just left.

### When a version was left

**Decision**: a version was left when the entry right after its latest one is a way back. **Rationale**: nothing more has to be stored. When somebody applies a left version again on purpose, it has a later entry, and that one counts. An entry whose follower was dropped does not count as left, because nobody can tell.

### A limit for the values

**Options considered**:
1. A limit for the whole entry, as the API server counts it.
2. A limit for the values alone.

**Decision**: 2, 256 KiB for the whole list. **Rationale**: everything else in an entry is small, and a record can have about 1.4 MB, which also holds the values of today and the inventory.

### When even two entries do not fit

**Decision**: the newest one loses its values and is marked `TooLarge`. **Rationale**: its values also stand in the spec of the record while it runs, and the last healthy one is the one that somebody will want. Without values, two entries are compared by their render digest.

## Interfaces

```go
// LastHealthy returns where a way back without a number goes, and the entries
// between that one and the newest, which it passes over, newest first.
func LastHealthy(list []Revision) (target Revision, skipped []Revision, ok bool)
```

## Risks / Trade-offs

- [A healthy version with values above the limit is superseded] -> it is the last healthy one and has no values, so a frontend has to refuse it and ask for a number.
