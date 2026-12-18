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
Kernel.SynthesizeInstance: module <module-path>@v<major> lists no opmodel.dev/core@v<n> in its dependencies (it lists opmodel.dev/core@v<m>), and the kernel makes an instance on opmodel.dev/core@v<n>: use a release of the module that lists opmodel.dev/core@v<n>; its author adds opmodel.dev/core@v<n> directly or through a catalog that is built on it: <load failure>
```

## What it means

<!-- Two sentences at most. The kernel makes the instance of a module on the core major of its own schema release, and the module's dependency list holds no core at that major, so the import of core in the synthesized package has no module to resolve to. The platform plays no part. Check against: library/opm/kernel/synth.go, library/opm/errors/module_core.go -->

## Causes and fixes

### The module is built on another core major

<!-- Recognise it by the second core path in the message, the one in the parenthesis. Fix, for the instance owner: use a release of the module that lists the core path the message names. Fix, for the module author: make that release in one of two ways, then publish the module again: add the core path the message names to the dependencies of the module, or build the module on a catalog release that is built on that core major. Check against: library/opm/errors/module_core.go, library/opm/kernel/synth.go -->

### The module lists no core at all

<!-- Recognise it by the message with no parenthesis. Fix, for the instance owner: use a release of the module that lists the core path the message names. Fix, for the module author: make that release in one of two ways, then publish the module again: add the core path the message names to the dependencies of the module, or depend on a catalog release that is built on it. Check against: library/opm/errors/module_core.go -->

## Where it is raised

<!-- Badge: kernel. Raised by Kernel.SynthesizeInstance and reachable with errors.As on *errors.ModuleCoreMissingError; errors.As on *errors.ResolutionError with the kind ResolutionImportUnprovided still matches through it, and the error is not transient. A failure of the synthesis for any other cause keeps its own error. The fields and the contract are in the godoc of the type. Check against: library/opm/kernel/synth.go, library/opm/errors/module_core.go -->
