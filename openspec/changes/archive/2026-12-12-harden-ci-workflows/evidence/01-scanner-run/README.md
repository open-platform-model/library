# The scanner on today's workflows

Outside tool: zizmor 1.33.1, run as `uvx zizmor@1.33.1 --offline --no-progress --color never .` in a
worktree of library at `origin/main` `18a2700e`, on 2026-12-12. No config file, no token, no network
audit.

| File | What ran | Result |
| --- | --- | --- |
| `regular-before.txt` | the default persona | exit 14, seven findings |
| `pedantic-before.txt` | `--persona pedantic` | the same seven, and 14 of low severity |
| `auditor-before.txt` | `--persona auditor` | the same as pedantic |

The seven findings of the default persona:

| Audit | Where | Severity |
| --- | --- | --- |
| `dangerous-triggers` | `.github/workflows/pr-title.yml:12` (`pull_request_target`) | high |
| `dangerous-triggers` | `.github/workflows/cascade-gates.yml:14` (`pull_request_target`) | high |
| `unpinned-uses` | `.github/workflows/docs.yml:66`, `:77`, `:88` (docs-kit `publish.yml` by tag) | high |
| `unpinned-uses` | `.github/workflows/release.yml:76` (the same workflow by tag) | high |
| `dependabot-cooldown` | `.github/dependabot.yml:20` (`gomod`, no cooldown) | medium |

The 14 findings that only the stricter personas report: six `concurrency-limits` and eight
`undocumented-permissions`, all of low severity.

Not run: the audits that need the network (a token and the GitHub API).
