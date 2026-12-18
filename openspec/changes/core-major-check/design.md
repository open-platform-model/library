# Design

## Context

`Kernel.AcquirePlatformFromDir` loads the platform package through `loader.LoadDir` (`opm/internal/loader/load.go`), which calls `load.Instances` and then `BuildInstance`. CUE treats `opmodel.dev/core@v1` and `opmodel.dev/core@v2` as two modules, so both load into one build. The only point where a catalog meets the platform's core is the `#catalog: #Catalog` field of a registry entry, which is a shape check. When the two majors agree in shape, the build passes. When they differ, the build fails with a CUE error that names no major.

Today the kernel names a core major mismatch only inside `Kernel.Render`, after a pair failed the concreteness check (`opm/kernel/render_core_mismatch.go`). It compares each catalog with the core of the platform module, through the internal read `coregraph.Imports`. The cli, opm-controller and opm-portal use no part of that report.

Every frontend gets its platform from `AcquirePlatformFromDir`, so a refusal there covers the cli and the controller. `Platform.Source` is an exported field, so a caller can also build a platform by hand and pass it to `Render`. `Render` therefore runs the same check at its start, beside the core floor check.

## Goals / Non-Goals

**Goals:**

- One core major rule: the platform module and every enabled catalog are on the kernel's core major, or acquire refuses the platform.
- A platform that does not build gets the same refusal when a module of its graph is on another major, with the CUE error as its cause.
- One error type for every core major refusal.
- Missing-core advice that the instance owner can follow.

**Non-Goals:**

- Proposing a release that works. That needs a registry lookup, and open-platform-model/.github#45 tracks it.
- A change in opm-controller or opm-portal. Each takes the new error in its own change.

## Decisions

The decisions of this change, with their reasons and the options not chosen, are in `decisions.md`.

## Risks / Trade-offs

- A hand-written platform that renders today across two majors is refused after this change. This is the rule that the change sets.
- The cli adds a hint to a platform build error at a `#registry` path (`cli/internal/config/platform.go`). The new error keeps the CUE error as its cause, so that hint can still show beside it. The cli checks this when it takes the library pin.
- The core read rests on the load graph that `cuelang.org/go` gives. A test fails when a CUE release changes that graph.
- With a schema loader that pins no exact release, acquire resolves the kernel's major through the schema cache, which can be a registry call.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Platform acquisition refusal | `Kernel.AcquirePlatformFromDir`, with platforms written by `platformmodule` against the in-process registry of `opm/internal/registrytest`, whose catalog copies are moved onto another core major | the refusal of a platform that builds, of a failed build with its CUE cause, of a platform module on another major, of a lower and a higher major; that a disabled entry passes; that no platform comes back | the published catalogs on the public registry, which the flow test covers | the in-process registry stands in for the OCI registry; the flow test uses the public registry |
| Core major error | `opm/errors`: `CoreMajorMismatchError.Error` and `Unwrap`, on values built by hand | the first sentence, both majors, the one action, every module named, the cause at the end and through `Unwrap` | whether acquire fills the fields right | none |
| Missing-core advice | `opm/errors`: `ModuleCoreMissingError.Error` | the one action for both readers, the facts and the cause at the end | whether synthesis gives the error | none |
| Platform core imports | `opm/platform`: `NewPlatformFromValue` and `CoreImports` on platform packages loaded through the kernel's loader, and on a value compiled from a string | the platform module, each counted module with its cores, a disabled entry left out, an unclear `enable` counted, the record kept after `Package` changes, `ok` false with no load graph | whether the kernel compares the majors | the in-process registry |
| Render core major refusal | `Kernel.Render` on a platform built by hand, with its `Source` set and an enabled catalog on core 2; and on an acquired platform on the kernel's major | that `Render` refuses before staging with `CoreMajorMismatchError` and a nil cause; that a platform on the kernel's major still renders | which check inside `Render` refused | the in-process registry |
| Render with no core major explanation | `Kernel.Render` on a platform whose catalog is on the kernel's major and whose pair fails; the flow test with the published catalog 4.8.0 | that a failed pair keeps its transform error; that the published case stops at acquire | nothing that the acquire seam does not hold | the in-process registry; the public registry in the flow test |

## Interface sheet

Settled at Program design.

### Platform acquisition refusal

