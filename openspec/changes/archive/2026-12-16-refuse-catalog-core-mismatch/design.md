# Design

## Context

See `proposal.md` for the reason. This section holds the state of the code today.

`Kernel.Render` takes an instance and a platform. A platform is a CUE module that imports core and each catalog that it registers. The render stages one module that imports both, builds it once, and decodes the output of each matched pair of a component and a transformer. A pair whose output carries a CUE error, and a pair whose output is not concrete, each give a `*TransformError`; the render joins them under `executing transforms:` and returns a `*RenderError` with the diagnostics. The kernel makes the concreteness check itself, in its decode of the rendered outputs.

Before staging, `Render` refuses a platform whose core is older than a field that the kernel reads, with the typed `PlatformCoreTooOldError`. That is the one check on core today. Nothing compares the core major of the platform with the core major of a catalog.

`Kernel.SynthesizeInstance` writes a package that imports the module and core at the major of the kernel's schema release, and builds it inside the module's own source tree. The import resolves in the module's own dependency list. When the list holds no core at that major, the load fails, and the loader classifies the failure as a `*ResolutionError` of the kind `ResolutionImportUnprovided`. One test covers that refusal by its text.

The platform module of both frontends comes from `opm/helper/platformmodule`, which pins core at the kernel's default release and imports it at the kernel's major. So in the cli and in the controller, the core major of the platform is the core major of the tool.

## Goals / Non-Goals

**Goals:**

- A failed render that a mismatch of core majors can explain MUST say so in one plain sentence, with the platform, the catalog, both core majors and one action.
- A render that works today MUST work after the change, on every pairing.
- A missing value on a right pairing MUST keep the error that it has today.
- On a wrong pairing, the message MUST keep the cause of each failed pair.
- A failed synthesis of a module that lists no core at the major of the kernel MUST say so, and MUST keep the cause and its class.
- A CUE bump that changes what the load graph gives MUST fail a test with a message that names the CUE release.

**Non-Goals:**

- A refusal before the render. The owner decided against it: it would refuse a pairing that renders.
- A report of the pairing on the platform, for a warning before any render. No frontend asked for it, and it would add exported API.
- A new field in core or in a catalog that states the core major. The load graph gives the fact for every released catalog.
- A hint in the cli for a platform that it built from the pins of a module, and any other change in a frontend.
- A repair of the cause. The record of the move to core 1 says that a later CUE release renders the failing case; this change only names the cause.

## Research & Decisions

The decisions stand in `decisions.md`. This section holds what the research found. All of it is in `evidence/01-core-major-signals/README.md`, with the programs that ran.

### Which pairing fails, and how

**Context**: The idea said that a tool and a catalog on different core majors fail the render. The design needs the exact trigger and the exact form of the failure.
**Explored**: Four platforms (each core major with the catalog 4.8.0 on core 2 and 4.9.0 on core 1), a module with all five workload kinds, and a module with only config maps, on the released kernel with the published modules.
**Finding**: The trigger is the core import of the platform package against the core import of the catalog. The core major of the kernel plays no part in a render of an instance package. On a wrong pairing all five workload transformers fail, each at the kernel's own concreteness check, with the same cause text. The config map transformer renders, with the same bytes on all four platforms.
**Decision**: The kernel gives the plain error only for a pair that failed the concreteness check, and refuses nothing before the render.
**Rationale**: The owner's answer. A refusal of every wrong pairing would stop modules that render today.

### What tells the kernel the core major

**Context**: The kernel needs the core major of the platform and of each catalog, with no new input.
**Explored**: The module file of the platform, the module file of each catalog, the load graph of the platform package before the build, and the load graph that the built value gives back.
**Finding**: The module file of the platform lists both core majors on a wrong pairing, as a flat list that does not say which module asked for which. The value of a built platform package gives back its load graph: each module with the import paths of its packages. The registry key of each entry of the platform is equal to the module path in that graph, and each entry lists the names of its transformers. A disabled entry stays in the graph. A value below the root of the package, and a value compiled from a string, carry no graph.
**Decision**: The kernel reads the load graph of the platform package that the caller passed, and only after a pair failed.
**Rationale**: The owner's answer. It is the one signal that names the catalog, needs no release of core or of a catalog, and costs a working render nothing.

### Several catalogs, and a disabled entry

