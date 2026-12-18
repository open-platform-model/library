# Decisions

The ledger tool printed this file from questions.yaml. Do not edit it: the next print writes it again.

## Least confident

### Where does the core major check live?

> A new file opm/kernel/acquire_core_major.go that AcquirePlatformFromDir calls; render_core_mismatch.go is deleted and its entry helpers move into the new file; coregraph also reads a *build.Instance

**Doubt:** The kernel then reads registry entries in a second place beside opm/platform, and the two readers can drift apart.

### How does acquire read the load graph when the platform build fails?

> loader.LoadDir returns an internal typed build error that holds the loaded *build.Instance, and the kernel reads the graph from it with errors.As

**Doubt:** The loader error type may need care so that no existing caller's errors.Is or text match changes.

### Which modules does the check read on a platform that builds?

> The platform module and each catalog module of an enabled registry entry, by the core modules each imports itself

**Doubt:** If a published catalog's own dependency imports another core, a build that passes the check can still fail in the render with no clear error.

### Where does Version come from?

> The dependency pin in the platform module's cue.mod/module.cue, on both paths; empty when the module has no pin

**Doubt:** A hand-written platform may not pin a catalog in its own module.cue in a way the read expects, leaving Version empty.

### Where does the kernel's core major come from?

> The major of the kernel's schema release, read as the synthesis reads it (resolveCoreVersion): the pin of the default loader, or the schema cache for any other loader

**Doubt:** With a bare-major loader the check loads the schema at acquire, a registry call that acquire did not make before.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| Which core major is the yardstick of the check? | The kernel's own core major: the platform module and every enabled catalog must import it | owner |
| Does a disabled registry entry on another core major count? | No: only enabled entries are checked | agent |
| What does the missing-core advice say? | Use a release of the module that lists core at the kernel's major; its author adds core at that major, directly or through a catalog on that major | agent |

### Which core major is the yardstick of the check?

> The kernel's own core major: the platform module and every enabled catalog must import it

**Why:** recommendation: The kernel builds against one core major (modversion.CorePath); anything else in the build is the case the owner wants refused.

**Not chosen:**

- The platform module's core major: every enabled catalog must match the platform, as the render explanation does today: A platform wholly on another major than the kernel passes the check and fails later in the render

---

### Does a disabled registry entry on another core major count?

> No: only enabled entries are checked

**Why:** The idea line that the owner approved says each enabled catalog, and a disabled entry renders nothing.

**Not chosen:**

- Yes: every entry is checked: It refuses a platform whose admin disabled the catalog to step around it; the workspace run's idea line says enabled

---

### What does the missing-core advice say?

> Use a release of the module that lists core at the kernel's major; its author adds core at that major, directly or through a catalog on that major

**Why:** The issue proposes it, and it reads right for both readers with one action.

**Not chosen:**

- Keep the advice for the author and add a second sentence for the instance owner: Two actions again, where the spec asks for one

---

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| AcquirePlatformFromDir refuses a platform on another core major than the kernel | public-contract | The controller and the cli read the refusal and its error fields to set a status and an exit. | agent |
| Kernel.Render refuses a platform on another core major before staging | public-contract | A frontend that builds its own platform relies on Render to refuse a platform on another core major. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Where does the kernel refuse a platform on another core major? | The acquire call refuses: AcquirePlatformFromDir returns the core major error and no platform; the controller and the cli only read the error type; Render needs no check, because no mismatched platform can reach it | owner |
| What becomes of the old render explanation and its error type? | Remove the explanation; one new error type for every core major refusal (for example CoreMajorMismatchError: the kernel major, and each module on another major with its version and majors, plus the CUE error as cause when the build failed); CatalogCoreMismatchError is removed, released as a breaking change with a note | owner |
| Test seam of the acquire refusal: where do its tests go? | Kernel.AcquirePlatformFromDir, with platforms written by the platformmodule helper against the in-process registry (registrytest), whose catalog copies are rewritten onto another core major | agent |
| Test seam of the new error type: where do its tests go? | The opm/errors package: CoreMajorMismatchError.Error and Unwrap, built by hand | agent |
| Test seam of the missing-core advice: where do its tests go? | The opm/errors package: ModuleCoreMissingError.Error | rule |
| Test seam of the removed render explanation: where do its tests go? | Kernel.Render with a matched platform whose pair fails (plain transform errors, no core major error), and the published-catalog flow test, which now expects the acquire refusal | agent |
| Does Kernel.Render also check the core majors of the platform it is given? | Yes: Render runs the same check at its start, before staging, as it does for the core floor, with the same CoreMajorMismatchError; one more slice with its tests | owner |
| How does the spec state what Render reads from a shared platform? | Modify the live requirement on concurrent renders: apart from the floor and the core major check, which only reads Package, Render reads only Metadata and Source | agent |
| Where does Render read the core majors of the platform from? | Record the core imports when the platform is constructed, as the core floor does; Render reads the recorded fact and ADR-007 stays true | owner |
| When the kernel cannot resolve its own core release, are platforms refused? | Keep: refuse (fail closed), and write it into the spec | owner |
| Does a catalog entry whose enable field is not true or false count in the check? | Keep: count it (fail closed), and write it into the spec | owner |
| Does a Kernel not made with New run the core major check? | Keep: it runs the check with the default pin, and write it into the spec | owner |
| When a platform does not build and the kernel cannot resolve its own core release, which error does acquire return? | Keep: return the build error, and write it into the spec | owner |
| When a platform's #registry cannot be walked, are its catalogs still checked? | Fail closed: count every module of the load graph, as a failed build does | owner |

