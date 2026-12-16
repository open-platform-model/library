---
title: "Core major mismatch"
description: "A catalog is built on another core major than the platform, and a transformer of it gave an output that is not concrete."
type: how-to
weight: 26
---

<!-- Diagnostics entry for the kernel's *CatalogCoreMismatchError, raised after matching succeeded, when a matched pair of an enabled catalog fails the kernel's concreteness check and the catalog module imports another opmodel.dev/core major than the platform module. It replaces the transform errors of that catalog's pairs and holds them, so each cause stays in the text. Check against: library/opm/errors/core_mismatch.go, library/opm/kernel/render_core_mismatch.go -->

## The message

<!-- The kernel's text as CatalogCoreMismatchError.Error() builds it, under the "executing transforms: " wrap. The first line names the platform, its core path, the catalog (registry key and version) and each core path of the catalog, then one line follows for each failed pair of that catalog; each is the TransformError text with its CUE cause. The CLI prints it after "render failed: ". The controller's message is prefixed "rendering module instance: render refused: ". Check against: library/opm/errors/core_mismatch.go, library/opm/kernel/render.go -->

```text
executing transforms: platform "<platform>" is built on opmodel.dev/core@v<n> and its catalog <catalog-path>@v<major> <version> on opmodel.dev/core@v<m>: a catalog on another core major than its platform can give an output that is not concrete; use a release of the catalog that is built on opmodel.dev/core@v<n>
component "<component>", transformer "<transformer-fqn>": output is not concrete: <cue-error>
```

## What it means

<!-- Two sentences at most. The platform module imports one core major and an enabled catalog on it imports another, and a pair of that catalog gave an output with a field that has no concrete value. A catalog on another core major than its platform can give such an output, so the kernel names the pairing; it cannot tell this cause from a value that the module left out, and each pair keeps its own cause in the text. Check against: library/opm/kernel/render_core_mismatch.go, library/opm/kernel/doc.go -->

## Causes and fixes

### The platform pins a catalog release built on another core major

<!-- Recognise it by the two core paths in the first line, "opmodel.dev/core@v<n>" for the platform and another for the catalog. Fix: pin a release of the catalog that is built on the core path of the platform, in the platform module or in the Platform's `spec.registry["<catalog-path>"].version`, and render again. Not every pairing fails: a module whose pairs all give concrete outputs renders on both core majors, and the kernel refuses no pairing before the render. Check against: library/opm/kernel/doc.go, opm-controller/api/v1alpha1/platform_types.go -->

### A value is really missing

<!-- Recognise it by a cause that names a field the module should have set, such as a value read from the component's spec. The kernel cannot tell this from the mismatch, so the message names the pairing as a possible cause only. Fix: pin a catalog release on the core path of the platform first; if the same error stays, supply the field the CUE error names, as in the page Transform failed. A catalog on the core major of the platform never gives this error: the same failure stays a plain transform error there. Check against: library/opm/kernel/render_core_mismatch.go -->

## Where it is raised

<!-- Badge: kernel. Raised by Kernel.Render after the gate passes, while decoding each matched pair's output; it arrives inside *kernel.RenderError and is reachable with errors.As on *errors.CatalogCoreMismatchError, one for each such catalog, whose Unwrap returns the held *errors.TransformError values. It is not raised for a pair whose output carries a CUE error, for a disabled catalog, or for a platform value that carries no load graph; those keep the plain transform error. CLI: the commands that render, exiting with code 2. Controller: ModuleInstance and ModulePackage report Ready=False and Stalled=True with reason RenderFailed, plus a Warning event. Check against: library/opm/kernel/render.go, library/opm/errors/core_mismatch.go, cli/internal/workflow/render/render.go, opm-controller/internal/reconcile/resolution.go -->