**Context**: A platform can register catalogs on different core majors, and an entry can be disabled.
**Explored**: A second catalog on core 2 beside the published catalog on core 1, on a platform on core 1 that the kernel's helper wrote, enabled and disabled.
**Finding**: Only the pair of the catalog on core 2 fails; the pair of the catalog on core 1 renders. A module that uses only the catalog on core 1 renders on both platforms. With the second catalog disabled, a component that needs it is refused as an unresolved demand, and no transformer of the disabled catalog is paired.
**Decision**: The kernel compares only the catalog of an enabled entry that lists the failed transformer, and gives one error for each such catalog.
**Rationale**: A disabled catalog composes no transformer, so it cannot cause the failure, and a pair of a catalog on the platform's own core major has another cause.

### The missing core in a synthesis

**Context**: The third confusing case is a module with no core at the major of the kernel in its dependency list.
**Explored**: A module that lists only core 2, synthesized by the released kernel.
**Finding**: The module is acquired with no error. The synthesis fails before any platform is read, and `errors.As` finds a `*ResolutionError` of the kind import unprovided in the error. Both frontends read that class by its type.
**Decision**: `SynthesizeInstance` gives a second typed error when the load fails with that class and the module's dependency list holds no core at the major of the kernel. The error keeps the load failure as its cause.
**Rationale**: Another verb, another cause and another fix, so it is another error. The check after the failure refuses nothing that builds, and the class of the cause stays readable.

### How the tests reach a catalog on another core major

**Context**: The repo's fixture catalog is on the core major of the kernel, and a rule of the repo forbids a tracked module file that pins the published catalog on another core major.
**Explored**: A copy of the fixture catalog with its core import moved to core 2, served by the in-process test registry as a newer version of the same path and as a second path; platforms written by the kernel's helper; the committed fixtures of the render tests.
**Finding**: The committed fixtures render against a platform that pins the copy, with no edit: the healthy instance gives 3 objects, the scenario with an output that never becomes concrete fails the concreteness check, and the scenario with a broken transformer gives an output with a CUE error. None of this depends on the CUE defect.
**Decision**: The tests derive the copy at test time from the committed fixture catalog, and write each platform with the kernel's helper into a folder of the test. One flow test uses the published catalog 4.8.0.
**Rationale**: No tracked module file pins another core major, the two catalogs of a test differ in the core import only, and the tests keep their meaning when CUE repairs the defect. The flow test is the one that shows the published case, and it says so when that case starts to render.

## Decisions

The decisions stand in `decisions.md`.

## The form in files

### The reader of the load graph

A new internal package, `opm/internal/coregraph`, with one function.

```go
// Imports reads the load graph that a built package value carries. root is
// the module path of the package's own module. byModule maps each module of
// the graph that imports opmodel.dev/core to the sorted core modules that
// the imports of its packages resolved to ("opmodel.dev/core@v1"). ok is
// false when v carries no load graph.
func Imports(v cue.Value) (root string, byModule map[string][]string, ok bool)
```

It calls `cue.Value.BuildInstance` on the value and walks the imports of the returned instance. For each package, it takes the `Module` of each imported instance, the module that CUE resolved the import to, and keeps the ones of core (`opmodel.dev/core@vN`). It parses no import string: CUE accepts four spellings of one import (`"opmodel.dev/core@v1:core"`, `"opmodel.dev/core@v1"`, `"opmodel.dev/core:core"`, `"opmodel.dev/core"`), keeps each as written in `ImportPaths`, and resolves all four to the same module. It MUST NOT evaluate the value and MUST NOT load anything.

### The condition in Render

The decode of the rendered outputs marks each transform error that comes from the concreteness check. The mark is data inside the kernel, not a match on text. When the decode fails and at least one error has the mark, `Render` tests, for each marked pair:

1. The transformer of the pair is a key of `#transformers` of an entry of `#registry` of the platform package whose `enable` is true.
2. `coregraph.Imports` on the platform package has an answer, and gives exactly one core path for the root module.
3. The module of that entry, found under its registry key, has a core path that is not the path of the root module.

```go
// inside Render, after decodeOutputs gave the list of per-pair errors
compiled, failed, errs, err := decodeOutputs(built, diag, in.Instance.Metadata.Name)
if err == nil && len(errs) > 0 {
    err = executingTransforms(explainCoreMismatch(in.Platform, errs))
}
```

