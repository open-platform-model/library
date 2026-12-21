## 1. Switch to 1.0.0 with true texts

- [x] 1.1 In `release-please-config.json`, set `"prerelease": false` on the package `.`. Change no other key: `versioning` and `prerelease-type` stay, and no `release-as` is added.
- [x] 1.2 In `README.md`, in the bullet **Go module SemVer**, replace "Before GA, a breaking Go API change is a `feat!` commit that advances the prerelease counter; from GA, a breaking change here is a major bump of the library." with "From `v1.0.0`, a breaking Go API change is a major bump of the library; on the beta line before it, a break was a `feat!` commit that advanced the prerelease counter."
- [x] 1.3 In `README.md`, replace the section `### Beta promise` and the paragraph after it that starts "Pin an explicit" with this text:

  ```markdown
  ### Stability promise

  From `v1.0.0`, the library keeps the SemVer promise for everything under `opm/`: a minor release adds, a patch release fixes, and neither breaks a caller. A breaking change of a type, a signature or a documented behaviour is a new major, with the Go module path `github.com/open-platform-model/library/v2`, and it carries a migration fragment under [`migrations/`](migrations/README.md), or a stated reason when no migration is needed.

  `v1.0.0` ends the beta line. The GA exit criteria are in enhancement 0021 ("A beta line reaches GA only when its exit criteria hold"); the library's own are no `cue.Value` in Render output, typed fetch and resolution errors, docs and specs that match the code, and three consecutive library betas with no breaking change. The breaks of the beta line are in the [CHANGELOG](CHANGELOG.md): each is a `feat!` commit whose `BREAKING CHANGE:` footer is its migration note ([ADR-010](adr/010-beta-migration-notes-in-changelog.md)).

  `go get github.com/open-platform-model/library@latest` resolves the newest stable release.
  ```

- [x] 1.4 In `README.md`, in the bullet of `migrations/README.md` near the end, replace "per-change fragments, dormant until GA (pre-GA breaking changes are recorded in `CHANGELOG.md` and the OpenSpec archive)." with "per-change fragments, armed at `v1.0.0` (breaking changes of the beta line are recorded in `CHANGELOG.md` and the OpenSpec archive)."
- [x] 1.5 In `migrations/README.md`, replace the section `## Status: dormant until GA` up to the next heading with this text:

  ```markdown
  ## Status: armed at 1.0.0

  The rule is armed from the `v1.0.0` release on. Every breaking change of the exported `opm/`
  API is a new major, and its pull request carries a fragment `migrations/unreleased/<slug>.md`
  and a `Migration: <slug>` trailer, or `Migration: none, <reason>` (see Enforcement below).

  The gates, the release backstop and the skill of the enforcement design are not built yet. They
  are built before the first breaking change after `v1.0.0`
  (https://github.com/open-platform-model/library/issues/290). Until they run, review checks the
  fragment and the trailer. The api-diff check fails a break of an exported type or signature and
  names the folder `migrations/unreleased/`; review finds a break of documented behaviour. The
  design is recorded in [ADR-004](../adr/004-migration-docs-structure.md), and the arming rule in
  [ADR-017](../adr/017-migration-rule-armed-at-v1-0-0.md).
  The GA exit criteria are in enhancement 0021 ("A beta line reaches GA only when its exit
  criteria hold"), which also holds the arming condition.

  Before `v1.0.0`, through the alpha and beta lines:

  - **No migration fragment was required or written.** Breaking changes are recorded by
    release-please in `CHANGELOG.md` and, with full design context, in
    `openspec/changes/archive/`.
  - **On the beta line, the migration note is the commit footer.** A breaking change landed
    only as a `feat!` commit whose `BREAKING CHANGE:` footer states how consumers migrate;
    release-please rendered that footer into the `CHANGELOG.md` entry of the `-beta.N` release
    it landed in. The rule is recorded in
    [ADR-010](../adr/010-beta-migration-notes-in-changelog.md).
  ```