### Where does the kernel refuse a platform on another core major?

> The acquire call refuses: AcquirePlatformFromDir returns the core major error and no platform; the controller and the cli only read the error type; Render needs no check, because no mismatched platform can reach it

**Why:** recommendation: Every path to a platform runs through acquire (opm/kernel/render.go:43, cli internal/config/platform.go:77, controller platform_controller.go:259), so one refusal there covers every frontend. My judgement on the trade-off.

**Not chosen:**

- An exported check on the platform: acquire returns the platform, the controller calls the check after acquire, and Render calls it at its start, like the core floor check today: Each frontend must remember the call; a cli command that only reads the platform shows it as fine

---

### What becomes of the old render explanation and its error type?

> Remove the explanation; one new error type for every core major refusal (for example CoreMajorMismatchError: the kernel major, and each module on another major with its version and majors, plus the CUE error as cause when the build failed); CatalogCoreMismatchError is removed, released as a breaking change with a note

**Why:** recommendation: No frontend uses the type (grep of cli, opm-controller, opm-portal), and the beta takes breaks as feat! with a note.

**Not chosen:**

- Keep CatalogCoreMismatchError and reuse it for the refusal: Failed stays and is always empty, and a field is added for the platform module case; the explanation stays as dead code: A field that is always empty and a name that does not fit the platform case; dead code to keep

---

### Test seam of the acquire refusal: where do its tests go?

> Kernel.AcquirePlatformFromDir, with platforms written by the platformmodule helper against the in-process registry (registrytest), whose catalog copies are rewritten onto another core major

**Why:** The render mismatch tests already use this harness (opm/kernel/render_core_mismatch_test.go:55); it catches the refusal of a built platform, of a failed build with its CUE cause, of a platform module on another major, of a lower and a higher major, that a disabled entry passes, and that no platform comes back. It misses the published catalogs, which the updated flow integration test covers.

**Not chosen:**

- Only the published-catalog flow test against the real registry: Needs the network and a published catalog on each major; cannot make a lower major, a disabled entry or a failed build on demand

---

### Test seam of the new error type: where do its tests go?

> The opm/errors package: CoreMajorMismatchError.Error and Unwrap, built by hand

**Why:** The errors package already tests each error text this way (opm/errors/module_core_test.go). Catches the first sentence, both majors, the one action, and that errors.Is reaches the CUE cause. Misses whether acquire fills the fields right, which the acquire seam covers.

**Not chosen:**

- Only through the acquire tests: Every wording case would need a registry build; slow for text cases

---

### Test seam of the missing-core advice: where do its tests go?

> The opm/errors package: ModuleCoreMissingError.Error

**Why:** The two text tests that pin the advice live there (module_core_test.go:35, :57); the spec scenario of schema-dispatch names the text.

---

### Test seam of the removed render explanation: where do its tests go?

> Kernel.Render with a matched platform whose pair fails (plain transform errors, no core major error), and the published-catalog flow test, which now expects the acquire refusal

**Why:** The render mismatch tests (render_core_mismatch_test.go) and the flow test (flow_core_mismatch_integration_test.go:27) are the ones that change. Catches that Render reports transform errors unchanged and that the flow stops at acquire. Misses nothing the acquire seam does not hold.

**Not chosen:**

- No test: removed code needs none: Nothing would show that a failed pair on a matched platform still reports its transform errors

---

### Does Kernel.Render also check the core majors of the platform it is given?

> Yes: Render runs the same check at its start, before staging, as it does for the core floor, with the same CoreMajorMismatchError; one more slice with its tests

**Why:** recommendation: The read is a walk of the load graph with no evaluation, so the cost is small, and it closes the gap that the docs pass found (opm/platform/platform.go: Source is exported).