`explainCoreMismatch` takes the list of per-pair errors and returns it unchanged when no pair meets the three conditions. Otherwise it builds one `*CatalogCoreMismatchError` for each catalog, puts it at the place of the first pair of that catalog in the list, and moves the transform errors of the pairs of that catalog into it. Every other error keeps its place. The wrap `executing transforms:` stays.

### The two error types

```go
// opm/errors
type CatalogCoreMismatchError struct {
    Platform       string
    PlatformCore   string            // "opmodel.dev/core@v1"
    Catalog        string            // the registry key, "opmodel.dev/catalogs/opm@v4"
    CatalogVersion string            // "4.8.0"
    CatalogCore    []string          // sorted, "opmodel.dev/core@v2"
    Failed         []*TransformError // in pair order
}

func (e *CatalogCoreMismatchError) Error() string
func (e *CatalogCoreMismatchError) Unwrap() []error

type ModuleCoreMissingError struct {
    Module string   // "example.com/modules/app@v1"
    Core   string   // "opmodel.dev/core@v1"
    Listed []string // sorted; empty when the list holds no core
    Err    error    // the load failure, unchanged
}

func (e *ModuleCoreMissingError) Error() string
func (e *ModuleCoreMissingError) Unwrap() error
```

The messages, with the cause lines as the kernel prints them today:

```text
platform "cluster" is built on opmodel.dev/core@v1 and its catalog opmodel.dev/catalogs/opm@v4 4.8.0 on opmodel.dev/core@v2: a catalog on another core major than its platform can give an output that is not concrete; use a release of the catalog that is built on opmodel.dev/core@v1
component "web", transformer "opmodel.dev/catalogs/opm/transformers/deployment-transformer@4.8.0": output is not concrete: ...
```

```text
module example.com/modules/app@v1 lists no opmodel.dev/core@v1 in its dependencies (it lists opmodel.dev/core@v2), and the kernel makes an instance on opmodel.dev/core@v1: pin a release of a catalog that is built on opmodel.dev/core@v1, or add opmodel.dev/core@v1 to the dependencies of the module: <the load failure>
```

Each doc comment says when the kernel returns the type and what each field holds, and holds no pointer to a decision record.

### The condition in SynthesizeInstance

When the build of the synthesized package fails, the kernel tests two facts: `errors.As` finds a `*ResolutionError` of the kind `ResolutionImportUnprovided` in the failure, and the `cue.mod/module.cue` of the module's source, read with the module file reader of the render stage, holds no dependency `opmodel.dev/core@v<major of the kernel>`. When both hold, the returned error wraps a `*ModuleCoreMissingError` around the failure. When the module file cannot be read, the failure is returned as it is today.

### The tests

- `opm/internal/registrytest` gains a helper that serves a committed fixture tree and, beside it, a copy of one of its catalogs at a path and a version that the test names, with the core import and the core pin moved to another core release. The release literal for core 2 stands in one place, and `.cascade-frozen` lists that file.
- The tests of the reader load a platform package through the kernel's loader, on a platform that the helper of `opm/helper/platformmodule` wrote into a folder of the test.
- The tests of the render error use the committed fixtures `testdata/render/instance`, `testdata/render/scenarios/incomplete` and `testdata/render/scenarios/failing`. For two catalogs they author one instance package in a folder of the test.
- The flow test stands beside `TestFlow_WebApp_OnOpmPlatform` and carries its name as a prefix, so that `task cue:test:flow` runs it. It writes its platform with the helper, pinned to the published catalog 4.8.0, and skips without the public registry as the flow test does. `.cascade-frozen` lists its file for the catalog literal.

### What follows in the frontends

- The controller: no edit. It takes the newest library once, after this change is released.
- The cli: no edit. Its bot pull request for the library pin moves to the release of this change.
- Either frontend MAY add a hint by the type of the error later. The fields carry what a hint needs.

## Risks / Trade-offs

