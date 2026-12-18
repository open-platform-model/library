## MODIFIED Requirements

### Requirement: ConfigValidationError projects nothing and the library has no parallel walking API and none of the retired error names
`ConfigValidationError`: it SHALL NOT project, group, re-order or reword the CUE errors, and the library SHALL NOT provide a walking or formatting API beside `cuelang.org/go/cue/errors`. The names `ConfigError`, `ValidationError`, `FieldError`, `ErrorLocation`, `GroupedError`, `MultiSourceError`, `LayerError`, `DetailedError` and `CatalogCoreMismatchError` SHALL NOT exist as exported symbols anywhere in the library.

#### Scenario: opm/errors carries no validation projections

- **WHEN** a developer reads `opm/errors/`
- **THEN** its exported identifiers are the acquisition and synthesis sentinels, the acquisition identity error (`IdentityError`), `TransformError`, the fetch and resolution classification, the render verdict rows and refusal causes (skew, routing, contract, demand, unmatched-component and core-floor), the two core major causes (`CoreMajorMismatchError` with its entry type `CoreMajorModule`, for a platform with a module on another core major than the kernel, and `ModuleCoreMissingError` for a module without the core major of the kernel), and the one validation marker `ConfigValidationError`, which wraps a CUE validation error and projects nothing
- **AND** no `ConfigError`, `ValidationError`, `FieldError`, `ErrorLocation`, `GroupedError` or `CatalogCoreMismatchError` types are present

#### Scenario: Frontends rely on cuelang.org/go/cue/errors

- **WHEN** a frontend wants per-position iteration over validation errors
- **THEN** it imports `cuelang.org/go/cue/errors` and uses `errors.Errors(err)` plus `errors.Positions(ce)` to walk the tree
- **AND** the library does not provide a parallel walking API
