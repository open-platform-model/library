## MODIFIED Requirements

### Requirement: The generated module file pins core at the kernel's default schema module version and Roots derives that pin plus every entry's catalog
The generated `cue.mod/module.cue` SHALL pin `opmodel.dev/core@v1` at the version carried by the kernel's default schema module identifier. The dependency roots `Roots` derives SHALL be that core pin plus every entry's catalog, disabled entries included, with bare SemVer canonicalised to the `v`-prefixed form `cue.mod` requires.

#### Scenario: Default core pin

- **WHEN** roots are derived from entries with `Roots`
- **THEN** the roots contain `opmodel.dev/core@v1` at the version of `schema.DefaultSchemaModule` and one root per entry
