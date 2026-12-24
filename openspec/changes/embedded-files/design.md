## Context

`sourcetree.OverlayFromFS` is the one walker behind every overlay: directory acquire and registry fetch. Synthesis clones the overlay and the render stage re-keys it under its own root, so a file that is not in the overlay is lost there.

## Decision

The walker reads each `.cue` file that holds `@extern(`, parses it, and asks CUE which files its embed attributes name (`embed.EmbeddedPaths` and `(*Embed).FindAll` of `cuelang.org/go/cue/inject/embed`). It adds those files to the overlay under the same rebased keys.

- The rules for a path or a glob (relative to the referring file, no parent reference, dot files only when the pattern names them) stay CUE's. The library does not read attributes itself.
- A parse error, an invalid attribute, a missing file and an empty glob are not reported by the walker. The build reports them with CUE's message and position.
- Only a regular file is carried.
- A file that matches but cannot be read fails the walk, as an unreadable `.cue` file does.

Alternative: carry every non-CUE file. Rejected: a directory acquire would read `.git` and any big file beside the module.

## Research & Decisions

### Paths given to CUE

**Context**: a package in a subdirectory, and a walk that starts below the root of its file system.
**Explored**: the source of the `embed` package at the pinned CUE release. `FindAll` joins the directory of the referring file with the pattern, on the file system it is given.
**Decision**: pass the walk path of the `.cue` file and the file system of the walk.
**Rationale**: the results are paths of that file system, so the rebase of the `.cue` files applies to them unchanged.

## Public surface

No change.

## Risks

- The walker reads embeds of every `.cue` file under the root, also of a file that the built package leaves out. Such a file adds entries that no build reads.
