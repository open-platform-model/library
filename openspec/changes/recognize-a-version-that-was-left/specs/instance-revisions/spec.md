## ADDED Requirements

### Requirement: A version that somebody went back from is recognized

`LeftBehind` SHALL return the latest entry that is the same version as the one given, when the entry with the next number is a way back. It SHALL return none when the newest entry is the same version as the one given, when no entry is, or when the entry with the next number is not in the list. It SHALL leave the list as it is.

#### Scenario: The version that was left

- **WHEN** entry 4 is a way back from 3 to 2, and the version of 3 is given
- **THEN** it returns entry 3

#### Scenario: The version that came back

- **WHEN** entry 4 is a way back from 3 to 2, and the version of 2 is given
- **THEN** it returns none

#### Scenario: A change in the values

- **WHEN** the version given differs from entry 3 in one value
- **THEN** it returns none

#### Scenario: A newer catalog alone

- **WHEN** the version of 3 is given with another render digest
- **THEN** it returns entry 3

#### Scenario: Another version in between

- **WHEN** entry 5 is a new version after the way back 4, and the version of 3 is given
- **THEN** it returns entry 3

#### Scenario: Applied again on purpose

- **WHEN** entry 5 is the version of 3 again, entry 6 is another version, and the version of 3 is given
- **THEN** it returns none

### Requirement: A field that only the files set lets a version through

When the entry has `Restore` `PackageFields`, `LeftBehind` SHALL return it only when the render digest is equal too.

#### Scenario: Another memory limit in the files

- **WHEN** entry 3 was left, is `PackageFields`, and its version is given with another render digest
- **THEN** it returns none
