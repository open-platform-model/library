---
title: "Core major mismatch"
description: "A module of the platform is built on another core major than the kernel, so the platform is refused when it is loaded."
type: how-to
weight: 26
---

<!-- Diagnostics entry for the kernel's *CoreMajorMismatchError, returned by Kernel.AcquirePlatformFromDir with no platform when the platform module, or the catalog module of an enabled #registry entry, imports an opmodel.dev/core major other than the kernel's, lower or higher. A core major is a breaking change, so the kernel refuses the platform when it is loaded, before any render. Kernel.Render returns the same error before staging for a platform built by hand with its Source set. When the platform package does not build, every module of its load graph counts and the error holds the build error as its cause. Kernel.Render also counts every module of the load graph, with no cause, for a hand-built platform whose #registry cannot be walked as fields. Check against: library/opm/errors/core_major.go, library/opm/kernel/acquire_core_major.go, library/opm/kernel/render.go -->

## The message

<!-- The kernel's text as CoreMajorMismatchError.Error() builds it. For a platform that builds, the text comes under the "Kernel.AcquirePlatformFromDir: " wrap and holds no cause (first block). For a platform that does not build, the text comes with no wrap and ends with the build error, "building platform package from <dir>: <cue-error>" (second block). For a platform built by hand and passed to Kernel.Render, the text comes under the "render refused before staging: " wrap and holds no cause (third block). The first module is named "catalog module", or "platform module" when it is the platform module itself; the version is left out when the platform module pins none. Each further module on another core major follows as "; also <module-path>@v<major> <version> on <cores>". The CLI prints it after "building platform module <dir> (source <source>): " in the commands that render, and inside its platform module error in `opm platform check`. The controller's message is the text with no wrap: the first block without the "Kernel.AcquirePlatformFromDir: " wrap, or the second block as it stands. Check against: library/opm/errors/core_major.go, library/opm/kernel/acquire.go, library/opm/kernel/acquire_core_major.go, library/opm/kernel/render.go, opm-controller/internal/controller/platform_controller.go -->

```text
Kernel.AcquirePlatformFromDir: catalog module <catalog-path>@v<major> <version> is built on opmodel.dev/core@v<m>, and the kernel is built on opmodel.dev/core@v<n>: a core major is a breaking change, so the platform <platform-path>@v<major> is refused; use a release of <catalog-path>@v<major> that is built on opmodel.dev/core@v<n>
```

```text
catalog module <catalog-path>@v<major> <version> is built on opmodel.dev/core@v<m>, and the kernel is built on opmodel.dev/core@v<n>: a core major is a breaking change, so the platform <platform-path>@v<major> is refused; use a release of <catalog-path>@v<major> that is built on opmodel.dev/core@v<n>: building platform package from <dir>: <cue-error>
```

```text
render refused before staging: catalog module <catalog-path>@v<major> <version> is built on opmodel.dev/core@v<m>, and the kernel is built on opmodel.dev/core@v<n>: a core major is a breaking change, so the platform <platform-path>@v<major> is refused; use a release of <catalog-path>@v<major> that is built on opmodel.dev/core@v<n>
```

## What it means

<!-- Two sentences at most. The kernel is built on one core major, the major of its schema release, and a module of the platform imports core at another major. A core major is a breaking change of the core schema, so the kernel refuses the platform when it is loaded, or before staging when a platform built by hand comes to Render, and no render runs with it. Check against: library/opm/kernel/acquire_core_major.go, library/opm/kernel/render.go, library/opm/kernel/doc.go -->

## Causes and fixes

### The platform pins a catalog release built on another core major

<!-- Recognise it by "catalog module" at the start of the message and the two core paths, "opmodel.dev/core@v<m>" for the catalog and "opmodel.dev/core@v<n>" for the kernel. Fix: pin a release of the catalog that is built on the core path of the kernel, in the platform module or in the Platform's `spec.registry["<catalog-path>"].version`, and load the platform again. A disabled registry entry is not checked on a platform that builds. Check against: library/opm/platform/contracts.go, library/opm/kernel/acquire_core_major.go, opm-controller/api/v1alpha1/platform_types.go -->

### The platform module is built on another core major

<!-- Recognise it by "platform module" at the start of the message. Fix: pin core at the major of the kernel in the platform module's cue.mod/module.cue, with catalogs on that major, or run a kernel whose schema release is on the core major of the platform. Check against: library/opm/errors/core_major.go, library/opm/kernel/acquire_core_major.go -->

### The platform does not build

<!-- Recognise it by "building platform package from" after the action. A catalog on another core major often does not fit the platform's #Catalog, so the build fails. The kernel cannot read the enable field of an entry from a failed build, so a disabled entry on another core major counts here too. Fix: as for the causes above, pin each named module at a release on the core path of the kernel; if the build still fails, read the CUE error. When every module is on the kernel's core major, the build error comes alone, with no core major named. Check against: library/opm/kernel/acquire_core_major.go, library/opm/kernel/acquire.go -->

## Where it is raised

<!-- Badge: kernel. Raised by Kernel.AcquirePlatformFromDir, the verb that stamps the Source of a platform, which Kernel.Render needs, so the kernel gives no platform on another core major to render against. Kernel.Render runs the same check before staging, on the core imports the platform recorded at construction and not on its Package, so a platform built by hand with its Source set is refused too, under the "render refused before staging: " wrap (third message block), with no cause and no result. It is reachable with errors.As on *errors.CoreMajorMismatchError; when the platform did not build, Unwrap returns the build error, so errors.Is and errors.As still reach the CUE error. CLI: the commands that render, exiting with code 1, and `opm platform check`. Controller: the Platform reports Ready=False and Stalled=True with reason CoreMajorMismatch and the kernel's text as the message, plus a Warning event of the same reason; see the Controller conditions entry. Check against: library/opm/kernel/acquire.go, library/opm/kernel/render.go, library/opm/errors/core_major.go, cli/internal/workflow/render/env.go, cli/internal/config/platform.go, opm-controller/internal/controller/platform_controller.go, opm-controller/internal/status/conditions.go -->
