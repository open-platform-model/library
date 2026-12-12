# Design

## Context

See `proposal.md` for the motivation. The state of `main` that shapes the design:

- The first real scanner run on the workflows reports seven findings (`evidence/01-scanner-run/README.md`): the trigger of `pr-title.yml`, the trigger of `cascade-gates.yml`, four calls of the docs-kit `publish.yml` by tag, and no cooldown on the `gomod` entry of `dependabot.yml`.
- `main` requires two checks, `Go tests` and `OpenSpec`. The title check and `golangci-lint` are not required.
- The `Go tests` job already holds the offline config gates as steps: the wiring check, the script tests and the docs-kit pin check. The wiring check allows only pinned actions before its own step.
- The requirement "Third-party CI tools are pinned and checksum-verified" binds every tool binary that a CI step downloads.
- No Go test reads a workflow file. The repo tests its task scripts with shell tests that a task runs.
- `.github/`, `.tasks/` and the Taskfiles need a code owner review.

## Goals / Non-Goals

**Goals:**

- The scan of the repository reports no finding, and a required check fails when one comes back.
- Every exception is written once, with its reason, in a file that the scanner reads.
- The same task runs the scan in CI and on a developer machine.
- The task names, the config layout and the CI steps hold nothing that only this repo has, so that the other repos of the hardening pass can use the same form.

**Non-Goals:**

- The stricter levels of the scanner. They add 14 findings of low severity on permission comments and concurrency groups.
- The audits that need the GitHub API.
- The Task version `3.x` in six workflow steps. The scanner does not report it.
- A change of `cascade-gates.yml` or of any docs-kit pin.
- The scenario of the existing requirement on CI tools that still names an old linter version.

## Research & Decisions

The decisions stand in `decisions.md`. This section holds what the research found.

### The scanner on today's tree

**Context**: The list of findings came from reading the workflows. Nobody had run the scanner.
**Explored**: zizmor 1.33.1, offline, at its three levels of strictness: `evidence/01-scanner-run/README.md`.
**Finding**: Seven findings at the default level. One of them, the trigger of `cascade-gates.yml`, was not on the list. The scanner does not report a floating tool version.

### The proposed edits on a copy of the tree

**Context**: The design rests on how the scanner reads its config and collects its inputs.
**Explored**: The config, the two fixes, the three tasks and the three CI steps on a throwaway copy: `evidence/02-fixed-tree/README.md`.
**Finding**: With the config and the two fixes the scan reports nothing. A pin policy for one repository leaves the rule for every other action strict. A scan of the repository root does not read a workflow in a nested `testdata` folder, and a scan of such a folder uses the config of the repository root, so fixture trees inside the repo work. The wiring check passes with the three steps after "Verify the docs-kit pins agree". The install task refuses a wrong archive before it extracts.

### The title check on the pull_request trigger

**Context**: The README of the title check action says that a pull request from a fork fails under `pull_request`.
**Explored**: The source of the action at its pinned commit and the GitHub docs: `evidence/04-outside-facts/README.md`.
**Finding**: The action makes one read call with the workflow token. The GitHub docs say that a workflow from a fork gets a read-only token under `pull_request`. The two sources differ, and the GitHub docs are the primary one. No pull request from a fork has run the check on the new trigger. None of the last 300 pull requests of this repo came from a fork.

### The docs bundle and a version that exists

**Context**: The road to 1.0.0 asks whether the docs bundle publish can change a version that exists.
**Explored**: The docs-kit `publish.yml` and the push code of `opm-docs` at the pinned tag: `evidence/04-outside-facts/README.md`.
**Finding**: The push stops when the full tag of a bundle exists with other content, and does nothing when it exists with the same content. Read in the code, not run. This change needs nothing for it.

### The scanner as a new tool

**Context**: The scanner is new to the repo.
**Explored**: The library check and a read of the project: `evidence/03-library-check-zizmor/`.
**Finding**: No flag. MIT licence, releases since 2024-10-27, no vulnerability known to OSV. One advisory of the project concerns debug logging of a token, and this change gives the scanner no token.

