---
title: "Module core missing"
description: "A module lists no core at the major that the kernel makes its instance on, so the instance cannot be built."
type: how-to
weight: 27
---

<!-- Diagnostics entry for the kernel's *ModuleCoreMissingError, raised by Kernel.SynthesizeInstance when the build of the synthesized package fails on an import that no module provides and the cue.mod/module.cue of the module lists no opmodel.dev/core at the major of the kernel. It wraps the load failure and keeps it at the end of the text. Check against: library/opm/errors/module_core.go, library/opm/kernel/synth.go -->

## The message

<!-- The kernel's text as ModuleCoreMissingError.Error() builds it, under the "Kernel.SynthesizeInstance: " wrap. The parenthesis that lists the core paths of the module is left out when the module lists none. The load failure follows, unchanged. Check against: library/opm/errors/module_core.go, library/opm/kernel/synth.go -->

```text
Kernel.SynthesizeInstance: module <module-path>@v<major> lists no opmodel.dev/core@v<n> in its dependencies (it lists opmodel.dev/core@v<m>), and the kernel makes an instance on opmodel.dev/core@v<n>: pin a release of a catalog that is built on opmodel.dev/core@v<n>, or add opmodel.dev/core@v<n> to the dependencies of the module: <load failure>
```

## What it means

<!-- Two sentences at most. The kernel makes the instance of a module on the core major of its own schema release, and the module's dependency list holds no core at that major, so the import of core in the synthesized package has no module to resolve to. The platform plays no part. Check against: library/opm/kernel/synth.go, library/opm/errors/module_core.go -->

## Causes and fixes

### The module is built on another core major

<!-- Recognise it by the second core path in the message, the one in the parenthesis. Fix: build the module on a catalog release whose core major is the one the message names, then publish the module again; or run a kernel whose schema release is on the core major of the module. Check against: library/opm/kernel/synth.go -->

### The module lists no core at all

<!-- Recognise it by the message with no parenthesis. Fix: add the core path the message names to the dependencies of the module, or depend on a catalog release that is built on it. Check against: library/opm/errors/module_core.go -->

## Where it is raised

<!-- Badge: kernel. Raised by Kernel.SynthesizeInstance and reachable with errors.As on *errors.ModuleCoreMissingError; errors.As on *errors.ResolutionError with the kind ResolutionImportUnprovided still matches through it, and the error is not transient. A failure of the synthesis for any other cause keeps its own error. The fields and the contract are in the godoc of the type. Check against: library/opm/kernel/synth.go, library/opm/errors/module_core.go -->
