## ADDED Requirements

### Requirement: The last healthy version is chosen

`LastHealthy` SHALL return the newest entry before the newest one that was seen healthy, that is not the same version as the newest entry, and that nobody went back from. It SHALL also return the entries between the two, newest first. When there is no such entry, it SHALL say so, and return every entry before the newest one as passed over.

#### Scenario: Two broken versions after a good one

- **WHEN** entries 1 and 2 were seen healthy, and 3 and 4 were not
- **THEN** it returns entry 2, and entry 3 as passed over

#### Scenario: The newest one looks healthy

- **WHEN** entries 1, 2 and 3 were seen healthy
- **THEN** it returns entry 2

#### Scenario: Nothing to go back to

- **WHEN** the list is empty, has one entry, or no entry before the newest one was seen healthy
- **THEN** it says that there is none

### Requirement: A version that somebody left is not chosen

`LastHealthy` SHALL treat a version as left when, of its entries before the newest one, the latest has a follower with the next number and a `RestoredFrom`.

#### Scenario: Back once more

- **WHEN** entries 1, 2 and 3 were seen healthy, and entry 4 is a way back to 2
- **THEN** it returns entry 1, and passes over 3, which was left, and 2, which runs now

#### Scenario: Back twice and once more

- **WHEN** entries 1, 2 and 3 were seen healthy, 4 is a way back to 2 and 5 is a way back to 1
- **THEN** there is no version to go back to

#### Scenario: A version that was left is applied again

- **WHEN** entry 2 was left by 3, a way back to 1, and entry 4 is the version of 2 again and was seen healthy, and 5 is another version
- **THEN** it returns entry 4

#### Scenario: The follower was dropped

- **WHEN** the list holds the healthy entry 1 and then entry 5, which is a way back to another one, and entry 6
- **THEN** entry 1 does not count as left

### Requirement: The values of the list have a limit

The values of all entries together SHALL NOT be larger than 256 KiB. `Add` SHALL drop the oldest entries until they fit, but not the two that it never drops. When the values of these two do not fit together, the newest one SHALL keep its entry without values and have `Restore` `TooLarge`.

#### Scenario: Ten large versions

- **WHEN** each version has 60 KiB of values and a fifth one is added
- **THEN** the list holds the newest four, or the newest three and the last healthy one when that is older

#### Scenario: One version above the limit

- **WHEN** a version with 300 KiB of values is added to a list with three small entries
- **THEN** it has an entry without values and with `TooLarge`, and the three entries stay

#### Scenario: Two that do not fit together

- **WHEN** the last healthy entry has 200 KiB of values and a version with 200 KiB is added
- **THEN** the last healthy one keeps its values, and the new entry is `TooLarge`

### Requirement: A version without its values is known by its digest

When one of two versions is `TooLarge`, they SHALL be the same when module path, module version and render digest are equal and the digest is not empty.

#### Scenario: The same large version again

- **WHEN** the newest entry is `TooLarge` and the same version with its values and the same digest is added
- **THEN** there is no new entry

#### Scenario: Another large version

- **WHEN** the digest differs
- **THEN** there is a new entry

## MODIFIED Requirements

### Requirement: The list keeps the limit but never drops the newest or the last healthy entry

`Add` SHALL drop the oldest entries until the list holds no more than the limit. It SHALL never drop the newest entry, or the one that `LastHealthy` chooses, also when the list then holds more than the limit. When `LastHealthy` chooses none, the last entry before the newest one that was seen healthy SHALL stay in its place. With a limit of 0 or less the list SHALL be empty.

#### Scenario: One too many

- **WHEN** ten healthy entries stand in a list with the limit 10 and another version is added
- **THEN** the oldest one is gone and the others keep their numbers

#### Scenario: Many versions that fail

- **WHEN** entry 1 was seen healthy and eleven later ones were not, with the limit 10
- **THEN** the list holds ten entries, and entry 1 is one of them

#### Scenario: The newest one counts as healthy too

- **WHEN** entry 1 was seen healthy, eleven later ones were not, the newest entry was, and the limit is 10
- **THEN** the list still holds entry 1

#### Scenario: The later healthy one was left

- **WHEN** entries 1 and 2 were seen healthy, entry 3 is a way back to 1 that was not, and eleven later ones were not, with the limit 10
- **THEN** the list holds entry 1 and not entry 2

#### Scenario: A lower limit

- **WHEN** the same version is given again and the limit went from 10 to 3
- **THEN** the list holds three entries

#### Scenario: A limit of one

- **WHEN** the limit is 1 and an entry before the newest one was seen healthy
- **THEN** the list holds the last of those and the newest one

#### Scenario: Remembering is turned off

- **WHEN** the limit is 0
- **THEN** the list is empty
