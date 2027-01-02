# Design

## Context

Both frontends write the record of an instance, `ModuleInstance`. Each has its own type for it: the controller a generated one, the CLI an unstructured object. The Kubernetes tier already holds other decisions that both have to take alike, such as the inventory and its stale set.

## Goals / Non-Goals

**Goals:** one set of rules, tested without a cluster.

**Non-Goals:** reading or writing the record, and building an instance from an entry.

## Research & Decisions

### What an entry keeps

**Options considered**:
1. The finished objects, as Helm does.
2. The module, its version and the values.

**Decision**: 2. **Rationale**: a published version never changes, so the objects can be built again from it. An entry stays small, and the controller works that way already.

### When values are the same

**Context**: the values of an entry come back from the API server, where a number can have another spelling and an empty block can be gone.
**Decision**: they are compared by meaning. Whole numbers are compared exactly, also beyond 2^53. No values and an empty object are the same.

### Which entries always stay

**Decision**: the newest one, because it says what runs, and the last one before it that was seen healthy, because it is the one that somebody wants back. Else an instance that fails again and again would push it out. It stays also when the newest one counts as healthy: an instance can answer nobody and still look healthy to Kubernetes. So with a limit of 1 the list can hold two.

### A limit of zero

**Decision**: the list is empty. It is how an operator turns remembering off and removes the values of earlier versions from the record.

## Interfaces

```go
package revisions // opm/k8s/revisions

type Restore string

type Catalog struct{ Path, Version string }

type Revision struct {
	Number        int64
	ModulePath    string
	ModuleVersion string
	Values        json.RawMessage
	AppliedAt     time.Time
	HealthyAt     time.Time // zero: never seen healthy
	RenderDigest  string
	RestoredFrom  int64 // 0: not a way back
	Catalogs      []Catalog
	Restore       Restore // "": not checked
	PackageFields []string
}

func Add(list []Revision, next Revision, limit int) []Revision
func MarkHealthy(list []Revision, at time.Time) []Revision
```

Both leave the list they get as it is, so a caller can compare it with the result to know whether there is something to write.

## Risks / Trade-offs

- [The whole list is removed with the limit 0 and begins again] -> it then counts from 1 again. Nothing refers to the old numbers any more.
