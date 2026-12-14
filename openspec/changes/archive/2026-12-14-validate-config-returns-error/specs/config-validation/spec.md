# Spec Delta

## MODIFIED Requirements

### Requirement: Single Kernel Validation Primitive
The library SHALL expose exactly one validation method on `*Kernel` in `opm/kernel/`: `ValidateConfigDetailed(schema cue.Value, sources []Source) error`. The method SHALL return the error and no value. The kernel SHALL NOT expose a single-value or a partial-mode variant: a single value is a one-element `[]Source`, and partial validation is an internal mode of `AcquireInstanceFromDir` with extra values and of `SynthesizeInstance`, not a public entry.

#### Scenario: ValidateConfigDetailed signature and behavior

- **WHEN** a caller invokes `k.ValidateConfigDetailed(schema, sources)`
- **THEN** the method compiles each source in the schema's context with its `Origin` as the position filename, unifies the compiled values in stack order (`sources[0]`, then `sources[1]`, …), then validates the merged value against `schema` with concreteness enforced
- **AND** disallowed fields under closed schemas are reported with source positions via the internal `walkDisallowed` mechanism
- **AND** it returns a nil error when the merged value satisfies the schema
- **AND** the error of a failed validation step is a `*ConfigValidationError` whose `Err` implements `cuelang.org/go/cue/errors.Error`, and the returned error is walkable via `cueerrors.Errors(err)`

#### Scenario: The method returns one result

- **WHEN** a consumer inspects the type of the method `ValidateConfigDetailed` of `*Kernel`
- **THEN** the method has exactly one result
- **AND** the type of that result is `error`

#### Scenario: No single-value or partial variant is exported

- **WHEN** a consumer inspects the exported methods of `Kernel` and the exported identifiers of `opm/kernel`
- **THEN** none of `ValidateConfig`, `ValidateConfigPartial`, `ValidateOption` or `Partial` exists
- **AND** `ValidateConfigDetailed` accepts no option arguments

#### Scenario: Empty inputs short-circuit to success

- **WHEN** `ValidateConfigDetailed` receives an empty `[]Source`, a zero schema, or sources whose merged value does not exist
- **THEN** the method returns a nil error without performing validation
- **AND** the behavior is documented as "no values supplied"

#### Scenario: Errors carry source positions when filename was set at compile time

- **WHEN** validation of a `Source` produces an error
- **THEN** for every error at a field a Source sets (a type, constraint or disallowed-field violation), `cueerrors.Positions(ce)` includes a position whose `Filename()` equals that Source's `Origin`, because the kernel compiled that source under its `Origin`
- **AND** for a disallowed-field violation that position is the primary `Position()`
- **AND** a concreteness error for a field no source sets may carry no source position
- **AND** a disjunction's summary error (`N errors in empty disjunction`) may carry no position; each of its per-branch errors includes the Source's `Origin`
- **AND** positions contributed by the schema carry the schema's own filenames
