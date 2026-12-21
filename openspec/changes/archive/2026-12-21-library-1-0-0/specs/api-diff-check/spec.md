## MODIFIED Requirements

### Requirement: The base tag decides between warning and failing
The check SHALL derive its outcome from the base release tag alone: when the tag has a prerelease suffix it SHALL warn and pass, and when the tag is a release it SHALL fail on any incompatible change of the pull request. In both modes it SHALL name the base tag and each change. No repository variable or input SHALL change the mode in CI. Source: ADR-013, decision j4; ADR-010; ADR-004; CONSTITUTION VI.

#### Scenario: A breaking change on the beta line

- **WHEN** the base tag is `v1.0.0-beta.4` and the pull request makes an incompatible change
- **THEN** the job passes, shows each change as a warning annotation and writes a job summary naming the `feat!` commit and `BREAKING CHANGE:` footer the change needs

#### Scenario: A breaking change after GA

- **WHEN** the base tag is a release such as `v1.0.0` and the pull request makes an incompatible change
- **THEN** the job fails, shows each change as an error annotation and names the folder `migrations/unreleased/` for the migration fragment, or the `Migration: none, <reason>` trailer, that the change needs

#### Scenario: A compatible pull request

- **WHEN** the pull request makes no incompatible change
- **THEN** the job passes and says the change adds no incompatible change since the base tag

#### Scenario: No release tag is reachable

- **WHEN** no `v[0-9]*` tag is reachable from the base commit, as in a shallow clone
- **THEN** the job fails and says to fetch the tags, in warn mode too

### Requirement: The check states the remedy of its mode
In warn mode the check SHALL state that a breaking change needs a `feat!` commit with a `BREAKING CHANGE:` footer (ADR-010); in fail mode it SHALL state that a breaking change is MAJOR and needs a migration fragment under `migrations/unreleased/`, or a `Migration: none, <reason>` trailer, per `migrations/README.md` (ADR-017). Source: ADR-013, decision j4; ADR-010; ADR-017; CONSTITUTION VI.

#### Scenario: Each mode states its remedy

- **WHEN** the check reports a breaking change in warn mode, and again in fail mode
- **THEN** warn mode states that the change needs a `feat!` commit with a `BREAKING CHANGE:` footer, and fail mode states that the change is MAJOR and needs a migration fragment under `migrations/unreleased/`, or a `Migration: none, <reason>` trailer, per `migrations/README.md`
