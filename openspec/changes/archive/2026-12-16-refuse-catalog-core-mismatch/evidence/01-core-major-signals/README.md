# Prototype: what tells the kernel the core major of a platform and of a catalog

Throwaway code. It settles the questions below for the change `refuse-catalog-core-mismatch`. Run on 2026-12-14 with library at its `main` (release 1.0.0-beta.13, kernel on core 1.2.0), CUE 0.17.1, and the published modules from GHCR (`CUE_REGISTRY='opmodel.dev=ghcr.io/open-platform-model,registry.cue.works'`): core 1.2.0, core 2.0.0-beta.4, catalog `opmodel.dev/catalogs/opm@v4` 4.8.0 and 4.9.0.

## Inputs

Four platform modules, in `platforms/`. Each has the form that the platform module generator writes: one core import, one catalog import, one registry entry. The dependency lists were written by `cue mod get` and `cue mod tidy`, not by hand.

| Name | The platform imports | Catalog release | The catalog imports |
| --- | --- | --- | --- |
| `p1c1` | core 1 | 4.9.0 | core 1 |
| `p1c2` | core 1 | 4.8.0 | core 2 |
| `p2c1` | core 2 | 4.9.0 | core 1 |
| `p2c2` | core 2 | 4.8.0 | core 2 |

Two modules: the fixture `testdata/modules/web_app` of the repo (a workload with a Deployment, and a component with two config maps), and a copy of it with only the config map component.

## Question 1: which pairing fails?

Program `render/`: acquire the platform, acquire the instance package of the module, call `Kernel.Render`.

| Platform | `web_app` (Deployment and config maps) | Config maps only |
| --- | --- | --- |
| `p1c1` | 5 objects | 2 objects |
| `p1c2` | refused: `output is not concrete ... list.Concat: non-concrete value _` in the deployment transformer | 2 objects |
| `p2c1` | refused, the same error | 2 objects |
| `p2c2` | 5 objects | 2 objects |

- The trigger is the core major that the platform package imports against the core major that the catalog imports. The kernel was on core 1 in all eight runs, and `p2c2` rendered: the core major of the kernel does not enter a render of an instance package.
- A wrong pairing does not fail every render. The config map module rendered on both wrong pairings.
- When a wrong pairing renders, the bytes are the same: the sha256 over the JSON of the two objects is `a7415add...2a1b6b03` on all four platforms.
- `Kernel.AcquirePlatformFromDir` passes on all four platforms, and `Platform.CoreFloor` reports nothing.

## Question 2: what does each signal show, with no evaluation?

**The module file of the platform** (`platforms/*/cue.mod/module.cue.txt`): a right pairing lists one core major, a wrong pairing lists both. The list is flat, so it does not say which module asked for which major.

**The module file of the catalog**, as published: 4.8.0 lists `opmodel.dev/core@v2` at `v2.0.0-beta.4` and no core 1; 4.9.0 lists `opmodel.dev/core@v1` at `v1.2.0` and no core 2. All 72 core import lines of each release name that one major. `Catalog.Requires()` returns this list today for a catalog that was acquired.

**The load graph** (program `graph/`: `load.Instances` on the platform directory, no build): each package of the graph names its module and its import paths.

| Platform | The platform module imports | The catalog module imports |
| --- | --- | --- |
| `p1c1` | `opmodel.dev/core@v1` | `opmodel.dev/core@v1` |
| `p1c2` | `opmodel.dev/core@v1` | `opmodel.dev/core@v2` |
| `p2c1` | `opmodel.dev/core@v2` | `opmodel.dev/core@v1` |
| `p2c2` | `opmodel.dev/core@v2` | `opmodel.dev/core@v2` |

The catalog module has 16 packages in the graph. The load fetches the same modules that the build fetches, so it adds no registry call.

**The built value** (program `fromvalue/`): `cue.Value.BuildInstance()` on the root value of the built platform package returns the same graph, with the imports of every module. A value below the root returns none. So the fact can be read where the platform is constructed from its value, with no change of the loader.

The same holds for a platform that the kernel acquired: `Platform.Package.BuildInstance()` after `Kernel.AcquirePlatformFromDir` on `p1c2` names the platform module with `opmodel.dev/core@v1` and the catalog module `opmodel.dev/catalogs/opm@v4` among its imports (program `render/`).

Not measured: a field that core or the catalog would publish (it needs a release of core or of the catalog, and no old catalog has it), and a trial unification of one transformer (the render is that trial, and it fails for some transformers only).

## Question 3: the module with no core 1 in its graph

Program `synth/`: a copy of the config map module with its core import moved to core 2 and its dependency list written again by `cue mod get` and `cue mod tidy` (core 2.0.0-beta.4 and catalog 4.8.0; no core 1). `Kernel.AcquireModuleFromDir` passes. `Kernel.SynthesizeInstance` fails before any platform is read:

```text
Kernel.SynthesizeInstance: instance synthesis: loading instance package from <dir> (./opm-synth-instance): import failed: <dir>/opm-synth-instance/instance.cue:4:2: cannot find package "opmodel.dev/core@v1": cannot find module providing package opmodel.dev/core@v1
```

`errors.As` on that error finds a `*ResolutionError` of the kind `import unprovided`. It is no `*FetchError`, and `errors.Is` with `ErrTransient` is false. So the kernel can recognize the failure by its type, and the planned error can keep this cause and its class.

It is a different verb and a different cause: the synthesized package imports core at the major of the kernel, and the dependency list of the module holds no core at that major. The platform plays no part.

## Question 4: do the other workload transformers fail the same way?