## Decisions

The decisions of this change stand in `decisions.md`.

## The form in files

The Taskfile holds the pin and three tasks:

```yaml
vars:
  ZIZMOR_VERSION: 1.33.1
  # sha256 of zizmor-x86_64-unknown-linux-gnu.tar.gz of that release
  ZIZMOR_SHA256: 3e6a301c7a820a2501915f5a9de8c0486da82bdec7965f068477538a98743d43

tasks:
  workflows:scan:install:
    desc: Install zizmor at ZIZMOR_VERSION into DIR (linux amd64), checked against ZIZMOR_SHA256 before anything from it runs
    requires:
      vars: [DIR]
    cmds:
      - |
        set -eu
        name=zizmor-x86_64-unknown-linux-gnu.tar.gz
        mkdir -p "{{.DIR}}"
        curl -sSfL --proto '=https' --tlsv1.2 -o "{{.DIR}}/$name" \
          "https://github.com/zizmorcore/zizmor/releases/download/v{{.ZIZMOR_VERSION}}/$name"
        echo "{{.ZIZMOR_SHA256}}  {{.DIR}}/$name" | sha256sum -c -
        tar -xzf "{{.DIR}}/$name" -C "{{.DIR}}" zizmor

  workflows:scan:
    desc: Scan the workflows and the Dependabot config with zizmor at ZIZMOR_VERSION, offline (DIR=<tree> scans another tree under .github/zizmor.yml)
    vars:
      DIR: '{{.DIR | default "."}}'
    preconditions:
      - sh: test "$(zizmor --version)" = "zizmor {{.ZIZMOR_VERSION}}"
        msg: "zizmor is not {{.ZIZMOR_VERSION}} on PATH: run `task workflows:scan:install DIR=<a folder on PATH>` (linux amd64), or install that version"
    cmds:
      - zizmor --offline --no-progress "{{.DIR}}"

  workflows:scan:test:
    desc: Test .github/zizmor.yml, the scan and install tasks and the workflow files (offline)
    cmds:
      - bash .tasks/workflows-scan-test.sh
```

The scanner config, `.github/zizmor.yml`:

```yaml
rules:
  unpinned-uses:
    config:
      policies:
        # docs-kit's publish.yml is pinned by docs-kit release tag, never a
        # SHA: the signing certificate of a docs bundle names the workflow at
        # that ref, and the site trusts only docs-kit's v* tags. The org
        # ruleset tags-immutable refuses a moved or re-created tag. Every
        # other action keeps the default, a full commit SHA.
        "open-platform-model/docs-kit/*": ref-pin
  dangerous-triggers:
    ignore:
      # cascade-gates.yml runs on pull_request_target by the cascade-wiring
      # spec: it checks out no code, and the wiring check holds its triggers,
      # grants and jobs to one fixed shape.
      - cascade-gates.yml
```

The steps of the `test` job in `.github/workflows/test.yml`, after "Verify the docs-kit pins agree":

```yaml
      - name: Install the pinned workflow scanner
        run: |
          task workflows:scan:install DIR="$RUNNER_TEMP/zizmor"
          echo "$RUNNER_TEMP/zizmor" >> "$GITHUB_PATH"

      - name: Workflow scanner tests
        run: task workflows:scan:test

      - name: Scan the workflows
        run: task workflows:scan
```

The tests are one shell script, `.tasks/workflows-scan-test.sh`, in the form of the other script tests of the repo. Its fixture trees stand under `.tasks/workflows-scan/testdata/`, one folder for each case, each with its own `.github/` folder. The script calls the tasks, and reads the workflow and config files with the `yq` of the runner, as the wiring check does. For the install it puts a stand-in for `curl` on `PATH`.

The other edits: the `on:` block and the header comment of `pr-title.yml`, two lines in the `gomod` entry of `dependabot.yml`, and two lines in the `check` task.

No file under `opm/` changes, and the public surface of the library stays as it is.

## Risks / Trade-offs

