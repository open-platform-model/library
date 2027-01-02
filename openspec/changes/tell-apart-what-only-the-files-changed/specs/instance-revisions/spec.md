## ADDED Requirements

### Requirement: Versions that only the files change are told apart

When one of two versions has `Restore` `PackageFields` or `LocalModule`, they SHALL be the same only when their render digests are equal too, and not empty. This SHALL hold for `SameVersion`, `Add`, `LastHealthy` and `LeftBehind`.

#### Scenario: A memory limit is added to the files

- **WHEN** the newest entry is `Exact`, and the same module, version and values come with `PackageFields` and another digest
- **THEN** there is a new entry

#### Scenario: Back from it

- **WHEN** entry 1 was seen healthy, and entry 2 has the same module, version and values, is `PackageFields` and has another digest
- **THEN** `LastHealthy` returns entry 1

#### Scenario: A changed module from a folder

- **WHEN** the newest entry is `LocalModule` and the same version comes with another digest
- **THEN** there is a new entry

#### Scenario: The same files again

- **WHEN** the newest entry is `PackageFields` and the same version comes with the same digest, checked or not
- **THEN** there is no new entry

## MODIFIED Requirements

### Requirement: The same version brings the newest entry up to date

When the next version is the same as the newest entry, `Add` SHALL add no entry. It SHALL take the render digest and the catalogs of the next version into the newest entry and leave its number, its times and its `RestoredFrom` as they are. It SHALL take `Restore` and `PackageFields` too, but when the digest is as before and the next version was not checked, or when the entry is `TooLarge`, the entry SHALL keep its own.

#### Scenario: Nothing changed

- **WHEN** the next version equals the newest entry, also in its render digest
- **THEN** the list is the same as before, also when the caller gives a later time

#### Scenario: A newer catalog alone

- **WHEN** only the render digest and the catalogs differ
- **THEN** the newest entry has the new ones, its number and `AppliedAt` are as before, and there is no new entry

#### Scenario: Checked later

- **WHEN** the newest entry has no `Restore`, and the same version comes with the same digest and `PackageFields`
- **THEN** the newest entry has `PackageFields` and the names

#### Scenario: Not checked this time

- **WHEN** the newest entry is `Exact`, and the same version comes without `Restore`
- **THEN** it stays `Exact` with the same digest, and has no `Restore` with another one

### Requirement: A field that only the files set lets a version through

When the entry, or the version given, has `Restore` `PackageFields` or `LocalModule`, `LeftBehind` SHALL return the entry only when the render digest is equal too.

#### Scenario: Another memory limit in the files

- **WHEN** entry 3 was left, is `PackageFields`, and its version is given with another render digest
- **THEN** it returns none

#### Scenario: A memory limit that is new in the files

- **WHEN** entry 3 was left and is `Exact`, and its version is given with `PackageFields` and another render digest
- **THEN** it returns none
