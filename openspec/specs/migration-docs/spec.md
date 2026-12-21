# migration-docs Specification

## Purpose
Where the library records migration guidance for breaking changes: per-change fragments under
`migrations/`, dormant until GA, with the GA-time enforcement design recorded in ADR-004.

## Requirements

### Requirement: Migration fragments are one per breaking change and carry no version number when authored
Migration documentation SHALL live in the `migrations/` directory as one fragment per breaking change, named `<slug>.md` where `<slug>` is the OpenSpec change slug. Fragments SHALL be authored under `migrations/unreleased/` and SHALL NOT carry version numbers in their names; at release, automation graduates them to `migrations/vX.Y.Z/` and regenerates the index in `migrations/README.md`.

#### Scenario: Policy is discoverable at the directory root

- **WHEN** a contributor opens `migrations/README.md`
- **THEN** it states the fragment layout (`unreleased/` → `vX.Y.Z/`), the fragment format,
  the release-time graduation move, and the enforcement design with its arming condition

#### Scenario: No version numbers at authoring time

- **WHEN** a fragment is authored in a breaking PR
- **THEN** it is created as `migrations/unreleased/<slug>.md`, with no version in path or
  filename

### Requirement: The repository maintains no monolithic migrations document and MIGRATIONS.md is a tombstone
The repository SHALL NOT maintain a monolithic migrations document; `MIGRATIONS.md` remains only as a tombstone pointing at `migrations/README.md`.

#### Scenario: The old monolith redirects

- **WHEN** a reader opens `MIGRATIONS.md`
- **THEN** it contains no migration entries and points at `migrations/README.md`

### Requirement: No migration fragment is required before GA and the breaking-change record is the CHANGELOG plus the OpenSpec archive
Until the library's first GA release, through its alpha and beta lines alike, no migration fragment SHALL be required for a breaking change. The breaking-change record pre-GA SHALL be `CHANGELOG.md` (release-please) plus the OpenSpec archive.

#### Scenario: Breaking change during alpha

- **WHEN** a breaking change lands while the library is pre-GA
- **THEN** no `migrations/` fragment is required, and the change is recorded via its Conventional Commit (CHANGELOG) and its OpenSpec change archive

### Requirement: From the first beta a breaking change lands only as a feat! commit whose BREAKING CHANGE footer is the migration note
From the first beta up to `1.0.0`, a breaking change SHALL land only as a `feat!` commit whose `BREAKING CHANGE:` footer is the migration note, so the CHANGELOG entry release-please generates from it carries the migration guidance for that beta; the library SHALL record this rule in an ADR. From `1.0.0` the requirement "From 1.0.0 a breaking change of the exported API carries a migration fragment" applies in its place.

#### Scenario: Breaking change during beta

- **WHEN** a breaking change lands while the library is on its beta line, before `1.0.0`
- **THEN** no `migrations/` fragment is required, the commit is typed `feat!` and carries a `BREAKING CHANGE:` footer stating how consumers migrate, the release it lands in advances the `-beta.N` counter, and the CHANGELOG entry for that release shows the footer as the migration note

### Requirement: Repo guidance states the pre-GA migration policy
Repo guidance (`AGENTS.md`, `README.md`, `migrations/README.md`) SHALL state the policy of the beta line, where the migration note is the commit footer, and the rule from `1.0.0` (Requirement: From 1.0.0 a breaking change of the exported API carries a migration fragment). `migrations/README.md` SHALL be the one home of the rule; `AGENTS.md` and `README.md` SHALL point to it.

#### Scenario: Repo guidance matches the policy

- **WHEN** a contributor follows `AGENTS.md`'s working-style guidance for a kernel-surface change
- **THEN** it directs them to check downstream consumers, names the commit's `BREAKING CHANGE:` footer as the migration note of a break on the beta line, and names a migration fragment under `migrations/`, per `migrations/README.md`, for a break from `1.0.0`

### Requirement: The GA-time enforcement design is recorded in ADR-004 and summarized in migrations/README.md before GA
The enforcement design SHALL be recorded in ADR-004 and summarized in `migrations/README.md`: a `Migration: <slug>` trailer (escape hatch `Migration: none, <reason>`), a PR-time gate requiring `migrations/unreleased/<slug>.md`, a release-time graduation backstop, and a `migration` skill. ADR-017 (which supersedes ADR-004 for the time of enforcement) and `migrations/README.md` SHALL say these parts are built before the first break after `1.0.0`, and review enforces the rule until then.

#### Scenario: Arming condition is written down

- **WHEN** a contributor reads ADR-017 or `migrations/README.md` after the `1.0.0` release
- **THEN** they name the gates, the trailer convention and the graduation job, say that the rule is armed at `1.0.0`, and say that review enforces it until the gates are built, before the first breaking change after `1.0.0`

### Requirement: The enforcement mechanisms do not run before GA
These mechanisms (Requirement: The GA-time enforcement design is recorded in ADR-004 and summarized in migrations/README.md before GA) SHALL NOT run pre-GA.

#### Scenario: No gate runs pre-GA

- **WHEN** a PR is opened while the library is pre-GA
- **THEN** no migration-guard check is required on it

### Requirement: ADR-004, README.md and migrations/README.md name enhancement 0021 as the GA exit criteria
ADR-004, `README.md` and `migrations/README.md` SHALL name enhancement 0021 ("A beta line reaches GA only when its exit criteria hold") as the GA exit criteria that carry the arming condition, and SHALL NOT refer to a GA release checklist.

#### Scenario: The GA exit criteria are linked

- **WHEN** a developer reads ADR-004, `README.md` § API stability → Stability promise or `migrations/README.md` § Status
- **THEN** each names enhancement 0021 ("A beta line reaches GA only when its exit criteria hold") as the GA exit criteria, and `README.md` names the library's
  own criteria among them
- **AND** none refers to a GA release checklist

### Requirement: From 1.0.0 a breaking change of the exported API carries a migration fragment
From the `1.0.0` release on, a breaking change of the exported `opm/` API SHALL land as a new major of the library, and its pull request SHALL carry a fragment `migrations/unreleased/<slug>.md` and a `Migration: <slug>` trailer, or the trailer `Migration: none, <reason>` for a break that needs no consumer action.

Source: enhancement 0021 (the GA exit criteria).

#### Scenario: A breaking change after 1.0.0

- **WHEN** a pull request after the `1.0.0` release makes a breaking change of the exported `opm/` API
- **THEN** it carries `migrations/unreleased/<slug>.md` and a `Migration: <slug>` trailer, or `Migration: none, <reason>`

### Requirement: Review enforces the migration rule until its gates run
Until the gates of the enforcement design run (https://github.com/open-platform-model/library/issues/290), review SHALL check the fragment and the trailer of a breaking pull request after the `1.0.0` release, and SHALL NOT merge one that carries neither.

#### Scenario: Review refuses a break with no fragment

- **WHEN** a breaking pull request after the `1.0.0` release carries no fragment and no `Migration:` trailer
- **THEN** review refuses the merge

#### Scenario: The gates are not built yet

- **WHEN** a breaking pull request is opened after the `1.0.0` release and before the gates of the enforcement design exist
- **THEN** no CI check requires the fragment; the api-diff check fails the pull request only when it breaks an exported Go type or signature, and names the folder `migrations/unreleased/`; review finds a break of documented behaviour