- [A pull request from a fork fails the title check on the new trigger] → The check is not required, so such a pull request can still merge, and the GitHub docs say the read call works. The first pull request from a fork shows it.
- [The download of the scanner fails and stops the `Go tests` job before the tests] → The step fails with the download error as its last lines. A rerun of the job is the remedy. The linter of the `golangci-lint` job is installed the same way today.
- [A bump of the scanner reports new findings on an unchanged tree] → The pin moves only by a hand-made pull request, which then carries the fixes or the new exceptions with a spec delta.
- [The pin policy accepts any ref of docs-kit, a branch included] → `task docs:pins:check` holds every docs-kit ref to the release tag of `.opm-docs-version`, in the same job.
- [The ignore for `cascade-gates.yml` goes by file name] → The wiring check holds the triggers of that file to one fixed value.
- [`task check` fails on a machine with no scanner at the pinned version] → The message of the task names the install task. The install task covers linux amd64; on another system the developer installs that version.
- [The test lock of the build covers the fixture trees, which match the test file patterns of the repo, and not the test script] → The script is short, and a review of the pull request reads it.
- [An offline scan does not see an action with a known vulnerability] → Dependabot alerts watch for those. The scan stays the same on the same tree.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| The workflow scan | `task workflows:scan`, on fixture trees and on the repository | A rule that stops refusing, an exception that stops holding, a finding in the repository, a scan with a scanner of another version | The audits that need the GitHub API; the stricter levels of the scanner | The scanner: the real binary at the pinned version, with no network |
| The scanner install | `task workflows:scan:install`, with a stand-in for the download | An archive that differs from the pin and is still extracted; a matching archive that leaves no binary | That the real download works, and that the pinned sha256 is the one of the real release | The GitHub release of the scanner: a stand-in for `curl` that hands over a prepared archive |
| The workflow and config files | The files, read as YAML: `.github/workflows/test.yml`, `.github/workflows/pr-title.yml`, `.github/dependabot.yml`, `.github/zizmor.yml`, `Taskfile.yml` | A removed or moved scan step, another trigger or a dropped type on the title check, a missing cooldown, another exception in the config, a `check` task without the scan | That GitHub runs the files as written | None |
| What GitHub runs | Not proven by a test | Nothing | That the title check reads the title on the new trigger, also for a pull request from a fork, and that the three steps run in the required job: no test of the repo can start a workflow. The pull request of this change shows both in a real run from a branch of the repo. | GitHub Actions: the real thing, seen only in a run |

## Interface sheet

Settled at Program design.

### The workflow scan

- **Names:** `task workflows:scan`, with the optional variable `DIR=<tree>`. `task workflows:scan:test`. The config file `.github/zizmor.yml`. The pin `ZIZMOR_VERSION` in `Taskfile.yml`.
- **What a caller must know:**
  - `DIR` is the tree to scan, by default the repository. The scan reads `.github/workflows/` and `.github/dependabot.yml` of that tree. A tree inside the repository is scanned under the config of the repository.
  - The scan needs the scanner at the pinned version on `PATH`, and no network and no token.
  - Result: the task passes when the scan reports no finding.
  - Error: the task fails when the scan reports a finding. The output holds, for each finding, its audit in square brackets (`[unpinned-uses]`) and the file with its line.
  - Error: the task fails before it scans when the scanner on `PATH` is not the pinned version. The message names `task workflows:scan:install`.
  - `task workflows:scan:test` is the test runner of this change. It prints one line for each case, and it needs the pinned scanner on `PATH` and the `yq` of the runner.
- **What it hides:** the command line of the scanner, its level of strictness, and how it finds its config.

### The scanner install

- **Names:** `task workflows:scan:install DIR=<folder>`. The pin `ZIZMOR_VERSION` and `ZIZMOR_SHA256` in `Taskfile.yml`.
- **What a caller must know:**
  - `DIR` is required. The task needs the network, and it installs the linux amd64 binary.
  - Result: the task passes, and `<folder>/zizmor` is the scanner. The caller puts the folder on `PATH`.
  - Error: the task fails when the sha256 of the downloaded archive differs from the pin. Nothing is extracted.
  - A value of `ZIZMOR_SHA256` on the command line of the task takes the place of the pin for that call. The tests use it.
