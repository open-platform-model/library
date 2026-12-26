## ADDED Requirements

### Requirement: Findings hide values and keep the words of the rule
Where a finding may not quote a value, it SHALL still show the words of the message that are no value: the text a schema writes inside `error()`, the name of a function, a count and a bound that holds no text. What a message puts into those words SHALL stay hidden. A message built before `error()` receives it SHALL keep its quoted words hidden.

#### Scenario: A rule written in the schema

- **WHEN** a render fails on an `error()` whose text quotes the accepted words and interpolates the refused value
- **THEN** the finding shows the accepted words and not the value

### Requirement: One unmet rule of several fields is one finding
Where a rule wants one of several fields set and none is, the explanation SHALL give one finding that names the fields, and no finding for each of them.

#### Scenario: A mount without a source

- **WHEN** a struct under `matchN(1, ...)` sets none of the fields of its forms
- **THEN** there is one finding `missing value: set one of` with the field names

### Requirement: A refused choice of a component lists its constants
Where the value of a field of a component is refused by every constant of a choice, the finding SHALL list the constants, also for an error that carries no knowledge of the kernel, and SHALL NOT quote the refused value there.

#### Scenario: A wrong word

- **WHEN** a component sets a word that none of the constants allow
- **THEN** the finding lists the accepted constants

### Requirement: A broken data file says why
A finding about a JSON file SHALL give the reason of the JSON reader when the character it quotes is no letter or digit, and a finding about a number that cannot be read SHALL say that it may be too large.

#### Scenario: A comma before a brace

- **WHEN** a JSON values file holds a comma before a closing brace
- **THEN** the finding names the unexpected brace

### Requirement: A cut or foreign registry answer is said to be one
A registry answer that is cut before its end SHALL read as a closed connection, and a web page in place of an answer as a web page, also when CUE words the failure as a package it cannot find. The finding SHALL name the module that failed, not the import CUE met first.

#### Scenario: A dependency of the graph is cut

- **WHEN** the module file of one dependency is cut while another is imported
- **THEN** one finding names the cut module and no finding says to check the import path
