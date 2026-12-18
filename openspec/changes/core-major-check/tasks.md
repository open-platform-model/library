# Tasks

## 1. A failed platform build names both core majors

- [x] 1.1 `opm/errors`: add tests for `CoreMajorMismatchError` that cover "The cause is reachable through the error", "The message names the facts and the action", "Two modules on another core major are both named" and "The message ends with the cause"
- [x] 1.2 `opm/errors`: add `CoreMajorMismatchError` and `CoreMajorModule`, with doc comments, `Error` and `Unwrap` on the pointer receiver
- [x] 1.3 `opm/internal/coregraph`: add a test that covers "A platform package that does not build", and let the read take a loaded `*build.Instance` as well as a built value
- [x] 1.4 `opm/internal/loader`: return an internal typed build error that holds the loaded instance, with the error text unchanged for every caller
- [x] 1.5 `opm/internal/registrytest`: serve a catalog copy on another core major that adds a field the platform's `#Catalog` does not allow
- [x] 1.6 `opm/kernel`: add acquire tests that cover "A failed build on a catalog of another core major names both majors", "A failed build on one core major keeps its error" and "A module entry names the pin of the platform"
- [x] 1.7 `opm/kernel`: in `AcquirePlatformFromDir`, on a failed build read the load graph and the pins of the platform module, resolve the kernel's core major as synthesis does, and return `CoreMajorMismatchError` with the build error as its cause when a module is on another major
- [x] 1.8 Run `task check:fast` and `task lint`

## 2. A platform that builds on another core major is refused

- [x] 2.1 `opm/internal/registrytest`: serve a catalog copy on a lower core major (`opmodel.dev/core@v0`) beside the copy on core 2
- [x] 2.2 `opm/kernel`: add acquire tests that cover "An enabled catalog on a higher core major is refused", "An enabled catalog on a lower core major is refused", "A platform module on another core major is refused", "A disabled catalog on another core major is not refused" and "A refusal of a platform that builds holds no cause"
- [x] 2.3 `opm/kernel`: add a render test that covers "A missing value on the kernel's core major stays a transform error"
- [x] 2.4 `opm/kernel`: change the flow test to cover "The published catalog on core 2 is refused on a core 1 platform"
- [x] 2.5 `opm/internal/coregraph`: make the load graph test cover "A CUE release that changes the load graph is noticed", with a message that names the refusal of `AcquirePlatformFromDir`
- [x] 2.6 `opm/kernel`: after the shape gate, read the core imports of the platform module and of each enabled registry entry, and refuse with `CoreMajorMismatchError` and no platform
- [x] 2.7 `opm/kernel`: remove the render explanation (`render_core_mismatch.go`) and its tests, and move the read of the enabled entries into the acquire check
- [x] 2.8 Run `task check:fast`, `task lint` and `task cue:test:flow`

## 3. The old mismatch error is gone

- [x] 3.1 `opm/errors`: remove `CatalogCoreMismatchError` and its tests
- [x] 3.2 `opm/internal/corepath`: remove `RegistryEntryVersion`, and name the acquire check as the reader of `Registry` and `RegistryEnable` in the package doc
- [x] 3.3 `opm/kernel`: update the package doc and the docs of `AcquirePlatformFromDir`, `Render` and `RenderError` to the refusal at acquire
- [x] 3.4 Update the glossary term Core major mismatch, `docs/getting-started.md` and `docs/site/diagnostics/core-major-mismatch.md`
- [x] 3.5 Run `task check`

## 4. The missing-core advice gives one action

- [x] 4.1 `opm/errors`: change the tests of `ModuleCoreMissingError` to cover "The missing-core message names both core packages and ends with the cause"
- [x] 4.2 `opm/errors`: change the action of the message to one action for both readers, and update its doc comment
- [x] 4.3 Update `docs/site/diagnostics/module-core-missing.md`
- [x] 4.4 Run `task check:fast` and `task lint`

## 5. Render refuses a platform on another core major

- [ ] 5.1 `opm/kernel`: add render tests that cover "A platform with a hand-set source on another core major is refused by Render" and "A platform on the kernel's core major renders"
- [ ] 5.2 `opm/kernel`: in `Render`, after the core floor check and before staging, run the core major check of acquire on `in.Platform` and refuse with `render refused before staging`
- [ ] 5.3 `opm/kernel`: update the docs of `Render`, `RenderError` and the kernel package doc, and the "Where it is raised" part of `docs/site/diagnostics/core-major-mismatch.md`
- [ ] 5.4 Run `task check:fast` and `task lint`