- **A value that the module really left out, on a wrong pairing, also gets the mismatch error.** The kernel cannot tell the two apart. The message says that the pairing can give such an output, not that it did, and each cause stays in the text with the path of the field.
- **The read rests on one CUE Go API, measured on CUE 0.17.1 only.** A silent change would turn the mismatch error off. The test of the reader fails with the CUE release in its message.
- **An import string has four spellings.** A read of the strings as written gave a false mismatch for `...@v1:core` under `...@v1`, and missed a spelling with no major. The read takes the module that each import resolved to, so the spelling does not count. On three real platforms the resolved modules equal the written strings, so no shipped pairing changes.
- **A later CUE release may render the failing case.** Then the mismatch error is reached only for a real missing value, and the flow test on the published catalog fails with a message that says to weigh the error again. Until then the error stays correct: it only replaces a failure.
- **A platform package with no load graph gets no mismatch error.** A platform that a caller built from a bare value keeps today's transform error. Both frontends acquire their platform from a folder, which carries the graph.
- **A catalog that imports two core majors.** No such catalog is published and none was built. The error lists each core path of the catalog, and the condition holds when one of them is not the platform's.
- **The tests pull core 2.0.0-beta.4 from the public registry**, once for the shared cache. The tests of the in-process registry already pull core 1 that way.
- **Two error texts change.** A consumer that matched the old text breaks. Both frontends forbid a match on text.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Core import reader | `coregraph.Imports` on platform packages that the kernel's loader built from the in-process registry, and on a value compiled from a string | A CUE release that gives no load graph or other path forms, a wrong module for a core import, a result that changes with the spelling of a core import, an error where no answer is right | A catalog that imports two core majors, and a catalog inside the platform's own module: neither was built | The in-process registry for the fixture catalogs. Core 1 and core 2: the public registry, through the shared module cache |
| Render mismatch error | `Kernel.Render` with the committed render fixtures and platforms that the test writes with the helper; the error type through `opm/errors`; one flow test on the published catalog 4.8.0 | A mismatch error on a right pairing, a refused render that works, a lost cause, a pair of the wrong catalog in the error, a disabled catalog that counts, an output with a CUE error that turns into a mismatch, a mismatch error for a platform value with no load graph | A catalog that imports two core majors in a real render: the error type lists both paths in a test of its own, and no such catalog was built | The in-process registry. The public registry for core and, in the flow test, for the catalogs |
| Synthesis missing-core error | `Kernel.SynthesizeInstance` with the served render module and a kernel whose loader pins another core major | A lost cause or class, a wrong module or core path in the error, the error on another failure | A module whose load fails for another unprovided import and that also lists no core: no fixture can be acquired in that state | The in-process registry. Core 1: the public registry, through the shared module cache |
| Records and docs | Not proven by a test | A broken docs build (`task docs:bundle:check`) and a wrong citation (`task cite-lint`), both in `task check` | The words of the docs: the repo has no test that reads them. Verify reads the docs list | None |

## Interface sheet

Settled at Program design.

### Core import reader

- Names: `coregraph.Imports` in `opm/internal/coregraph`.
- A caller must know: it takes the root value of a built package. It returns the module path of that package, a map from each module that imports core to the sorted core modules, with their majors, that its imports resolved to, and whether it has an answer. The spelling of an import does not change the map. It has no answer for a value with no load graph. It returns no error, evaluates nothing and loads nothing.
- Hidden: the CUE API that gives the graph, and the walk.

### Render mismatch error

- Names: `Kernel.Render`, `kernel.RenderError`, and in `opm/errors` the types `CatalogCoreMismatchError` (fields `Platform`, `PlatformCore`, `Catalog`, `CatalogVersion`, `CatalogCore`, `Failed`) and `TransformError`.
- A caller must know: a render that works returns as before, on every pairing. A failed render is a `*RenderError` as before. When a pair of an enabled catalog on another core major than the platform fails the concreteness check, `errors.As` finds a `*CatalogCoreMismatchError` in its cause, one for each such catalog; `errors.As` with `*TransformError` still finds the pair errors, through `Unwrap`. The first line of the message is the plain sentence, and each later line is one cause.
- Errors: `*CatalogCoreMismatchError` for the case above. `*TransformError` alone for a non-concrete output on one core major, for an output that carries a CUE error, for a pair of a catalog on the platform's core major, and for a platform package with no load graph.
- Hidden: when and how the kernel reads the load graph and the registry of the platform, and the mark on a concreteness failure.

### Synthesis missing-core error

- Names: `Kernel.SynthesizeInstance`, and in `opm/errors` the types `ModuleCoreMissingError` (fields `Module`, `Core`, `Listed`, `Err`) and `ResolutionError`.
- A caller must know: a synthesis that works returns as before. When the build of the synthesized package fails with an import that no module provides, and the module lists no core at the major of the kernel, `errors.As` finds a `*ModuleCoreMissingError`. `errors.As` with `*ResolutionError` still matches, with the kind `ResolutionImportUnprovided`, and the error is not transient. The message ends with the text of the load failure.
- Errors: `*ModuleCoreMissingError` for the case above. Every other failure of the synthesis is unchanged.
- Hidden: the read of the module file, and the order of the two tests.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

