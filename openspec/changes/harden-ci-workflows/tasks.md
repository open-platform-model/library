# Tasks

## 1. The scan task, its config and its tests

- [x] 1.1 Add the tests: `.tasks/workflows-scan-test.sh` and its fixture trees under `.tasks/workflows-scan/testdata/`. They cover the scenarios "An action pinned by a tag is refused", "A dangerous trigger is refused", "A Dependabot entry with no cooldown is refused", "The docs-kit workflow at a release tag is accepted", "The cascade gates trigger is accepted", "The config holds no other exception", "No workflow carries an ignore comment", "The downloaded archive matches the pin", "The downloaded archive does not match the pin", "The scanner on PATH is another version" and "The required job installs the scanner and runs the scanner tests". Verify: the script runs each case and prints one line for it.
- [x] 1.2 `Taskfile.yml`: add the pin `ZIZMOR_VERSION` and `ZIZMOR_SHA256`, and the tasks `workflows:scan:install`, `workflows:scan` and `workflows:scan:test`, as the design gives them. Verify: `task workflows:scan:install DIR=<folder>` leaves `<folder>/zizmor`, and `<folder>/zizmor --version` prints the pinned version.
- [x] 1.3 `.github/zizmor.yml`: add the config with the two exceptions, each with its reason in a comment. Verify: the cases of the two exceptions and of the config content pass.
- [x] 1.4 `.github/workflows/test.yml`: after the step "Verify the docs-kit pins agree", add the step that installs the scanner and puts its folder on the path, and the step that runs `task workflows:scan:test`. Verify: `task cascade:wiring:check` passes.
- [x] 1.5 Gates: `task workflows:scan:test`, `task cascade:wiring:check`, `task check:commit` and `task test` pass.

## 2. The repository passes the scan, and CI holds it there

- [ ] 2.1 Extend the tests in `.tasks/workflows-scan-test.sh`. They cover the scenarios "The repository has no finding", "The required job scans the repository", "The check task runs the scanner tests and the scan", "The title check has one trigger" and "The Go module entry has a cooldown". Verify: the script runs each new case and prints one line for it.
- [ ] 2.2 `.github/workflows/pr-title.yml`: run on `pull_request` with the same four types, and bring the header comment in line with the trigger. Verify: the case of the title check passes.
- [ ] 2.3 `.github/dependabot.yml`: give the `gomod` entry a cooldown of 7 days. Verify: the case of the Go module entry passes.
- [ ] 2.4 `.github/workflows/test.yml`: after the step that runs `task workflows:scan:test`, add the step that runs `task workflows:scan`. Verify: `task cascade:wiring:check` passes.
- [ ] 2.5 `Taskfile.yml`: the `check` task runs `workflows:scan:test` and `workflows:scan`, and its description names them. Verify: the case of the check task passes.
- [ ] 2.6 Gates: `task workflows:scan`, `task workflows:scan:test`, `task cascade:wiring:check` and `task check` pass.
