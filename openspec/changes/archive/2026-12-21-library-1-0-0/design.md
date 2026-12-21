# Design

## Context

See proposal.md for the motivation. The package `.` of `release-please-config.json` holds `versioning: prerelease`, `prerelease: true` and `prerelease-type: beta`, and no `release-as`. The repo rule `prerelease_line` in `i2c.yaml` says: for GA, set `prerelease` to `false`; the next releasable commit that changes the package drops the suffix with no `release-as`, and a flip in a hidden type alone opens no release pull request. A rehearsal on 2026-12-12 set `prerelease: false` and nothing else, merged a `feat` commit with release-please action 5.0.0, and the release pull request proposed exactly `1.0.0`. This repo runs the same action version.

The shipped pins are releases: `DefaultSchemaModule` names core `v1.2.0`, and `go.mod` requires no OPM module. No migration gate exists today: no workflow and no task reads `migrations/`, and only the fail-mode message of the api-diff check names a fragment.

## Research & Decisions

### How the package reaches exactly 1.0.0

**Context**: The package `.` must leave the beta line and release exactly `1.0.0`, with no `release-as` left in the config.
**Explored**: A rehearsal that ran on 2026-12-12 in a scratch copy of the repo. It set `prerelease: false` and nothing else, merged a `feat` commit with release-please action 5.0.0, and the release pull request proposed exactly `1.0.0`. This repo runs the same action version. Also the rule `prerelease_line` in the `i2c.yaml` of this repo, and the option `prerelease` in the manifest release documentation of release-please (https://github.com/googleapis/release-please/blob/main/docs/manifest-releaser.md).
**Decision**: The package `.` MUST release exactly `1.0.0`. The config MUST set `prerelease: false` on the package `.` and MUST NOT carry `release-as`.
**Rationale**: The rehearsal shows that the form works with the pinned action version, and the rule `prerelease_line` already names it. The Risks section keeps a fallback: if the release pull request proposes another number, add `release-as: 1.0.0` in a further pull request.

## Goals / Non-Goals

**Goals:**

- The merge of this change MUST make release-please propose `1.0.0`. Each text that `1.0.0` makes false MUST change to its smallest true form, so that the release ships true texts.

**Non-Goals:**

- No code of `opm/` changes; only one doc comment does.
- The migration gates, the release backstop and the skill (https://github.com/open-platform-model/library/issues/290).
- The release-branch path and the route for a deliberate break after `1.0.0`.

## Decisions

The decisions, with their reasons and the options not chosen, are in `decisions.md`.

## Risks / Trade-offs

- [The release pull request proposes another number than `1.0.0`] → nothing is tagged before the release pull request merges, and the owner reads it first. The fallback is `release-as: 1.0.0` on the package in a further pull request, removed after the release.
- [A breaking pull request after `1.0.0` lands with no fragment] → the api-diff check fails a break of an exported type or signature after the `v1.0.0` tag and names the folder `migrations/unreleased/`; review MUST find a break of documented behaviour and MUST check the fragment and the trailer, until the gates of issue 290 exist.
- [The Purpose line of the `migration-docs` spec still says "dormant until GA"] → OpenSpec deltas change requirements, not the Purpose line; the requirements carry the rule.
- [The Purpose line of the `api-diff-check` spec still says the check exists "so a breaking change cannot land unnoticed"] → the check sees a break of an exported type or signature only; review finds a break of documented behaviour. A delta cannot change the Purpose line, and the owner keeps it as a known gap; the requirements say what the check does.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Release switch and true texts | Not proven by a test | `openspec validate --strict` checks the deltas; `task check:commit` checks formatting, vet, lint and the OpenSpec specs | The version that release-please proposes shows only on the release pull request after the merge; the rehearsal of 2026-12-12 settled the form. The rule that a break carries a fragment is enforced by review until the gates exist | release-please (the action reads the config after the merge) |

## Interface sheet

Settled at Program design.

### Release switch and true texts

- Names a caller uses: the key `prerelease` of the package `.` in `release-please-config.json`, read by release-please; the README section "Stability promise"; the folder `migrations/` and its `README.md`.
- What a caller must know: after the merge, release-please proposes `1.0.0`; after the tag, `go get github.com/open-platform-model/library@latest` resolves the newest stable release, and a breaking change of `opm/` is a new major that carries a migration fragment, or a stated reason when no migration is needed.
- What it hides: nothing; the change holds no code.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

- A reader learns the stability promise of `1.0.0`: `README.md`, section "Stability promise".
- A contributor learns that the migration rule is armed at `1.0.0` and that review enforces it until the gates exist: `migrations/README.md`, section "Status".

### Changed

- The status of `migrations/`: search for "dormant until GA", "dormant through beta", "CI-enforced after" and "armed at GA".
- The warning on `go get ...@latest`: search for "resolves the retired".
- The provider-set fallback: search for "removed before GA".
- The route for a break after GA: search for "an open point for GA".

### Retired

- "Beta promise", as the name of a README section.

### Removed

none

## Slices

### S1: Switch to 1.0.0 with true texts

Delivers: migration-docs "A breaking change after 1.0.0", "Review refuses a break with no fragment", "The gates are not built yet", "Repo guidance matches the policy", "Arming condition is written down", "The GA exit criteria are linked", "Breaking change during beta"; api-diff-check "A breaking change after GA", "Each mode states its remedy"; catalog-acquisition "A catalog built against an older core falls back"
Seam: Release switch and true texts
May affect: none
Depends on: none
Done when: `release-please-config.json` holds `prerelease: false` on the package `.`, a search of the repo outside the OpenSpec archive, `CHANGELOG.md`, the ADRs and `references/walkthrough-decisions.md` (records, which keep their words and gain an amendment) finds none of the searches of the Docs section, and `openspec validate library-1-0-0 --strict` and `task check:commit` pass.
Evidence: none