- A reader must learn what a core major mismatch of a platform and a catalog is, how to recognize its message and what to change. A new page `docs/site/diagnostics/core-major-mismatch.md` says it, in the form of the other diagnostics pages.
- A reader must learn what it means that a module lists no core at the major of the tool, and what to change. A new page `docs/site/diagnostics/module-core-missing.md` says it.
- An embedder must learn that a failed render can hold a `CatalogCoreMismatchError`, and when. The package doc of `opm/kernel` holds the render contract and says it there.
- A maintainer must learn what the new internal package does. `references/package-map.md` gets its line.

### Changed

- A non-concrete output of a transformer can now come inside a mismatch error. Search for `output is not concrete` and `executing transforms`. It stands in `docs/site/diagnostics/transform-failed.md`, which gets a pointer to the new page.
- A failed synthesis for a missing core has a typed error. Search for `cannot find module providing package opmodel.dev/core`. It stands in the doc comment of `SynthesizeInstance` in `opm/kernel/synth.go`.

### Retired

none

### Removed

none

## Slices

### S1: The kernel reads core imports from a load graph

Delivers: A platform and a catalog on one core major; A catalog on another core major; The spelling of a core import does not change the read; A value with no load graph gives no answer; A CUE release that changes the load graph is noticed
Seam: Core import reader
May affect: none
Depends on: none
Done when: `task check` passes, and the tests of `opm/internal/coregraph` give `opmodel.dev/core@v1` for a platform module and `opmodel.dev/core@v2` for the module of a catalog copy on core 2.
Evidence: `evidence/01-core-major-signals/README.md` (what the load graph of a built platform value gives, outside tool); `evidence/01-core-major-signals/fromvalue/main.go.txt` (the read of the graph from a built value, outside tool); `evidence/01-core-major-signals/samepath/main.go.txt` (the catalog copy on core 2 that the test registry serves)

### S2: A failed render names a core major mismatch

Delivers: A catalog on another core major gives the mismatch error; The mismatch error keeps the cause of each pair; A missing value on one core major stays a transform error; A platform value with no load graph keeps the transform error; A render that works on two core majors is not refused; Only the pairs of the catalog on another core major are named; A disabled catalog on another core major changes nothing; An output that carries a CUE error stays a transform error; The published catalog on core 2 gives the mismatch error on a core 1 platform; The message names the facts and the action; The pair errors are reachable through the error; A catalog that imports two core paths lists both
Seam: Render mismatch error; Records and docs
May affect: opm/kernel/render_test.go; opm/kernel/integration_test.go; opm/kernel/doc_test.go
Depends on: S1
Done when: `task check` passes, `task api:diff` lists `CatalogCoreMismatchError` as added and no incompatible change, and `OPM_FLOW_TEST_FORCE=1 task cue:test:flow` passes with the new flow test in its run.
Evidence: `evidence/01-core-major-signals/README.md` (which pairing fails and how, two catalogs, a disabled entry, and the fixture form of the tests); `evidence/01-core-major-signals/samepath/output.txt` (the committed fixtures on a platform that pins the catalog copy on core 2); `evidence/01-core-major-signals/twocat/output.txt` (two catalogs on different core majors, and a disabled entry)

### S3: A failed synthesis names a missing core

Delivers: A module without the core major of the kernel is refused with the name of the package; The default kernel makes the instance on core major 1; The missing-core error names the core paths that the module lists; The missing-core error keeps the cause and its class; The missing-core message names both core packages and ends with the cause; Another failure of the synthesis keeps its error; opm/errors carries no validation projections; Frontends rely on cuelang.org/go/cue/errors
Seam: Synthesis missing-core error; Records and docs
May affect: opm/kernel/synth_test.go
Depends on: S2
Done when: `task check` passes, and `task api:diff` lists `ModuleCoreMissingError` as added and no incompatible change.
Evidence: `evidence/01-core-major-signals/README.md` (the failure of a synthesis for a module with no core at the major of the kernel, and its class); `evidence/01-core-major-signals/synth/main.go.txt` (the program that ran it)