**Not chosen:**

- No: acquire only. Render trusts its documented contract (RenderInput.Platform must come from AcquirePlatformFromDir), and the spec text says so in place of 'cannot reach': A caller that breaks the contract renders on another major with no clear error

---

### How does the spec state what Render reads from a shared platform?

> Modify the live requirement on concurrent renders: apart from the floor and the core major check, which only reads Package, Render reads only Metadata and Source

**Why:** The S5 code writer found the conflict; a cue.Value may be read concurrently (cuelang.org/go v0.17.1 cue/types.go:588), and the concurrent render tests pass under -race.

**Not chosen:**

- Leave the live requirement as it is: The requirement would say that Render reads no Package, which the check now does

---

### Where does Render read the core majors of the platform from?

> Record the core imports when the platform is constructed, as the core floor does; Render reads the recorded fact and ADR-007 stays true

**Why:** recommendation: ADR-007 was amended on 2026-10-05 for exactly this reason: Render should depend only on facts recorded at construction (adr/007-shares-nothing-verbs.md, Status).

**Not chosen:**

- Amend ADR-007: Render reads the Package once before staging, for the core floor of a hand-built platform and the core major check, and nothing else: Ties Render to Package again, so a later change cannot drop it

---

### When the kernel cannot resolve its own core release, are platforms refused?

> Keep: refuse (fail closed), and write it into the spec

**Why:** recommendation: A default pinned loader never asks the registry, so only a configured unpinned loader is affected, and the kernel already fails closed on its gates.

**Not chosen:**

- Remove: skip the check when the kernel core is unknown (fail open): A mismatched platform passes when the registry is down

---

### Does a catalog entry whose enable field is not true or false count in the check?

> Keep: count it (fail closed), and write it into the spec

**Why:** recommendation: The schema makes enable a bool with a default, so the case is rare, and fail closed matches the rest of the check.

**Not chosen:**

- Skip it, as the old render check did: An entry that ends up enabled could slip through

---

### Does a Kernel not made with New run the core major check?

> Keep: it runs the check with the default pin, and write it into the spec

**Why:** recommendation: A test already renders with a zero Kernel (TestRegistryClient_ZeroKernelStillRenders), so the zero Kernel is a supported use.

**Not chosen:**

- It skips the check: A zero Kernel lets a mismatched platform through

---

### When a platform does not build and the kernel cannot resolve its own core release, which error does acquire return?

> Keep: return the build error, and write it into the spec

**Why:** recommendation: Nothing passes unchecked: a failed build is refused anyway

**Not chosen:**

- Return the resolution error wrapped with the build error: A longer error, and a code change

---

### When a platform's #registry cannot be walked, are its catalogs still checked?

> Fail closed: count every module of the load graph, as a failed build does

**Why:** recommendation: Matches the owner's fail-closed answers on the unknown kernel core and the unclear enable field

**Not chosen:**

- Keep: record only the platform module, and write that into the spec: A malformed platform can render a catalog on another core major

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| Where does the core major check live? | A new file opm/kernel/acquire_core_major.go that AcquirePlatformFromDir calls; render_core_mismatch.go is deleted and its entry helpers move into the new file; coregraph also reads a *build.Instance | agent |
| How does acquire read the load graph when the platform build fails? | loader.LoadDir returns an internal typed build error that holds the loaded *build.Instance, and the kernel reads the graph from it with errors.As | agent |
| Which modules does the check read on a platform that builds? | The platform module and each catalog module of an enabled registry entry, by the core modules each imports itself | agent |
| Which modules does the check read on a platform that does not build? | Every module of the load graph that imports a core other than the kernel's; with none, the build error returns unchanged | agent |
| What does CoreMajorMismatchError hold, and what does it say? | Fields Platform (module path of the platform), KernelCore, Modules (each with Module, Version as the platform pins it, Cores) and Cause; Unwrap returns Cause. Text: the first module named with its version and core, then the kernel's core, then one action: use a release of that module that is built on the kernel's core; more modules listed after | agent |
| Where does Version come from? | The dependency pin in the platform module's cue.mod/module.cue, on both paths; empty when the module has no pin | agent |
| Where does the kernel's core major come from? | The major of the kernel's schema release, read as the synthesis reads it (resolveCoreVersion): the pin of the default loader, or the schema cache for any other loader | agent |
| Does CoreMajorMismatchError keep a message for when it lists no module? | Keep the second form, and write it into the spec | owner |

### Where does the core major check live?

> A new file opm/kernel/acquire_core_major.go that AcquirePlatformFromDir calls; render_core_mismatch.go is deleted and its entry helpers move into the new file; coregraph also reads a *build.Instance

