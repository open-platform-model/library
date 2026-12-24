## Why

A values file in JSON or YAML is accepted and then ignored on the instance path: the build succeeds with the default values. `cue/load` does not treat such a file as part of a CUE package, so the source builds to an empty value. A field beside `values` in a values file is dropped the same way.

## What Changes

- `Kernel.LoadSourceFromFile` reads `.json`, `.yaml` and `.yml` files (any case) as data, beside `.cue`, on every path that takes a source.
- A JSON or YAML file is refused when it holds more than one document, a top level that is not a map, a key twice, or a field beside `values`.
- A file with another extension, or none, is refused unless it is empty.
- `Kernel.SourceJSON` returns the values of one source as JSON, for a frontend that merges values itself.
- `Kernel.IgnoredSourceFields` lists the fields of a CUE file beside `values` that nothing applies, so that a frontend can warn.
- `docs/getting-started.md` describes the formats and the upgrade.

## User stories

- As an operator who comes from Helm, I want to pass a YAML values file, so that its values are applied.
- As an operator, I want a refusal that names a value that would be dropped, so that I do not ship the defaults by mistake.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `config-validation`: the formats of a values source and the refusals.
- `kernel-runtime`: the two new methods, and what `LoadSourceFromFile` reads.

## Impact

**SemVer: MINOR.** Two methods are added. No signature changes. A file that was accepted and ignored is now applied or refused. A CUE file works as before. Affected package: `opm/kernel`. Downstream: `cli` uses the new methods for its controller values and its warning.

## Enhancement

None.