- Names: `(*kernel.Kernel).AcquirePlatformFromDir(ctx, dir) (*platform.Platform, error)`; the caller matches `*oerrors.CoreMajorMismatchError` with `errors.As`.
- Inputs: a directory that holds a platform package. The kernel's core major is the major of its schema release, as synthesis reads it: the pin of the default loader (`opmodel.dev/core@v1`), else the schema cache.
- Results:
  - A platform whose module and enabled catalogs are all on the kernel's major is returned as today.
  - A platform that builds with the platform module, or an enabled catalog, on another major gives a nil platform and an error that holds a `*CoreMajorMismatchError` with a nil `Cause`.
  - A platform whose build fails, with any module of the load graph on another major, gives a nil platform and a `*CoreMajorMismatchError` whose `Cause` is the build error.
  - A platform whose build fails with every module on the kernel's major gives the build error as today.
- Order: the load, then the build, then the core read on a failed build, else the shape gate, then the construction of the platform, which records its core imports, then the core major check on that record. A refused platform is not returned.
- Hides: the load graph walk, the read of the enabled entries, and the read of the pins in `cue.mod/module.cue`.

### Core major error

- Names: `oerrors.CoreMajorMismatchError{Platform, KernelCore string; Modules []CoreMajorModule; Cause error}`, `oerrors.CoreMajorModule{Module, Version string; Cores []string}`, the methods `Error() string` and `Unwrap() error`, both on the pointer receiver.
- `Modules` is sorted by `Module`, and each `Cores` is sorted. `Version` is the pin of the platform module, or empty.
- The message:

```text
catalog module opmodel.dev/catalogs/opm@v4 4.8.0 is built on opmodel.dev/core@v2, and the kernel is built on opmodel.dev/core@v1: a core major is a breaking change, so the platform opmodel.dev/platforms/p@v0 is refused; use a release of opmodel.dev/catalogs/opm@v4 that is built on opmodel.dev/core@v1
```

  The platform module itself is named `platform module`, and a further module follows as `; also <module> <version> on <cores>`. With a cause, the message ends with `: <cause>`.
- Hides: nothing; it is a value type.

### Missing-core advice

- Names: `(*oerrors.ModuleCoreMissingError).Error() string`.
- The action part of the message:

```text
use a release of the module that lists opmodel.dev/core@v2; its author adds opmodel.dev/core@v2 directly or through a catalog that is built on it
```

- Hides: nothing.

### Render core major refusal

- Names: `(*kernel.Kernel).Render(ctx, in) (*RenderResult, error)`; the caller matches `*oerrors.CoreMajorMismatchError` with `errors.As`.
- Order: the source check, then the core floor check, then the core major check, then staging. The check is the one of `AcquirePlatformFromDir` on a platform that builds, read from `in.Platform.CoreImports()`, the fact the platform recorded at construction, so `Render` reads no `Package` (ADR-007); a platform that recorded no load graph is not refused.
- Result: no `RenderResult` and the error `render refused before staging: <CoreMajorMismatchError>`, with a nil `Cause`. When the kernel's core release cannot be resolved, the error holds that resolution error. A zero `Kernel` compares with the core release of the default loader.
- Hides: the comparison of majors, shared with acquire.

### Platform core imports

- Names: `(*platform.Platform).CoreImports() (module string, byModule map[string][]string, ok bool)`.
- Recorded by `NewPlatformFromValue` with the core floor and the contract inventory, under the same `sync.Once`; a struct literal records them on its first `CoreImports`, `CoreFloor` or `Contracts` call.
- `byModule` holds the platform module and the catalog module of each `#registry` entry whose `enable` does not read `false`, each with its sorted core modules. When `#registry` cannot be walked as fields, `byModule` holds every module of the load graph. Each call returns a fresh map. `ok` is false when `Package` carries no load graph.
- Hides: the load graph walk and the read of the enabled entries.

### Render with no core major explanation

- Names: `(*kernel.Kernel).Render(ctx, in) (*RenderResult, error)`.
- A failed pair gives its `*oerrors.TransformError` in the `*RenderError`. `Render` gives no core major explanation after a failed pair.
- Hides: the staging and the build, as today.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

none

### Changed

- The core major mismatch page says that acquire refuses the platform with `CoreMajorMismatchError`, with the new message. Search `docs/site/diagnostics/core-major-mismatch.md` for `CatalogCoreMismatchError` and `executing transforms: platform`.
- The getting-started page says that a catalog on core 2 is refused when the platform is loaded. Search `docs/getting-started.md` for `output is not concrete`.
- The missing-core page gives the one action. Search `docs/site/diagnostics/module-core-missing.md` for `build the module on a catalog release`.
- The glossary term Core major mismatch is a refusal at acquire. Search `GLOSSARY.md` for `never a refusal before the render`.
- The kernel package doc and the docs of `AcquirePlatformFromDir`, `Render` and `RenderError`. Search `opm/kernel/doc.go` for `refuses no pairing before the render`, and `opm/kernel/render.go` for `CatalogCoreMismatchError`.
- The `opm/internal/corepath` package doc names the new reader of `Registry` and `RegistryEnable`. Search for `core major mismatch report`.

