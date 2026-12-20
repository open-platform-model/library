## 1. Correct the controller statements of the core major mismatch page

Seam: Not proven by a test (`task docs:bundle:check` proves that the bundle builds)
Evidence: none

- [x] 1.1 In `docs/site/diagnostics/core-major-mismatch.md`, replace the Controller sentence of the "Where it is raised" comment with: "Controller: the Platform reports Ready=False and Stalled=True with reason CoreMajorMismatch and the kernel's text as the message, plus a Warning event of the same reason; see the Controller conditions entry." Add `opm-controller/internal/status/conditions.go` to its "Check against" list.
- [x] 1.2 In the same page, replace the sentence "The controller's message is prefixed "building platform module: "." of the "The message" comment with a sentence that says the controller's message is the text with no wrap: the first block without the "Kernel.AcquirePlatformFromDir: " wrap, or the second block as it stands. Add `opm-controller/internal/controller/platform_controller.go` to its "Check against" list.
- [x] 1.3 Check that the page holds no `BuildFailed` and no "building platform module: ", and that it names `CoreMajorMismatch`: `grep -c BuildFailed docs/site/diagnostics/core-major-mismatch.md` prints 0.
- [x] 1.4 Run the validation gates `task fmt`, `task vet`, `task lint` and `task test`, then `task docs:bundle:check` and `task openspec:check`; all pass.