- [x] 1.6 In `migrations/README.md`, rename `## Layout (armed at GA)` to `## Layout` and `## Enforcement (armed at GA)` to `## Enforcement`. Add this last bullet to the Enforcement list: "- None of these runs yet (https://github.com/open-platform-model/library/issues/290). Until they run, review checks the trailer and the fragment." Replace the comment `<!-- generated at release; empty pre-GA -->` with `<!-- generated at release by the graduation job; empty until the first fragment -->`.
- [x] 1.7 In `MIGRATIONS.md`, replace "(dormant until GA, CI-enforced after)" with "(armed at `v1.0.0`)". In `AGENTS.md`, replace the bullet that starts "Before pre-GA, a kernel-surface break" with:

  ```markdown
  - On the beta line a kernel-surface break wrote no migration fragment: it landed only as a `feat!`
    commit whose `BREAKING CHANGE:` footer is the migration note the CHANGELOG shows (ADR-010). From
    `v1.0.0` a break needs a migration fragment under `migrations/`, or a `Migration: none, <reason>`
    trailer, per the policy there (ADR-017). When a signature changes, check the effect on `cli/`
    and `opm-controller/`.
  ```

  In the layout block of `AGENTS.md`, replace "(dormant through beta until GA, ADR-004)" with "(armed at v1.0.0, ADR-004 and ADR-017)". In `references/package-map.md`, replace "(dormant through beta until GA, CI-enforced after - ADR-004; beta notes live in the CHANGELOG footer, ADR-010)" with "(armed at v1.0.0, ADR-004 and ADR-017; beta-line notes live in the CHANGELOG footer, ADR-010)".
- [x] 1.8 Write `adr/017-migration-rule-armed-at-v1-0-0.md`: the rule is armed at `v1.0.0`, review enforces it until the gates of library issue 290 run, and the api-diff check fails a break of an exported type or signature. Begin the Status of `adr/004-migration-docs-structure.md` with "Superseded by ADR-017 (2026-12-21): the rule is armed at `v1.0.0` and review enforces it until the gates exist. The layout and the correlation rule below stay in force. Earlier: Accepted." In the Status of `adr/010-beta-migration-notes-in-changelog.md`, add after "Implemented by `adopt-beta-release-line`.": " Amended 2026-12-21 by `library-1-0-0`: `v1.0.0` ends the beta line and arms the fragment rule of ADR-004 as ADR-017 records it; the gates come later (library issue 290), and review enforces the fragment rule until then." In the Status of `adr/012-matching-stays-in-the-library-glue.md`, add a last line: "Amended 2026-12-21 by `library-1-0-0`: the Go fold of the provider set is no longer \"removed before GA\". It stays through the 1.x line, because its removal is a behaviour break that only a new major can carry."
- [x] 1.9 In `opm/catalog/provides.go`, replace the sentence of the `providesFold` doc comment "It is removed before GA, after catalog_opm is republished against a core that derives `provides`." with "It stays through the 1.x line, because its removal is a behaviour break that only a new major can carry." In `references/walkthrough-decisions.md`, row h2, add after "until before GA.": " Amended 2026-12-21: the fallback stays through the 1.x line, by the owner's decision at the 1.0.0 release (change `library-1-0-0`)."
- [x] 1.10 In `references/ci-gates.md`, replace "The route for a deliberate break after GA is an open point for GA (the archived add-api-diff-check change)." with "The route for a deliberate break after `v1.0.0` is still open. Until the gates of https://github.com/open-platform-model/library/issues/290 run, the check fails a break of an exported type or signature and names the folder `migrations/unreleased/`, and review finds a break of documented behaviour (ADR-017)." In the same file and in `.tasks/api-diff.sh`, change "so `v0.7.0` does not decide while the beta line runs" to "so an older tag such as `v0.7.0` never decides". The delta `specs/api-diff-check/spec.md` states that the fail-mode job names the folder, not a fragment.
- [x] 1.11 Search the repo outside `openspec/changes/archive/`, `CHANGELOG.md`, `adr/` and `references/walkthrough-decisions.md` for "dormant until GA", "dormant through beta", "CI-enforced after", "armed at GA", "resolves the retired", "removed before GA", "an open point for GA" and "Beta promise"; no file of the repo outside this change folder holds one.
- [x] 1.12 Run the validation gates `task fmt`, `task vet`, `task lint` and `task test`, then `task check:commit`, `task cite-lint` and `openspec validate library-1-0-0 --strict`; all pass.
