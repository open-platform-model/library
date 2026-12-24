## MODIFIED Requirements

### Requirement: No Utility Methods on Kernel

The Kernel SHALL expose only the pipeline it runs (acquire, validate, synthesize, render) and the reading of its values sources (`LoadSourceFromFile`, `LoadSourceFromBytes`, `SourceJSON`, `IgnoredSourceFields`), none of which returns a `cue.Value`. It SHALL NOT expose a finalization, constraint-stripping, raw-load or other value-utility method.

#### Scenario: No finalization method on the Kernel

- **WHEN** a consumer inspects the exported methods of `Kernel` and the exported identifiers of `opm/kernel`
- **THEN** neither `Finalize` nor `FinalizeValue` exists
- **AND** no method accepts a second, narrowed components value: the render build reads the imported instance's `components` once, for matching and execution alike

#### Scenario: No raw-load methods on the Kernel

- **WHEN** a consumer inspects the exported methods of `Kernel`
- **THEN** none of `LoadModulePackage`, `LoadPlatformPackage`, `LoadInstancePackage`, `NewModuleFromValue`, `NewPlatformFromValue` exists
- **AND** a caller that wants the raw value of an acquired artifact reads its `Package` field

### Requirement: LoadSourceFromFile reads and parses a file
The `*Kernel.LoadSourceFromFile(path string)` method SHALL read the file at `path`, check it by its format, and return a `Source` whose `Data` is the file's bytes and whose `Origin` is the file's absolute path; `Source` carries no other label. The method SHALL NOT evaluate CUE.

#### Scenario: Syntax errors fail at load, schema errors at use

- **WHEN** a caller invokes `k.LoadSourceFromFile(path)` on a file that does not parse in its format
- **THEN** the call returns an error positioned at the file's path and no `Source`
- **AND** a file that parses but violates a module's `#config` loads fine and fails, positioned at the file's path, in the operation that applies it

### Requirement: A compiled file source unwraps a top-level values field
For a source of requirement "LoadSourceFromFile reads and parses a file", a kernel operation SHALL load a CUE file through cue/load at the file's directory, so its imports resolve, and SHALL read a JSON or YAML file as data. It SHALL build either in its own context, and:
- If the evaluated value contains a top-level `values:` field whose `Exists()` is true and `Err()` is nil, the compiled source SHALL be that field.
- Otherwise the compiled source SHALL be the whole evaluated value.

#### Scenario: Values file is auto-unwrapped

- **WHEN** a caller invokes `k.LoadSourceFromFile("./values.cue")` against a file containing `values: { foo: "bar" }` and passes the source to `ValidateConfigDetailed`
- **THEN** the value validated is the inner `{ foo: "bar" }` value
- **AND** `Source.Origin` is the absolute path of `values.cue`

#### Scenario: File without values field passes through

- **WHEN** a caller invokes `k.LoadSourceFromFile("./flat.cue")` against a file with no top-level `values:` field and passes the source to `ValidateConfigDetailed`
- **THEN** the whole file value is validated
- **AND** `Source.Origin` is populated as above
