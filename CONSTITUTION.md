# Open Platform Model Library Constitution

## Purpose

This document is the reader-friendly reference for the principles that shape the design, implementation, validation, and change management of the OPM library. The library is governed by the normative constitutional source in `openspec/config.yaml`.

The library is the **kernel** of OPM. It provides the generic, reusable building blocks for loading, processing, validating, and rendering OPM `#Module`s. When the schema describes `#Workflow` and `#Lifecycle`, the library plans them and never runs them: it emits a plan and advances it one step per call, while the caller performs every action and owns the run state ([ADR-008](adr/008-kernel-plans-caller-runs.md)). Every implementation of OPM — the CLI, the controller, and any future runtime — depends on this library and inherits its behavior. The principles below are written with that responsibility in mind.

## Design Principles

| # | Principle | Summary |
| ---- | --------- | ------- |
| **I** | [Kernel Neutrality & Determinism](#i-kernel-neutrality--determinism) | The library makes no runtime assumptions and behaves deterministically given its inputs |
| **II** | [Type Safety First](#ii-type-safety-first) | Inputs are validated at load time; strong Go and CUE types over open-ended data |
| **III** | [Separation of Concerns](#iii-separation-of-concerns) | Focused packages in three tiers: the kernel, the opt-in helper tier, and the Kubernetes tier beside the kernel |
| **IV** | [Composability via Stable Contracts](#iv-composability-via-stable-contracts) | `opm/` exposes a stable public API consumed by every OPM implementation |
| **V** | [CUE-Native Module Resolution](#v-cue-native-module-resolution) | The library owns CUE module and OCI plumbing on behalf of all downstream implementations |
| **VI** | [Semantic Versioning & Public API Discipline](#vi-semantic-versioning--public-api-discipline) | SemVer is contractual; downstream consumers depend on it |
| **VII** | [Simplicity & YAGNI](#vii-simplicity--yagni) | New abstractions must be justified by a real downstream need |
| **VIII** | [Mergeable Sections](#viii-mergeable-sections-iterative--incremental-delivery) | Every section ends green and commits; every merge leaves `main` releasable |

---

### I. Kernel Neutrality & Determinism

The library is consumed by many downstream implementations (CLI, controller, future runtimes). It MUST NOT assume a particular runtime, process model, or operator persona.

- No global mutable state; no package-level singletons that hide behavior
- No `os.Exit`, no direct logging output, no shell invocation
- No hidden environment lookups; configuration arrives explicitly through function arguments
- Loading, parsing, and rendering MUST be deterministic given identical inputs
- Any I/O (filesystem, registry, network) MUST live at the edges of the library and accept caller-supplied configuration

If logging is needed, the library MUST accept a logger from the caller (via parameter or `context.Context`). The library MUST NOT decide on its own when to write to stdout, stderr, or a file.

This neutrality is what allows the same kernel to power a CLI, a Kubernetes controller, and any future implementation without surprising any of them.

Kubernetes as a target platform is not a runtime assumption in this sense. The `opm/k8s/` tier speaks Kubernetes vocabulary, but it performs no cluster I/O, runs no loop and assumes no process model, and the kernel itself imports no Kubernetes package ([ADR-011](adr/011-kubernetes-tier-beside-the-kernel.md)).

---

### II. Type Safety First

All inputs into the library MUST be validated at load time. Invalid modules, releases, providers, or configuration MUST be rejected before processing or rendering begins.

- Validate in order: input types -> CUE schema -> module/release semantics -> render
- Use CUE for schema-level validation
- Prefer concrete Go types over `interface{}` / `any`
- `any` is acceptable only at genuine open-ended boundaries (for example, raw CUE values or rendered manifest payloads)
- Fail early so downstream implementations receive actionable errors before side effects occur

```text
inputs -> schema -> semantics -> render
```

---

### III. Separation of Concerns

The library MUST preserve clear package boundaries. Each package owns a single responsibility:

- `opm/schema/` — OPM core schema loader (`OCILoader`, per-`Kernel` `Cache`) and the CUE paths a consumer reads (the rest of the path inventory is internal; each decoded metadata type is declared with its artifact)
- `opm/errors/` — structured errors and grouped CUE diagnostics (alias as `oerrors` in consumers)
- `opm/kernel/` — public `Kernel` struct: the single runtime entry point (acquire, synthesize, validate, render)
- `opm/module/` — module and instance model, value-validation accessors
- `opm/platform/` — platform artifact model (a CUE module importing its catalogs; the kernel's render input)
- `opm/catalog/` — the acquired catalog artifact ([ADR-009](adr/009-catalog-is-an-acquired-kind.md)): reads and derives, never judges
- `opm/internal/renderstage/` — single-build render staging (generated render module, promoted `cue.mod`, embedded matching and execution glue); internal, reachable only through `Kernel.Render`
- `opm/helper/` — opt-in frontend convenience (`platformmodule`); a frontend MAY skip the entire tree
- `opm/k8s/` — the Kubernetes tier beside the kernel ([ADR-011](adr/011-kubernetes-tier-beside-the-kernel.md)): the Kubernetes decisions OPM makes (object conversion, labels, inventory, ownership guards, deletion protocol, kind-class order, readiness). Its packages today are `opm/k8s/labels` (the label vocabulary), `opm/k8s/object` (object conversion, kind-class order and duplicate apply identities), `opm/k8s/health` (readiness evaluation over fetched objects, and whether Kubernetes says that one failed), `opm/k8s/fieldowner` (the replica hand-over, the stale Secret keys, the takeover of what made an apply fail and the unmanaged fields, judged from managed fields), `opm/k8s/ownership` (the apply and delete ownership verdicts), `opm/k8s/disks` (the guard against a stateful app that would start on an empty disk), `opm/k8s/inventory` (inventory entries, the component-blind stale set and the inventory and render digests) and `opm/k8s/lifecycle` (the deletion plan, its transition and the hold verdict). It is mandatory for a frontend that targets Kubernetes, which deletes its own copy of a package when it adopts it, and it is fenced from the kernel: no other `opm/` package imports it

The library therefore has three tiers. The kernel binds every frontend. `opm/helper/` binds none. `opm/k8s/` binds every frontend that targets Kubernetes. Lint rules in `.golangci.yml` keep the kernel from importing either of the other two, and from importing any Kubernetes package.

The one validation primitive lives on `*kernel.Kernel` (`ValidateConfigDetailed`) rather than in a standalone `opm/validate/` package, and schema knowledge is centralized in `opm/schema` rather than per-version `api` bindings.

Domain logic belongs in focused packages, not aggregated into one monolithic API. Clear boundaries keep the library easier to test, evolve, and reuse across implementations.

```text
acquire -> Module | ModuleInstance | Platform | Catalog
SynthesizeInstance(Module, values) -> ModuleInstance
Render(ModuleInstance, Platform) -> one CUE build -> []*kernel.Compiled
```

---

### IV. Composability via Stable Contracts

The library is a kernel. Its public API is the contract that every downstream implementation depends on.

- Accept interfaces, return concrete structs (Go convention)
- Public surface lives in `opm/`; non-public helpers live in `internal/`
- `opm/` packages MUST NOT import command, controller, or runtime-framework concerns: no `opm/` package imports `k8s.io/client-go`, `sigs.k8s.io/controller-runtime` or Flux (`github.com/fluxcd/*`), and nothing in `opm/` performs a cluster action: the library ships no executor loop and no executor backend that performs a planned action against a cluster, and each frontend performs those actions with its own client (ADR-008, ADR-011)
- The one runtime-specific dependency admitted is `k8s.io/apimachinery`, and only under `opm/k8s/` ([ADR-011](adr/011-kubernetes-tier-beside-the-kernel.md)); the kernel imports no Kubernetes package
- Output formatting and presentation MUST stay outside the library
- Functions accept `context.Context` for any I/O, longer workflows, or cancellation

Composition should come from explicit package contracts, not hidden coupling. Downstream implementations should be able to mix library packages freely without dragging unrelated dependencies along.

---

### V. CUE-Native Module Resolution

OPM modules are CUE modules. The library MUST use CUE's native module system for module acquisition, dependency resolution, and caching against OCI registries.

- Library callers (CLI, controller) rely on the library to load and resolve modules
- Custom OCI fetch logic, custom dependency resolvers, and custom caches do not belong in downstream implementations
- The library is the single place where CUE plumbing lives
- Future module sources (local paths, alternative registries, archives) MUST be expressed through CUE-native mechanisms where possible

Centralizing CUE-native resolution in the library guarantees that every OPM implementation behaves identically when loading the same module.

---

### VI. Semantic Versioning & Public API Discipline

The library MUST follow SemVer 2.0.0. Because multiple downstream implementations consume the library, public API stability is contractual.

- MAJOR: any breaking change to `opm/` types, signatures, or behavior
- MINOR: additive changes that preserve existing behavior
- PATCH: bug fixes, performance improvements, internal refactors
- Commits SHOULD follow Conventional Commits v1: `type(scope): description`

Pre-GA clause (beta line): from its first beta, a prerelease line (`opmodel.dev/core@v2`, library, cli, opm-controller) is on the path to GA. Until the library's first GA release, a breaking change to `opm/` types, signatures, or behavior is still allowed, but only as a `feat!` commit whose `BREAKING CHANGE:` footer is the migration note the CHANGELOG shows. It advances the `-beta.N` prerelease counter and never moves the module path to a new major. Stable lines (`opmodel.dev/catalogs/opm@v4` and the module fleets) keep the normal SemVer rule: a break is a new major. A core beta break that would force a catalogs/opm major needs owner sign-off. GA drops the suffix: `prerelease: false` plus a visible carrier commit per package, in dependency order. The MAJOR line above applies from GA.

Recommended commit types:

- `feat`
- `fix`
- `refactor`
- `docs`
- `test`
- `chore`

Recommended scopes match the package layout: `core`, `loader`, `module`, `provider`, `render`, `validate`, `errors`.

When a breaking change to `opm/` is unavoidable, the change MUST call it out in the proposal and consider downstream migration cost explicitly.

---

### VII. Simplicity & YAGNI

Start with the simplest implementation that satisfies a real downstream need. New complexity MUST be justified by a concrete consumer requirement.

- Prefer direct functions over speculative abstractions
- Prefer explicit flow over hidden magic
- Defer extension points until at least one consumer actually requires them
- Defer plug-in style hooks, callbacks, and option-bag expansion until proven necessary

Every public symbol increases the SemVer surface and the burden of long-term support. The library should grow when downstream needs prove it, not in anticipation.

---

### VIII. Mergeable Sections (Iterative & Incremental Delivery)

A change is delivered as the sections of its `tasks.md` (`## N. Title` headings with `N.M` checkboxes). Two invariants hold at every section boundary; they replace any size limit on the change itself.

- Every merge leaves `main` releasable: a section MUST end green under the validation gates and MUST close with its code commit naming its Conventional Commit
- Work survives a session boundary: the code commit of a section is the pause point, leaving checked boxes and a clean tree for the next session to resume from
- One PR per change with one commit per section is the default
- Settle an unverified assumption before the change is proposed, never in a spike section.

This principle applies to both planning and implementation. A section that cannot end green on its own hides risk, slows review, and weakens validation.

#### Execution Gate

Before beginning any implementation, the request MUST be evaluated against the mergeable-sections principle.

If the request cannot be cut into sections that each end green and leave `main` releasable, the required response is:

> "🛑 **Scope Warning**: This request does not cut into mergeable sections. I suggest we split it into the following changes: [list 2-3 changes, each a few sections that leave main releasable]. Should we start with the first?"

---

## Technology Standards

- Language: Go (see `go.mod` for the pinned version)
- CUE Go SDK: `cuelang.org/go`
- Tests: `github.com/stretchr/testify`
- Build/test entrypoint: `Taskfile.yml`

The library has no `main` package and ships no binary. It is consumed as a Go module by other repositories in this workspace.

## Code Style Expectations

The library code SHOULD follow these defaults:

- Accept interfaces where useful, return concrete structs when practical
- Propagate `context.Context` through I/O, CUE evaluation, and longer workflows
- Wrap errors with context: `fmt.Errorf("loading module: %w", err)`
- Reuse `opm/errors` types where applicable
- Prefer concrete types over `map[string]any`
- No package-level mutable state; build fresh CUE contexts at the boundary

### Logging

- The library MUST NOT log directly to stdout or stderr
- If logging is needed, accept a logger from the caller (parameter or context)
- Log messages, when emitted by the caller's logger, SHOULD follow Go conventions: capitalized, no trailing period

### Imports

Standard Go grouping, with blank lines between groups:

1. standard library
2. external dependencies (including CUE)
3. local module imports (`github.com/open-platform-model/library/...`)

Let `gofmt` and `goimports` control formatting and grouping.

## Quality Gates

Before merge, the following checks SHOULD pass:

1. `task fmt`
2. `task vet`
3. `task lint`
4. `task test`

Equivalently, `task check` runs all four.

---

## OpenSpec Artifact Rules

These principles also shape how OpenSpec artifacts should be written for the library.

### Proposal

- Focus on WHY the change is needed and WHAT is in or out of scope
- Update the proposal when scope changes, intent clarifies, or the approach fundamentally shifts
- Identify affected `opm/` packages and any downstream consumers (CLI, controller)
- State whether the change is MAJOR, MINOR, or PATCH under SemVer
- Any added complexity MUST include explicit justification
- Scope MUST remain small enough for a short implementation session

### Design

- Focus on HOW the change will be implemented
- Update the design when implementation reveals a better approach or constraints change
- Use RFC 2119 language: MUST, SHALL, SHOULD, MAY
- Include a `Research & Decisions` section whenever exploration was required
- Include Go pseudocode or CUE snippets where they clarify intent
- Explain the impact across loader / module / render / validate phases
- Call out any change to the public surface in `opm/`

Recommended `Research & Decisions` shape:

```md
## Research & Decisions

### [Topic]
**Context**: [Why this decision was needed]
**Explored**: [What was investigated]
**Decision**: [Chosen option]
**Rationale**: [Why this option was selected]
```

### Specs

- Focus on WHAT behavior changes, not HOW it is implemented
- Update specs when requirements change or new observable behavior is introduced
- Use RFC 2119 language: MUST, SHALL, SHOULD, MAY
- Describe observable behavior such as returned errors, rendered output, and surfaced validation results
- Use `ADDED`, `MODIFIED`, and `REMOVED` sections for deltas
- Include scenarios such as valid load vs invalid load, render success vs render failure

### Tasks

- Focus on implementation steps
- Update tasks as work completes, blockers appear, or new work is discovered
- Every section ends green and closes with its code commit naming its Conventional Commit
- A section that cannot end green alone is another OpenSpec change
- Group tasks by package (`core`, `loader`, `module`, `provider`, `render`, `validate`, `errors`)
- Run the validation gates in every section: `task fmt`, `task vet`, `task lint`, `task test`

---

## How Principles Work Together

These principles reinforce each other:

- Kernel neutrality keeps the library safe to embed in any runtime
- Type safety and CUE-native resolution make load behavior predictable across implementations
- Separation of concerns and composability keep the public API small and explainable
- SemVer and API discipline keep downstream upgrades safe
- Mergeable sections keep `main` releasable and work resumable across sessions

When principles appear to conflict, treat that as a design smell and document the trade-off explicitly.

## Further Reading

- `openspec/config.yaml` — normative constitutional source
- `Taskfile.yml` — build, lint, and test entrypoints
