## Why

The library is on its beta line (`1.0.0-beta.15`), and the owner decided on 2026-12-21 to release `1.0.0` now. The release needs one switch in the release config and a visible carrier commit. Several texts of the repo become false at `1.0.0`: the README's "Beta promise" and its warning on `go get ...@latest`, the status of `migrations/` ("dormant until GA, CI-enforced after"), and two specs that promise work "before GA" that is not done. The owner decided both: the migration rule is armed at `1.0.0` and review enforces it until its CI gates exist (https://github.com/open-platform-model/library/issues/290), and the provider-set fallback for catalogs on core older than `1.2.0` stays through the 1.x line.

Part of https://github.com/open-platform-model/.github/issues/38

## What Changes

- `release-please-config.json` sets `prerelease` to `false` on the package `.`. The squash commit of the pull request is the visible `feat` carrier, so release-please proposes `1.0.0`. No `release-as` is set.
- `README.md` states the stability promise of `1.0.0` in place of the beta promise, and says that `go get ...@latest` resolves the newest stable release.
- `migrations/README.md` states that the migration rule is armed at `1.0.0` and that review enforces it until the gates exist. `MIGRATIONS.md`, `AGENTS.md`, `README.md` and `references/package-map.md` point to it. A new ADR-017 records the arming and supersedes ADR-004 for the time and the means of enforcement. ADR-010 and ADR-012 get a Status amendment line.
- The Deprecated comment of `providesFold` and row h2 of `references/walkthrough-decisions.md` say that the fallback stays through 1.x.
- `references/ci-gates.md` says that the route for a deliberate break after `1.0.0` is still open: until the gates run, the api-diff check fails a break of an exported type or signature and names the folder `migrations/unreleased/`, and review finds a break of documented behaviour (ADR-017).
- Texts scoped to the beta line that stay true are left: the Pre-GA clause of `CONSTITUTION.md` and `openspec/config.yaml`, ADR-015 and ADR-016, and the authoring comments of the "Embed the kernel" page.

## User stories

- As a Go developer who embeds the library, I want `go get github.com/open-platform-model/library@latest` to resolve a stable release, so that I do not pin a beta by hand.
- As an embedder, I want the README to state the SemVer promise of `1.0.0`, so that I know a break of `opm/` is a new major.
- As an embedder, I want each break after `1.0.0` to carry a migration fragment or a stated reason, so that I can find the upgrade steps.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `migration-docs`: the rule from `1.0.0` (a break carries a migration fragment, review enforces it until the gates exist), the repo guidance, the arming condition, the README section that names enhancement 0021, and the footer rule of the beta line, which ends at `1.0.0`.
- `api-diff-check`: the fail-mode job names the folder `migrations/unreleased/`, not a fragment, and its remedy names the fragment or a `Migration: none, <reason>` trailer (ADR-017).
- `catalog-acquisition`: the provider-set fallback stays through the 1.x line, in place of "removed before GA".

## Impact

**SemVer: no change to `opm/`; the release is `1.0.0`.** No exported identifier, signature or behaviour of `opm/` changes. The `feat` carrier with `prerelease: false` makes release-please drop the suffix and propose `1.0.0`. After the tag, the api-diff check runs in fail mode against `v1.0.0`, and a breaking change of `opm/` is MAJOR.

Downstream: the release notifies `cli` and `opm-controller`, and the cascade bot opens a `fix(deps)` pull request in each that moves the pin to `v1.0.0`. Neither needs a code change.

## Enhancement

None.
