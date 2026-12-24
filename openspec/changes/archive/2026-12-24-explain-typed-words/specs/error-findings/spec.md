## ADDED Requirements

### Requirement: Findings repeat no word typed where a value belongs

A finding SHALL NOT repeat a name, a call, a selector or other raw text of something the user typed where a value belongs, in a values source, an instance package or `debugValues`, and SHALL NOT show the name of a field below a secret. While a module or catalog is built, constants of its own code and schema SHALL be shown, outside `debugValues`. A file path or the name of a module SHALL NOT be cut.

#### Scenario: Text without quotes

- **WHEN** a value is typed without its quotes
- **THEN** the finding says that this is not a value and to put text in quotes, and does not hold the text

#### Scenario: A module's own choice

- **WHEN** a module's component sets a value that none of the accepted constants allow
- **THEN** the finding shows the refused value and the accepted ones

#### Scenario: A wrong identity

- **WHEN** a module's version or module path has the wrong form
- **THEN** the finding says the form that is wanted