**Why:** The kernel owns acquire and the internal coregraph read; one file holds the whole rule.

**Not chosen:**

- Inside opm/platform, as a method that acquire calls: The platform package cannot see the load graph of a failed build, and a method would become public surface that the owner chose not to export

---

### How does acquire read the load graph when the platform build fails?

> loader.LoadDir returns an internal typed build error that holds the loaded *build.Instance, and the kernel reads the graph from it with errors.As

**Why:** The instances are already in hand at load.go:127; the error text stays as it is today for every other caller.

**Not chosen:**

- The loader runs the core major check itself: The loader would need the kernel's core and the meaning of a registry entry; it judges no artifact today
- The kernel loads the package a second time after a failed build: A second load of the whole graph, and two code paths that can disagree

---

### Which modules does the check read on a platform that builds?

> The platform module and each catalog module of an enabled registry entry, by the core modules each imports itself

**Why:** The owner's rule names the platform and its enabled catalogs; a catalog's own core import is what the pin of the entry chooses.

**Not chosen:**

- Every module of the load graph under an enabled entry, its dependencies included: Reports a dependency the operator never pinned, and needs a walk per entry with no case seen

---

### Which modules does the check read on a platform that does not build?

> Every module of the load graph that imports a core other than the kernel's; with none, the build error returns unchanged

**Why:** The loader has only the import graph at that point (load.go:117-129).

**Not chosen:**

- Only the modules of enabled entries: The enable field is not known before evaluation, and a failed build cannot be evaluated

---

### What does CoreMajorMismatchError hold, and what does it say?

> Fields Platform (module path of the platform), KernelCore, Modules (each with Module, Version as the platform pins it, Cores) and Cause; Unwrap returns Cause. Text: the first module named with its version and core, then the kernel's core, then one action: use a release of that module that is built on the kernel's core; more modules listed after

**Why:** One value for one refusal, as the owner approved; the text keeps the one-action form of the missing-core advice (schema-dispatch spec 569-577).

**Not chosen:**

- One error per module, joined: The controller and the cli would need to walk a join to fill one condition

---

### Where does Version come from?

> The dependency pin in the platform module's cue.mod/module.cue, on both paths; empty when the module has no pin

**Why:** The pin is readable from the Source with no build, and the generator writes the entry version as that pin (platformmodule generate.go).

**Not chosen:**

- The version of the registry entry: Not known when the build fails, so the two paths would give different values

---

### Where does the kernel's core major come from?

> The major of the kernel's schema release, read as the synthesis reads it (resolveCoreVersion): the pin of the default loader, or the schema cache for any other loader

**Why:** One kernel major for both core checks; synthesis already reads it this way (opm/kernel/synth.go:272).

**Not chosen:**

- The constant opmodel.dev/core@v1 of modversion: A kernel built with a loader on another major would refuse every platform on its own major, and disagree with the missing-core check of synthesis

---

### Does CoreMajorMismatchError keep a message for when it lists no module?

> Keep the second form, and write it into the spec

**Why:** The owner asked for research first; the kernel never builds the error with no module, and without the branch Error() panics on a hand-built value

**Not chosen:**

- Remove it; the message then starts with an empty module name: A garbled message for a hand-built error

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | S1 tracer: a platform that fails to build on a catalog of another core major gets CoreMajorMismatchError with the CUE error as cause (loader, coregraph, kernel acquire, errors); S2: a platform that builds is refused for an enabled catalog on a higher or lower major and for a platform module on another major, a disabled entry passes, and the render explanation goes with its tests, because a mismatched platform can no longer reach Render; S3: CatalogCoreMismatchError and the unused registry version path are removed (breaking), with the godoc, glossary and site pages; S4: the missing-core advice gives one action for both readers (library#280) | agent |

### How is the change cut into slices?

> S1 tracer: a platform that fails to build on a catalog of another core major gets CoreMajorMismatchError with the CUE error as cause (loader, coregraph, kernel acquire, errors); S2: a platform that builds is refused for an enabled catalog on a higher or lower major and for a platform module on another major, a disabled entry passes, and the render explanation goes with its tests, because a mismatched platform can no longer reach Render; S3: CatalogCoreMismatchError and the unused registry version path are removed (breaking), with the godoc, glossary and site pages; S4: the missing-core advice gives one action for both readers (library#280)

**Why:** The render mismatch tests acquire core 2 platforms (render_core_mismatch_test.go:72), so the refusal and their removal must land together.

**Not chosen:**

- S2 refuses at acquire and S3 removes the render explanation: Once acquire refuses, the render mismatch tests cannot acquire their platforms, so S2 would end red
