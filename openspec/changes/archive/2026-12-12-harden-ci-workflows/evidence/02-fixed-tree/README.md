# The proposed edits on a copy of the tree

Outside tool: zizmor 1.33.1 and Task 3.52.0, run on 2026-12-12 on a throwaway copy of `.github/`,
`.tasks/cascade/` and `Taskfile.yml` of library at `origin/main` `18a2700e`, inside a new git
repository in a scratch folder. The copy is not kept. The three `proposed-*.txt` files hold what was
tried.

| Step | Result |
| --- | --- |
| The scan with only the config file | exit 14: the two findings left are `pr-title.yml:12` and `dependabot.yml:20`; the four docs-kit findings are gone, and the `cascade-gates.yml` finding counts as ignored |
| The scan with the config, the title check on `pull_request` and the cooldown on `gomod` | exit 0, "No findings to report" |
| `bash .tasks/cascade/wiring-check.sh` with the three new steps in the `test` job, after "Verify the docs-kit pins agree" | `cascade wiring: ok` |
| `task workflows:scan:install DIR=<folder>` | downloads the release file, `sha256sum -c` prints OK, the folder holds `zizmor` |
| `task workflows:scan` with that folder on `PATH` | exit 0 |
| `task workflows:scan` with no zizmor on `PATH` | refused by the precondition, with the install hint |
| `task workflows:scan` with a stand-in on `PATH` that reports version 0.0.1 | refused by the precondition, with the install hint |
| `task workflows:scan:install` with a stand-in for `curl` that hands over another archive | `sha256sum` prints FAILED, the task fails, the folder holds the archive and no `zizmor` |
| The same, with the sha256 of that archive given as `ZIZMOR_SHA256=<value>` on the command line | the task passes, and the folder holds `zizmor` |

Five small trees under a `testdata` folder inside the copy, each scanned by its path:

| Tree | Result |
| --- | --- |
| A workflow on `pull_request_target`, file name `bad.yml` | exit 14, `dangerous-triggers` |
| A call of docs-kit `publish.yml` at `v0.11.0` | exit 0 |
| `actions/checkout` at the tag `v7` | exit 14, `unpinned-uses` |
| A `dependabot.yml` with `gomod` and no cooldown | exit 13, `dependabot-cooldown` |
| A workflow on `pull_request_target`, file name `cascade-gates.yml` | exit 0, one finding ignored |

Two facts of the tool that the design uses:

- A scan of `.` at the repository root reads only `.github/workflows/` and `.github/dependabot.yml`
  of the root. It did not read a workflow under `.tasks/x/testdata/c1/.github/workflows/`.
- A scan of a folder inside the repository uses the config file of the repository root.

The release file `zizmor-x86_64-unknown-linux-gnu.tar.gz` of v1.33.1 has the sha256
`3e6a301c7a820a2501915f5a9de8c0486da82bdec7965f068477538a98743d43` (the `digest` of the release
asset in the GitHub API; a download on 2026-12-12 matched it). The archive holds one file, `zizmor`.
