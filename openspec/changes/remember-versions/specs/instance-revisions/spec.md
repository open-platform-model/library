## ADDED Requirements

### Requirement: A version that differs from the newest one gets an entry

`Add` SHALL append an entry when the module path, the module version or the values differ from those of the newest entry, or when the list is empty. The entry SHALL have the number after that of the newest entry, or 1 in an empty list, whatever number the caller gives.

#### Scenario: Another value

- **WHEN** the newest entry is number 4 and the next version has the same module and another value
- **THEN** the list ends with number 5, which holds what the caller gave, and the entries before it are unchanged

#### Scenario: Another version of the module

- **WHEN** only the module version differs
- **THEN** the list has one more entry

#### Scenario: The first version

- **WHEN** the list is empty
- **THEN** it holds one entry with number 1

#### Scenario: There and back

- **WHEN** the next version equals the entry before the newest one
- **THEN** the list has one more entry, because the newest one differs

### Requirement: The same version brings the newest entry up to date

When module path, module version and values are those of the newest entry, `Add` SHALL add no entry. It SHALL take the render digest and the catalogs of the next version into the newest entry and leave its number, its times and its `RestoredFrom` as they are.

#### Scenario: Nothing changed

- **WHEN** the next version equals the newest entry, also in its render digest
- **THEN** the list is the same as before, also when the caller gives a later time

#### Scenario: A newer catalog alone

- **WHEN** only the render digest and the catalogs differ
- **THEN** the newest entry has the new ones, its number and `AppliedAt` are as before, and there is no new entry

### Requirement: Values are compared by meaning

Values SHALL be equal when they hold the same JSON data, whatever the order of keys, the white space or the spelling of a number. Whole numbers SHALL be compared exactly. Absent values, `null` and an empty object SHALL be equal. A field that is `null` SHALL differ from a field that is not there.

#### Scenario: Another order of keys

- **WHEN** the values hold the same fields in another order, and `1.0` in place of `1`
- **THEN** there is no new entry

#### Scenario: Large whole numbers

- **WHEN** one value is 9007199254740992 and the other 9007199254740993
- **THEN** there is a new entry

#### Scenario: No values

- **WHEN** the newest entry has no values and the next version has an empty object
- **THEN** there is no new entry

#### Scenario: A value that is null

- **WHEN** the values differ only in a field that is `null` in one and absent in the other
- **THEN** there is a new entry

### Requirement: The list keeps the limit but never drops the newest or the last healthy entry

`Add` SHALL drop the oldest entries until the list holds no more than the limit. It SHALL never drop the newest entry, or the last one before it that was seen healthy, also when the list then holds more than the limit. With a limit of 0 or less the list SHALL be empty.

#### Scenario: One too many

- **WHEN** ten healthy entries stand in a list with the limit 10 and another version is added
- **THEN** the oldest one is gone and the others keep their numbers

#### Scenario: Many versions that fail

- **WHEN** entry 1 was seen healthy and eleven later ones were not, with the limit 10
- **THEN** the list holds ten entries, and entry 1 is one of them

#### Scenario: The newest one counts as healthy too

- **WHEN** entry 1 was seen healthy, eleven later ones were not, the newest entry was, and the limit is 10
- **THEN** the list still holds entry 1

#### Scenario: A lower limit

- **WHEN** the same version is given again and the limit went from 10 to 3
- **THEN** the list holds three entries

#### Scenario: A limit of one

- **WHEN** the limit is 1 and an entry before the newest one was seen healthy
- **THEN** the list holds the last of those and the newest one

#### Scenario: Remembering is turned off

- **WHEN** the limit is 0
- **THEN** the list is empty

### Requirement: The newest entry is marked healthy once

`MarkHealthy` SHALL set the time of the newest entry when it has none yet, and SHALL change no other entry. An empty list SHALL stay empty.

#### Scenario: Seen healthy for the first time

- **WHEN** the newest entry has no `HealthyAt`
- **THEN** it has the given time

#### Scenario: Seen healthy again

- **WHEN** the newest entry has a `HealthyAt`
- **THEN** it keeps it

### Requirement: The functions leave their input alone

`Add` and `MarkHealthy` SHALL NOT change the list, an entry or the bytes of the values that the caller gave. Equal input SHALL give equal output.

#### Scenario: The caller keeps the old list

- **WHEN** a caller compares the list that it gave with the result
- **THEN** the list that it gave is as it was before the call
