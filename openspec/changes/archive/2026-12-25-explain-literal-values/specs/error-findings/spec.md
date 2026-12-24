## MODIFIED Requirements

### Requirement: Findings repeat no word typed where a value belongs

A finding SHALL NOT repeat raw text of something the user typed where a value belongs, nor the name of a field below a secret, and SHALL quote a value only where a source writes it as a literal. While a module or catalog is built, its own constants SHALL be shown. A file path or the name of a module SHALL NOT be cut.

#### Scenario: Text without quotes

- **WHEN** a value is typed without its quotes
- **THEN** the finding says that this is no value and no known name, to put text in quotes or check the name, and does not hold the text

#### Scenario: A module's own choice

- **WHEN** a module's component sets a value that none of the accepted constants allow
- **THEN** the finding shows the refused value and the accepted ones

#### Scenario: A wrong identity

- **WHEN** a module's version or module path has the wrong form
- **THEN** the finding says the form that is wanted

#### Scenario: A field filled from a secret

- **WHEN** a plain field takes a secret by a reference or an interpolation and is refused
- **THEN** no finding holds the secret

#### Scenario: A mistake in a schema

- **WHEN** the first place of an unresolved name is in a module's schema
- **THEN** the finding names it
