## ADDED Requirements

### Requirement: The base branch of the comparison follows the pull request
In CI the base commit SHALL be on the base branch of the pull request. A local run SHALL take the merge base with `origin/main`, or with `origin/<branch>` when the caller names a base branch, and SHALL fail when the named branch is not in the clone.

#### Scenario: A pull request into v1
- **WHEN** the check runs on a pull request whose base is `v1`
- **THEN** the base commit is on `v1`

#### Scenario: A local run of a branch off v1
- **WHEN** a maintainer runs `task api:diff BASE_BRANCH=v1`
- **THEN** the base commit is the merge base of `HEAD` and `origin/v1`

#### Scenario: A named base branch that is missing
- **WHEN** the named branch is not in the clone
- **THEN** the check exits 2 and says to fetch it
