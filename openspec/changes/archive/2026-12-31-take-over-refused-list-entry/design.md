# Design

## Context

The frontends send a dry run of every object before the first write and stop on a refusal. The takeover therefore has to happen between the refusal and a second dry run. The library names the action, and the frontend performs it (ADR-008, ADR-011).

## Research & Decisions

### What is taken over

**Context**: a takeover before the validation is not undone when the apply is then refused for another reason.
**Explored**: Flux can take over every field of a named manager before its dry run. It leaves that off by default for this reason.
**Decision**: the function MUST take only the entries that collide with a rendered one, and only when every cause of the refusal is answered that way.
**Rationale**: such an entry is one that the render does not have. Moving its ownership changes no value, and everything else that was added by hand stays.

### Whose entries

**Context**: a program that writes its value again and again would fight with each apply.
**Decision**: the caller passes a function over the manager name. Entries of the OPM runtimes in `Managers` are always taken. When a manager that is not allowed holds the same entry too, or a field in it, there is no action.
**Rationale**: with a second holder of the entry the apply would stay refused, and a field in the entry would go away with it. A caller that wants to name it asks again with a function that allows every manager.

### Where it moves

**Decision**: into the Apply entry of the manager that applies, created when it is absent. The next apply of that manager then drops what it no longer renders. When that entry is of another API version, there is no action, because the two field sets cannot be joined.

### How the field sets are read

**Decision**: as JSON maps, as in the verdicts that exist. The lint rules keep `sigs.k8s.io/structured-merge-diff` out of this tier.

## Interface

```go
func TakeOverRefused(in TakeoverInput) (Takeover, bool)
func Kubectl(manager string) bool

type TakeoverInput struct {
	Input
	Owner   string
	Refusal error
	From    func(manager string) bool
}

type Takeover struct {
	Patch  []byte
	Fields []TakenField
}

type TakenField struct{ Manager, Field string }
```

The patch is a JSON merge patch that holds `metadata.resourceVersion`, `metadata.uid` and `metadata.managedFields`, so it applies only to the object that was read.