Module `workloads/components.cue.txt`: one component for each workload kind of the catalog (Deployment, DaemonSet, StatefulSet, Job, CronJob) and one with a config map. Program `render/`, which also prints each transform error of the render error.

| Platform | Result |
| --- | --- |
| `p1c1` | 6 objects |
| `p1c2` | refused: five transform errors, one for each workload |
| `p2c1` | refused: the same five |

Each of the five has the same cause: `output is not concrete: rendered."<component> :: <transformer>".output.<path>.containers: error in call to list.Concat: non-concrete value _`. The path is `spec.template.spec.containers` for four, and `spec.jobTemplate.spec.template.spec.containers` for the CronJob. All five come from the kernel's own concreteness check of a pair's output, not from an output that carries a CUE error. The config map pair has no error.

## Question 5: two catalogs on different core majors, and a disabled entry

Program `twocat/`, output in `twocat/output.txt`. An in-process registry serves the published catalog 4.8.0 (core 2) under a second module path, `test.example/catalogs/alt@v4`. The kernel's own helper (`Roots`, `Closure`, `Generate`) writes two platforms on core 1: `two` registers the catalog 4.9.0 and the second catalog, both enabled; `dis` registers the same two with the second one disabled.

- The load graph of both platforms names three modules: the platform imports `opmodel.dev/core@v1`, the catalog `opmodel.dev/catalogs/opm@v4` imports `opmodel.dev/core@v1`, and `test.example/catalogs/alt@v4` imports `opmodel.dev/core@v2`. A disabled entry stays in the graph.
- The key of each `#registry` entry is equal to the module path in the load graph. Each entry carries `enable`, and its `#transformers` map lists the names of its 25 transformers. So a failed pair leads to its catalog through data, with no match on text.
- A module with a Deployment from the first catalog and a DaemonSet from the second, on `two`: one transform error, for the DaemonSet pair of the second catalog. The Deployment pair of the first catalog has no error.
- A module with only the Deployment, on `two`: 1 object. A catalog on another core major that no component uses does not stop the render.
- The same module on `dis`: 1 object.
- The module with both components on `dis`: refused with one unresolved demand, because no enabled entry provides the DaemonSet. No transformer of the disabled catalog is paired.

## Question 6: can a small fixture catalog carry the tests?

Program `fixture/`, output in `fixture/output.txt`. The in-process registry serves the committed fixture registry of the repo (`testdata/render/registry`) and a copy of its fixture catalog `cat` 0.1.0 with the core import moved to `opmodel.dev/core@v2` (pin 2.0.0-beta.4), under the path `testing.opmodel.dev/library-render/catv2@v0`. The scenario is the one of `testdata/render/scenarios/incomplete`: one healthy component, and one whose transformer declares a field that nothing fills.

| Platform (core 1) registers | Scenario | Result |
| --- | --- | --- |
| `cat` (core 1) | healthy and incomplete | one transform error: `output is not concrete: ... output.metadata.name: incomplete value string` |
| `catv2` (core 2) | healthy and incomplete | the same transform error, for the transformer of `catv2` |
| `catv2` (core 2) | healthy only | 1 object |

So a fixture catalog on core 2 renders on a core 1 platform, and the kernel reaches its concreteness check on both pairings. The first row is a real missing value on a right pairing, which must stay a plain transform error. The second row is the case that the planned condition turns into the pairing error. Neither depends on the CUE defect.

### The form that the tests take

Program `samepath/`, output in `samepath/output.txt`. The copy on core 2 is served as version 0.3.0 of the same path, `testing.opmodel.dev/library-render/cat@v0`, with the three strings moved: the core import, the core pin and the catalog version. The kernel's helper writes a platform on core 1 that pins it. The committed fixtures of the repo render against that platform with no edit, because the pin of the platform wins over the pin of the instance.

| Committed fixture | Platform pins `cat` 0.1.0 (core 1) | Platform pins `cat` 0.3.0 (core 2) |
| --- | --- | --- |
| `testdata/render/instance` (healthy) | 3 objects | 3 objects |
| `testdata/render/scenarios/incomplete` | one transform error, from the concreteness check | the same, for the transformer at 0.3.0 |
| `testdata/render/scenarios/failing` | one transform error whose output carries a CUE error; the pair is in the failed pairs | the same |

The render error lists a pair as failed only when its output carries a CUE error. A pair that fails the concreteness check is not in that list on either pairing.

The same program replaces the `Package` field of an acquired platform by an empty value, which carries no load graph. The render still runs, because it builds from the source of the platform: the healthy instance gives 3 objects, and the incomplete scenario gives the same transform error. So a test can pass `Render` a platform with no load graph.

## The frontends, read at their `main`

- The controller (`internal/reconcile/resolution.go`) maps a render error by its type: skew, duplicate identities, a small set of resolution types, and everything else to the reason `RenderFailed`, with the kernel's message as it is. A transform error and a failed synthesis are in the last group. A new typed error stays there.
- The cli (`internal/workflow/render/validation.go`) prints a render error as "render failed" with the kernel's message and its rows, and any other error through its shared print. Its `refusalHint` adds a hint by type for a few refusals.

## What this does not show

- A catalog that imports two core majors was not built: no such catalog is published.
- A platform package that defines a catalog inside its own module was not built.
- The load graph of the render build itself was not read: the measurements read the package value of the acquired platform.
- CUE 0.17.1 only. The record of the move to core 1 says that CUE 0.18.0-alpha.2 renders the failing case; that was not measured again here.
- The exit code of the cli for a failed render was not read.
- A synthesized instance of a module on core 1 against the platform on core 2 (`p2c2`) was not rendered to the end: the run stopped at missing values of the module, before the render.