- The kernel docs and the core major mismatch page say that `Render` also refuses a platform on another core major before staging. Search `opm/kernel/doc.go` and `opm/kernel/render.go` for `names no core major mismatch`, and the page for `Where it is raised`.

### Retired

- `CatalogCoreMismatchError`
- `RegistryEntryVersion`

### Removed

none

## Slices

### S1: A failed platform build names both core majors

Delivers: platform-artifact "A failed build on a catalog of another core major names both majors", "A failed build on one core major keeps its error", "A module entry names the pin of the platform", "The cause is reachable through the error", "The message names the facts and the action", "Two modules on another core major are both named", "The message ends with the cause"; single-build-render "A platform package that does not build"
Seam: Platform acquisition refusal; Core major error
May affect: opm/internal/coregraph/coregraph_test.go, opm/internal/coregraph/spelling_test.go, opm/internal/loader/load_test.go, opm/internal/registrytest/registrytest_test.go, opm/kernel/acquire_test.go
Depends on: none
Done when: a platform on core 1 whose catalog on core 2 makes the build fail is refused by `AcquirePlatformFromDir` with a `*CoreMajorMismatchError` that unwraps to the build error, and a failed build on core 1 alone keeps its error.
Evidence: none

### S2: A platform that builds on another core major is refused

Delivers: platform-artifact "An enabled catalog on a higher core major is refused", "An enabled catalog on a lower core major is refused", "A platform module on another core major is refused", "A disabled catalog on another core major is not refused", "The published catalog on core 2 is refused on a core 1 platform", "A refusal of a platform that builds holds no cause"; single-build-render "A missing value on the kernel's core major stays a transform error", "A CUE release that changes the load graph is noticed"
Seam: Platform acquisition refusal; Render with no core major explanation
May affect: opm/kernel/render_core_mismatch_test.go, opm/kernel/flow_core_mismatch_integration_test.go, opm/internal/coregraph/coregraph_test.go, opm/internal/registrytest/registrytest_test.go
Depends on: S1
Done when: `AcquirePlatformFromDir` refuses a built platform with an enabled catalog on core 2 or core 0, or a platform module on core 2, accepts one whose catalog on core 2 is disabled, and `Render` holds no core major explanation.
Evidence: none

### S3: The old mismatch error is gone

Delivers: config-validation "opm/errors carries no validation projections"; schema-dispatch "The internal paths and their readers"
Seam: Core major error
May affect: opm/errors/core_mismatch_test.go, opm/schema/surface_test.go
Depends on: S2
Done when: `opm/errors` exports no `CatalogCoreMismatchError`, `opm/internal/corepath` holds no `RegistryEntryVersion`, and the godoc, the glossary and the site pages name the refusal at acquire.
Evidence: none

### S4: The missing-core advice gives one action

Delivers: schema-dispatch "The missing-core message names both core packages and ends with the cause"
Seam: Missing-core advice
May affect: opm/errors/module_core_test.go
Depends on: none
Done when: the message of `ModuleCoreMissingError` tells the reader to use a release of the module that lists the kernel's core, and names the author's two ways to make one.
Evidence: none

### S5: Render refuses a platform on another core major

Delivers: single-build-render "A platform with a hand-set source on another core major is refused by Render", "A platform on the kernel's core major renders", "Render reads the core imports recorded at construction", "A kernel that cannot resolve its core release refuses the render", "A zero Kernel runs the check with the default core release"; platform-artifact "An entry whose enable field is unclear is recorded", "A kernel that cannot resolve its core release refuses the platform", "A constructed platform names its module and its enabled catalog", "A value with no load graph records none", "The record does not follow a later change to Package", "An error with no module names the platform and the kernel core", "A failed build on a kernel with an unknown core release keeps its build error", "A registry that cannot be walked records every module"
Seam: Render core major refusal; Platform core imports
May affect: opm/kernel/render_core_major_test.go, opm/kernel/render_test.go
Depends on: S2
Done when: `Render` refuses a hand-built platform whose enabled catalog is on core 2 with `CoreMajorMismatchError` before staging, and still renders an acquired platform on core 1.
Evidence: none
