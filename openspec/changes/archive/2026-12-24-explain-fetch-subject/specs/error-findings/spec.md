## MODIFIED Requirements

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
