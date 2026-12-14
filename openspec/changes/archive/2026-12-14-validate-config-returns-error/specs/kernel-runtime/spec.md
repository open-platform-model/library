# Spec Delta

## MODIFIED Requirements

### Requirement: Layered validation and instance processing live on the Kernel
The canonical Go implementation of layered values validation and of instance processing (concreteness assertion and metadata decoding on a built instance spec) SHALL live on the `*Kernel` receiver in `opm/kernel/`. Instance processing SHALL be kernel-internal: it is reached only through `AcquireInstanceFromDir` and `SynthesizeInstance` and is not an exported method.

#### Scenario: ValidateConfigDetailed is a kernel method

- **WHEN** a caller invokes `k.ValidateConfigDetailed(schema, sources)`
- **THEN** the method unifies the sources in order, then validates the merged value with concreteness enforced and returns a CUE-native error, or nil when the values satisfy the schema
- **AND** it returns no CUE value
- **AND** no `opm/validate/` or `opm/helper/values/` import is required by callers

#### Scenario: ValidateConfig is a kernel method

- **WHEN** a consumer inspects the exported methods of `Kernel`
- **THEN** `ValidateConfig` does not exist; `ValidateConfigDetailed` is the one validation method and runs the full Tier-2 schema validation directly

#### Scenario: ValidateConfigPartial is a kernel method

- **WHEN** a consumer inspects the exported methods of `Kernel`
- **THEN** `ValidateConfigPartial` does not exist
- **AND** the partial-validation pass (type errors, disallowed fields and pattern violations on fields that are set, missing fields not flagged) is an unexported kernel internal used by `AcquireInstanceFromDir` to attribute extra-values errors to their sources

#### Scenario: ProcessModuleInstance is a kernel method

- **WHEN** a consumer inspects the exported methods of `Kernel`
- **THEN** `ProcessModuleInstance` does not exist; instance processing is an unexported kernel internal
- **AND** both `AcquireInstanceFromDir` and `SynthesizeInstance` assert concreteness on the built spec via `spec.Validate(cue.Concrete(true))` (CUE stdlib) and on the values unified with `#config` (see "Instance verbs refuse an unset required config value"), decode instance metadata, and return a `*module.Instance`

### Requirement: Returned values keep their operation's runtime alive while the caller holds them
The values an operation returns (an artifact's `Package`) SHALL keep that operation's runtime alive for exactly as long as the caller holds them. Validation returns no value, so a call of `ValidateConfigDetailed` SHALL leave its caller nothing that keeps a runtime alive.

#### Scenario: A held value keeps its operation's runtime alive

- **WHEN** a caller holds an artifact's `Package`
- **THEN** the value keeps that operation's runtime alive for exactly as long as the caller holds it
- **AND** a caller that has validated values holds no value from that call
