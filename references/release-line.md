# Release line

Covers the version number that the library shares with the cli and the controller, and the branch `v1`:
what releases from it, the release line check, and what stays on `main`.

## The shared version number

From `1.6.0` on, the library, the controller with its install module, and the cli have the same
MAJOR.MINOR. The last number can differ.

- A new minor of one is a new minor of all three. The library goes first, then the controller, the
  install module and the cli, because each one pins the one before.
- When the library has nothing to release, or its commits give another number, set `release-as` in
  `release-please-config.json`. The key needs a commit of a type that the changelog shows. Remove the
  key after the release: release-please applies it again on each run while it stays.
- The catalog has its own numbers.

## Release branches

`release.yml` is one file for `main` and `v1`, and release-please works on the branch that was pushed.
`v1` releases the fixes and minors of library `1.x`. A fix lands on `main` first and comes to `v1` as
a cherry-pick in its own PR; when `main` no longer has the code, it comes to `v1` directly and the PR
says so.

- The release line script in `.github/scripts/` refuses a version that the branch may not release:
  `v1` releases major 1 only, and `main` releases no major that has a `v<major>` branch. It runs on a
  pull request in the `Go tests` job against the base branch, and in the release workflow before
  release-please. So once `v1` exists, `main` releases no `1.x` version and releases again with its
  first breaking change. Local: `task release:line:check BRANCH=v1`.
- Docs bundles publish from `main` only. A release on `v1` starts the docs workflow on `main` with its
  tag. That is a run of its own: when it fails, dispatch it again by hand.
- The cascade receiver runs on `main` only. Move a pin on `v1` by hand.
- On `v1`, run the API diff locally with `task api:diff BASE_BRANCH=v1`.
