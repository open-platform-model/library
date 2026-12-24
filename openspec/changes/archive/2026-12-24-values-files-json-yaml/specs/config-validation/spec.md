## RENAMED Requirements

- FROM: `### Requirement: A Source pairs CUE source bytes with its origin and carries no cue.Value and no display label`
- TO: `### Requirement: A Source pairs a values payload with its origin and carries no cue.Value and no display label`

## MODIFIED Requirements

### Requirement: Source Loader Helpers

`*Kernel` SHALL expose two helpers that produce a `Source`: `LoadSourceFromFile` for a file and `LoadSourceFromBytes` for bytes. Each SHALL check the payload, `LoadSourceFromBytes` as CUE and `LoadSourceFromFile` by the format of the file, and position its error at `Origin`. Neither SHALL evaluate CUE. There SHALL be no string-input variant; a string is `[]byte(s)`.

#### Scenario: LoadSourceFromFile

- **WHEN** a caller invokes `k.LoadSourceFromFile(path string)`
- **THEN** the returned `Source` has `Origin` equal to the absolute path and `Data` equal to the file's bytes

#### Scenario: LoadSourceFromBytes

- **WHEN** a caller invokes `k.LoadSourceFromBytes(origin string, b []byte)`
- **THEN** the returned `Source` has `Origin = origin` and `Data = b`
- **AND** validation errors on the compiled source report `pos.Filename() == origin`

#### Scenario: Syntax errors fail at load

- **WHEN** either helper receives a payload that does not parse in its format
- **THEN** it returns an error positioned at `Origin` and no `Source`

#### Scenario: LoadSourceFromString

- **WHEN** a consumer inspects the exported methods of `Kernel`
- **THEN** `LoadSourceFromString` does not exist
- **AND** a caller holding a string compiles it via `k.LoadSourceFromBytes(origin, []byte(s))`

### Requirement: A Source pairs a values payload with its origin and carries no cue.Value and no display label
A `Source` pairs the values payload with its stable origin. The payload is CUE source, or the content of a JSON or YAML file when the origin names one. It SHALL carry no `cue.Value` and no display label, since a value is bound to the context that built it, presentation is outside the kernel's contract, and CUE positions carry the origin.

#### Scenario: Source struct shape

- **WHEN** a frontend constructs a `kernel.Source`
- **THEN** the struct exposes exactly two fields: `Data []byte` (the values payload) and `Origin string` (the stable identifier CUE positions report)
- **AND** the godoc on `Source` states that the kernel compiles `Data` with `cue.Filename(Origin)` in the context of the operation that uses it

## ADDED Requirements

### Requirement: The extension of a file-backed origin selects the format
For a file-backed `Source` the kernel SHALL read `Data` by the extension of `Origin`: `.cue` as CUE, and `.json`, `.yaml` and `.yml`, in any case, as data. It SHALL refuse a non-empty payload of a file with another extension, or none, naming the file. A `Source` whose origin names no file SHALL be CUE source. An empty file SHALL be "no values supplied", and so SHALL a YAML file that holds only comments. Every path that takes a source SHALL follow these rules.

#### Scenario: A YAML file is applied to an instance

- **WHEN** a YAML file that sets `replicas` is passed to `AcquireInstanceFromDir` or to `SynthesizeInstance`
- **THEN** the instance carries that value

#### Scenario: A file of another extension is refused

- **WHEN** a caller loads a non-empty `.txt` file, or a file with no extension
- **THEN** the error names the file and the supported extensions, and no value is applied

#### Scenario: An origin that names no file stays CUE

- **WHEN** bytes of CUE source have an origin that ends in `.yaml` and names no file
- **THEN** they are compiled as CUE

#### Scenario: Data and CUE files unify

- **WHEN** a YAML file and a CUE file state two values for one field
- **THEN** the operation fails with a conflict whose positions name both files and lines
- **AND** neither file overrides the other

### Requirement: A JSON or YAML values file is data and holds only values
The kernel SHALL read a JSON or YAML file as data: no import, reference or constraint is resolved, a string stays a string, and an int stays apart from a float. A top-level `values` field SHALL be unwrapped, else the whole document is the values. The kernel SHALL refuse, naming the file, a file with more than one YAML document, a top level that is not a map, a key twice in one map, and a field beside a top-level `values` field. Every error position SHALL name the user's file and line.

#### Scenario: A field beside values is refused

- **WHEN** a YAML file holds `values` and `replicas` at the top level
- **THEN** the load fails and the error names `replicas` and its line

#### Scenario: Two documents are refused

- **WHEN** a YAML file holds two documents
- **THEN** the load fails and the error says that a values file holds one

#### Scenario: A schema violation names the line

- **WHEN** a value of a JSON file violates the module's `#config`
- **THEN** the error positions name that file and the line of the value

### Requirement: The kernel reports what a CUE values file holds and does not apply
`IgnoredSourceFields` SHALL list the regular top-level fields of a CUE source that has a top-level `values` field, other than `values` and the fields that the file itself refers to, and SHALL refuse nothing for them.

#### Scenario: A forgotten field is listed

- **WHEN** a CUE file holds `values: {}` and `replicas: 7`
- **THEN** the list is `replicas`

#### Scenario: A helper that the values use is not listed

- **WHEN** a CUE file holds `base: 3` and `values: replicas: base`
- **THEN** the list is empty

### Requirement: The kernel returns the values of one source as JSON
`SourceJSON` SHALL return the values of a source as JSON, read by the same rules as every operation, with `values` unwrapped. A source with no values SHALL return nil and no error. A payload that is not concrete SHALL be an error at the source's positions.

#### Scenario: A file and its JSON form agree

- **WHEN** a CUE, a YAML and a JSON file state the same values
- **THEN** `SourceJSON` returns the same bytes for each
