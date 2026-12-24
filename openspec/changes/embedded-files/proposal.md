## Why

A module that embeds a data file (`_data: _ @embed(file=data.json)`, or `glob=`) does not render (library#187). The staged overlay holds only `.cue` files, so every build that re-keys or serves the overlay under another root cannot find the data file.

## What Changes

- The overlay also holds exactly the files that an embed attribute in one of its `.cue` files names. Every other non-CUE file stays out.
- A module, catalog or instance package that embeds a data file renders from a directory, from the registry and through synthesis.
- A missing file or an empty glob stays a build error with CUE's own message.
- `docs/getting-started.md` says how to embed a data file.

## User stories

- As a module author, I want to embed a data file in my module, so that I do not copy its content into CUE.
- As an operator, I want a published module that embeds a file to render, so that the controller can apply it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `artifact-types`: the overlay of an overlay-mode source holds the embedded files.
- `registry-module-loading`: the staged overlay of a fetched module holds the embedded files.

## Impact

**SemVer: PATCH.** No exported identifier or signature changes. `Source.Overlay` of an artifact that embeds files gets more entries, so a consumer that assumes that every entry is CUE would see data files. Affected packages: `opm/internal/sourcetree`; doc comments in `opm/internal/loader` and `opm/kernel`. Downstream: `cli` and `opm-controller` need no code change.

## Enhancement

None.
