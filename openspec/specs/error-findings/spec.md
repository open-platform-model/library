# error-findings Specification

## Purpose

The findings that `errors.Explain` reads off an error of the kernel, so that every frontend tells a user the same thing about the same failure.

## Requirements

### Requirement: Explain reads an error of the kernel as findings

`opm/errors` SHALL export `Explain(err error) Explanation`, which gives at least one finding for every non-nil error and does not change the error. A finding SHALL hold its kind, the path in the user's terms, a message without the path and positions, and its positions, those inside published modules apart from those in the caller's files. No finding SHALL name a Go function, a staging directory or a cache path of the library.

#### Scenario: A field the module does not have

- **WHEN** values set a field that `#config` does not have and that differs from a known field by one letter
- **THEN** the finding's path is `values.<field>` and its message names the known field

#### Scenario: Common refusals are simple sentences

- **WHEN** a value has another type, lies outside a bound, fails a pattern, differs from another source or is missing
- **THEN** the finding says so with what is wanted, and with the value where it may be quoted

#### Scenario: A wrong value in an instance directory

- **WHEN** a component reads a value that the module's `#config` refuses, and the instance package therefore does not build
- **THEN** the finding names `values.<field>` and the user's file and line, not the component's workings

#### Scenario: A plain value where a group of fields is wanted

- **WHEN** a string is given for `image`, whose schema declares `repository`, `tag` and `digest`
- **THEN** the finding reads `values.image: got a string, want a group of fields: repository, tag, digest`, with at most four names and none for a secret

#### Scenario: A disjunction is one finding

- **WHEN** a value fails every branch of a disjunction
- **THEN** one finding reports the field, and it names a side, a form or a known field only when that is certain

#### Scenario: Positions inside a module

- **WHEN** a finding has a position in a published module
- **THEN** it is among the module positions with the module path and version

#### Scenario: A render refusal

- **WHEN** a render is refused for unresolved demands, unmatched components, version skew or a failed transformer
- **THEN** there is one finding for each row, under `components.<name>` where a component is concerned

#### Scenario: Two values files that differ

- **WHEN** two sources give different values for a plain field of `#config` that is no secret
- **THEN** the finding shows both values, for validation, synthesis and instance acquire

#### Scenario: A failed registry request

- **WHEN** a fetch fails, by itself, for a dependency or for an import of a values file
- **THEN** one finding names the module and version and says that the registry limits requests, failed, sent a damaged answer, did not answer or refused access, that its certificate is not trusted or its host name cannot be resolved, or that the module is not in the registry
- **AND** no failure reads as a package that cannot be found
- **AND** a failure that carries no coordinate is named by the module that its cause or a wrap around it holds
- **AND** a request that got no answer says what stopped it, and nothing of its address
- **AND** a not-found that carries no status reads `is not in the registry, or access to it is refused`, because a refused lookup reads the same

### Requirement: Findings are bounded

An `Explanation` SHALL list at most `MaxFindings` findings, no two with the same path and message, and SHALL count the rest. A quoted value SHALL be shortened.

#### Scenario: More findings than the limit

- **WHEN** values hold more unknown fields than `MaxFindings`
- **THEN** the explanation lists `MaxFindings` of them and counts the others

### Requirement: Findings quote a value only when it is surely no secret

A finding SHALL quote a value of the user only when the kernel knows the schema of its field and knows that neither the field nor anything above or below it is marked as secret: a plain value refused against the module's `#config` by `ValidateConfigDetailed`, `SynthesizeInstance` or `AcquireInstanceFromDir`, or an instance name or namespace. In every other case it SHALL name the type and not the value.

#### Scenario: A wrong value for a secret

- **WHEN** a value of the wrong type is given for a secret field, for its parent or for a field that takes its value from a secret
- **THEN** the finding names the field and does not hold the value

#### Scenario: A schema that is not known

- **WHEN** a render or a module build is refused
- **THEN** no finding holds a value of the user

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
