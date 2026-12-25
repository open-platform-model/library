## REMOVED Requirements

### Requirement: A refused choice of a component lists its constants
**Reason**: An arm of a choice can be the value of a reference, a secret one too, and a CUE error does not tell it from a literal.
**Migration**: A module acquired through the kernel still shows its own constants.

## MODIFIED Requirements

### Requirement: Findings hide values and keep the words of the rule
Where a finding may not quote a value, it SHALL still show the words written inside a schema's `error()`, the name of a function and a count. What is interpolated into those words SHALL stay hidden, as SHALL a bound inside the error of a function. A text built or joined before `error()` receives it SHALL keep its quoted words hidden.

#### Scenario: A rule written in the schema

- **WHEN** a render fails on an `error()` whose text quotes the accepted words and interpolates the refused value
- **THEN** the finding shows the accepted words and not the value

#### Scenario: An arm that is a value

- **WHEN** a component refuses a word by a choice that takes one arm from a secret or from another value of the user
- **THEN** no finding holds that value