- **What it hides:** the name of the archive, the address of the release and the order of download, check and extract.

### The workflow and config files

- **Names:**
  - `.github/workflows/test.yml`, job `test`: after the step "Verify the cascade wiring", one step that runs `task workflows:scan:install`, then one that runs `task workflows:scan:test`, then one that runs `task workflows:scan`.
  - `.github/workflows/pr-title.yml`: `on` holds only `pull_request`, with the types `opened`, `edited`, `reopened`, `synchronize`; `permissions` is `pull-requests: read`; no step uses a checkout action.
  - Every file under `.github/workflows/`: no line holds `zizmor: ignore`.
  - `.github/dependabot.yml`: the `gomod` entry holds `cooldown.default-days: 7`.
  - `.github/zizmor.yml`: `rules.unpinned-uses.config.policies` holds `open-platform-model/docs-kit/*: ref-pin`, and `rules.dangerous-triggers.ignore` holds `cascade-gates.yml`.
  - `Taskfile.yml`: the `check` task runs `workflows:scan:test` and `workflows:scan`.
- **What a caller must know:** GitHub, Dependabot and the scanner read these keys. A new exception is a new line in `.github/zizmor.yml` together with a delta of the requirement on scanner exceptions.
- **What it hides:** the names of the steps and the comments in the files.

## Libraries

Settled at Program design.

- cargo `zizmor` 1.33.1, new: `evidence/03-library-check-zizmor/sheet.md`. The change runs the release binary of that version from the GitHub project of the tool, checked against a committed sha256. It builds nothing from the crate.

## Docs

Settled at Slices and tests.

### New

- What the workflow scan is, how to install the scanner, what a red scan step means, and how an exception is added (a line in `.github/zizmor.yml` with its reason and a delta of the spec): `references/ci-gates.md`.
- The tasks `workflows:scan`, `workflows:scan:test` and `workflows:scan:install`: the Commands table of `AGENTS.md`.
- Where to go for a red scan step: a row of `CONTEXT.md`.

### Changed

- `task check` also runs the scanner tests and the scan. Search for `task check` and `cascade:wiring:check`.
- `references/ci-gates.md` says that it covers two gates that are not required. Search for `non-required`.
- The title check runs on `pull_request`. Search for `pull_request_target` and `pr-title`.

### Retired

none

### Removed

none

## Slices

### S1: The scan task, its config and its tests

Delivers: An action pinned by a tag is refused; A dangerous trigger is refused; A Dependabot entry with no cooldown is refused; The docs-kit workflow at a release tag is accepted; The cascade gates trigger is accepted; The config holds no other exception; No workflow carries an ignore comment; The downloaded archive matches the pin; The downloaded archive does not match the pin; The scanner on PATH is another version; The required job installs the scanner and runs the scanner tests
Seam: The workflow scan; The scanner install; The workflow and config files
May affect: none
Depends on: none
Done when: `task workflows:scan:test` passes with the pinned scanner on `PATH`, and `task cascade:wiring:check` passes.
Evidence: `evidence/02-fixed-tree/README.md` (outside tool: the config, the fixture trees, the install task and the wiring check on a copy of the tree); `evidence/01-scanner-run/README.md` (outside tool: the findings on today's tree)

### S2: The repository passes the scan, and CI holds it there

Delivers: The repository has no finding; The required job scans the repository; The check task runs the scanner tests and the scan; The title check has one trigger; The Go module entry has a cooldown
Seam: The workflow scan; The workflow and config files
May affect: none
Depends on: S1
Done when: `task workflows:scan` passes on the repository, and `task check` passes.
Evidence: `evidence/02-fixed-tree/README.md` (outside tool: the scan reports nothing with the two fixes); `evidence/04-outside-facts/README.md` (the title check on the new trigger, and the required checks of `main`)
