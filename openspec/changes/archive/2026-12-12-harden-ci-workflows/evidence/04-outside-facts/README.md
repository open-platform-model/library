# Facts read outside the repository

Read on 2026-12-12 with read-only calls. Nothing here was run against GitHub with a write.

## The title check under the `pull_request` trigger

- The action (`amannn/action-semantic-pull-request` at commit `48f25628`, v6.1.1) reads the pull
  request from the event and with one API call, `pulls.get` (`src/index.js:28`, `:42`). It writes a
  commit status only for the `wip` option, which this repository does not set.
- Its README says of `pull_request`: "If this configuration is used and a pull request from a fork
  is opened, you'll encounter an error as the GitHub token environment parameter is not available."
- The GitHub docs say otherwise, and they are the primary source: "With the exception of
  `GITHUB_TOKEN`, secrets are not passed to the runner when a workflow is triggered from a forked
  repository", and a workflow that a fork starts through `pull_request` gets "a read-only
  `GITHUB_TOKEN`" (docs pages "Securely using pull_request_target" and the secrets reusable
  `forked-secrets`). The workflow asks for `pull-requests: read` only, and the repository is public.
- Under `pull_request` the workflow file comes from the merge commit of the pull request. Under
  `pull_request_target` it comes from the default branch. So a pull request that edits
  `pr-title.yml` is then checked by its own copy of the file.
- Not proven by a run: a pull request from a fork after the move. None of the last 300 pull
  requests of library came from a fork.

## The required checks of `main`

The repository ruleset `main` requires two checks, `Go tests` and `OpenSpec`. The title check
(`Validate Conventional Commit title`) and `golangci-lint` are not required. A pull request is
required, with no approval. The default workflow token is read-only.

## The docs bundle and a version that exists

The docs-kit `publish.yml` at the tag `v0.11.0` (commit `281dede7`) pushes with `opm-docs push`, at
the opm-docs release that `.opm-docs-version` names, also `v0.11.0`. Its code
(`internal/publish/publish.go:73-80` at that tag):

- the full tag `<version>.<revision>` exists with the same digest: nothing is pushed, the result is
  marked as existing;
- the full tag exists with another digest: the push stops with "is already published as ..., and
  this build is ...; a full tag is never overwritten, and a documentation fix is a docs revision";
- the tag does not exist: the bundle is pushed.

The release, minor and major tags of a bundle are moved by `opm-docs promote` on purpose. Read in
the code, not run.

## The open pull requests of library

| Number | Title | Files |
| --- | --- | --- |
| 266 | `ci: bump actions/setup-node from 7.1.0 to 7.2.0` | `.github/workflows/lint.yml` |
| 263 | `ci: bump amannn/action-semantic-pull-request from 6.1.1 to 6.1.4` | `.github/workflows/pr-title.yml` (the `uses:` line) |
| 261 | `ci: bump actions/create-github-app-token from 3.3.0 to 3.4.0` | `.github/workflows/release.yml` |
| 260 | `ci: bump actions/setup-go from 7.0.0 to 7.1.0` | five workflows, among them `test.yml` (the `uses:` line of Setup Go) |
| 265, 264, 262, 256, 251 | a cascade bump, three Go module bumps, the release pull request | no workflow file |

This change edits the `on:` block and the header comment of `pr-title.yml`, adds steps after
"Verify the docs-kit pins agree" in `test.yml`, and adds two lines to the `gomod` entry of
`dependabot.yml`. No open pull request changes one of those lines.

## The active change `publish-go-api-bundle`

Its workflow tasks are ticked and merged. Its open tasks are owner dispatches, one docs link and the
archive. None edits a workflow, the Taskfile or `dependabot.yml`.

## The scanner of October

The review notes of October name the scanner as zizmor. Nobody ran it then: the list of findings
came from reading the workflows. The first real run is in `../01-scanner-run/`.
