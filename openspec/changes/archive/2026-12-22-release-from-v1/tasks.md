## 1. Release line check

- [x] 1.1 Add the release line script and its test under `.github/scripts/`.
- [x] 1.2 Run both in the `Go tests` job, and the test in `task check`.
- [x] 1.3 Add the `release-line` job of `release.yml` before release-please.

## 2. Release from v1

- [x] 2.1 Run `release.yml` on `v1`: release-please target branch and the docs bundle on `main`.
- [x] 2.2 Run `cue.yml`, `lint.yml` and `test.yml` on a push to `v1`.
- [x] 2.3 Give a local `task api:diff` a base branch, with tests.
- [x] 2.4 Describe the `v1` branch in `AGENTS.md`, `CONTEXT.md` and `references/`.
