## MODIFIED Requirements

### Requirement: No Library-Defined Display Helper

The library SHALL NOT expose a print helper, formatter, or any other presentation-layer function for validation errors. Constitution principles I (Kernel Neutrality) and IV (Composability via Stable Contracts) place output formatting and presentation outside the library's contract; frontends own their own display. The findings of `errors.Explain` (`opm/errors`) are data and are no display helper.

#### Scenario: No PrintErrors symbol in opm/kernel

- **WHEN** a developer searches `opm/kernel/` for `PrintErrors`, `FormatErrors`, or any similar formatter
- **THEN** no exported symbol with that purpose exists
- **AND** the library does not import a presentation-only sink (no `io.Writer`-taking validation helper)

#### Scenario: Frontends use cueerrors.Print or roll their own

- **WHEN** a frontend wants to render validation errors
- **THEN** it calls `cuelang.org/go/cue/errors.Print` directly for raw CUE-formatted output
- **OR** it walks `cueerrors.Errors(err)` plus `cueerrors.Positions(ce)` and renders in whatever shape its consumer needs (CLI prose, K8s status conditions, XR composition status, IDE diagnostics)
- **AND** schema-internal path prefixes (`#module.#config.`, `#config.`) are stripped at the frontend if user-facing display requires it

### Requirement: ConfigValidationError projects nothing and the library has no parallel walking API and none of the retired error names
`ConfigValidationError`: it SHALL NOT project, group, re-order or reword the CUE errors, and the library SHALL NOT provide a formatting API, or a reading of errors beside `cuelang.org/go/cue/errors` other than `Explain` with its plain data (see `error-findings`). The names `ConfigError`, `ValidationError`, `FieldError`, `ErrorLocation`, `GroupedError`, `MultiSourceError`, `LayerError`, `DetailedError` and `CatalogCoreMismatchError` SHALL NOT exist as exported symbols anywhere in the library.

#### Scenario: opm/errors carries no validation projections

- **WHEN** a developer reads `opm/errors/`
- **THEN** its exported identifiers are the acquisition and synthesis sentinels, the acquisition identity error (`IdentityError`), `TransformError`, the fetch and resolution classification, the render verdict rows and refusal causes (skew, routing, contract, demand, unmatched-component and core-floor), the two core major causes (`CoreMajorMismatchError` with its entry type `CoreMajorModule`, for a platform with a module on another core major than the kernel, and `ModuleCoreMissingError` for a module without the core major of the kernel), the one validation marker `ConfigValidationError`, which wraps a CUE validation error and projects nothing, and `Explain` with `Explanation`, `Finding`, `FindingKind`, `Position` and `MaxFindings`
- **AND** no `ConfigError`, `ValidationError`, `FieldError`, `ErrorLocation`, `GroupedError` or `CatalogCoreMismatchError` types are present

#### Scenario: Frontends rely on cuelang.org/go/cue/errors

- **WHEN** a frontend wants per-position iteration over validation errors
- **THEN** it imports `cuelang.org/go/cue/errors` and uses `errors.Errors(err)` plus `errors.Positions(ce)` to walk the tree
- **AND** the library provides no other walking API than `Explain`
