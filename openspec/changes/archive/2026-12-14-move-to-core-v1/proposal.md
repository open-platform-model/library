# Proposal

## Why

The tools release 1.0.0 on core 1.2.0, because a stable release cannot build on a beta. The kernel still builds on `opmodel.dev/core@v2.0.0-beta.4`, and the catalog's `main` is already on core 1. A kernel on one core major does not render with a catalog on the other: CUE 0.17 fails in the transformers that join lists. So the kernel and its catalog pin move to core 1 together, in this change (tracker: open-platform-model/.github issue 38).

## What Changes

- **BREAKING**: `schema.DefaultSchemaModule` becomes `opmodel.dev/core@v1.2.0`. The core path that the platform module helper and the provider set use (`platformmodule.CorePath`) becomes `opmodel.dev/core@v1`. Each generated platform module and each synthesized instance is on core major 1.
- **BREAKING**: `schema.ProvidedBySince` and `schema.ProvidesSince` become `1.2.0`, and each release that the kernel names in an error is `1.2.0`. On core major 1 every field that the kernel reads appears in 1.2.0. Core 1.2.0 holds the same schema as core 2.0.0-beta.4, so no definition changes.
- Every fixture moves to core 1: the import text of 57 CUE files and 35 `cue.mod/module.cue` files. The four modules that pin the opm catalog take the catalog on core 1.
- The repo's cascade task reads and writes core under the key `opmodel.dev/core@v1`. It learns one new thing: a text-pinned test tree that names core only at another major gets the key and the version of the task's core. The task moves 31 module files this way; `cue mod get` and `cue mod tidy` move the other four. No pin is edited by hand.
- The hold of the catalog pin at 4.8.0 (`.cascade-hold`) ends. The build runs against the catalog dev build `v4.8.0-0.dev.1797166409.g426c2a3`. The last slice pins the released catalog `v4.9.0` and the commit of the org workflow repo that holds the partner change. It stops until the parent session names both.
- The tests that rest on an old core 2 prerelease keep what they protect where a core 1 literal or a hand-built value can carry it. Three tests that only a real older release can carry are removed, with their requirements. Core 1.1.0 holds the schema of the old v1 generation and builds none of today's fixtures, so core major 1 has no older core.
- The kernel makes no new check of the core major of its inputs. A module whose own imports stay on core 2 renders when its dependency list holds core major 1. A catalog on core 2 fails at render with CUE's error. A module with no core major 1 in its dependency list fails when the kernel makes its instance. A plain refusal for these cases is a follow-up.
- The live docs name core major 1 as the kernel's schema.

## User stories

- As a maintainer of the cli or the controller, I want the kernel's default on a stable core release, so that my tool can release 1.0.0.
- As an embedder, I want one note that says what I must change, so that I can move to this release in one step.
- As a module author, I want to know what the kernel needs from my module after the move, so that my module still renders.
- As a maintainer of this repo, I want the cascade task to move every pin of the test trees, so that no pin is edited by hand when the kernel crosses a core major.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `schema-dispatch`: the default schema module is on core major 1; the three requirements on release 2.0.0-alpha.13 go and one requirement on release 1.2.0 takes their place; the floor is 1.2.0; a module needs the core major of the kernel in its dependency list (added).
- `single-build-render`: the floor refusal names release 1.2.0 and is shown with a platform value that carries no provider count; the requirement on a render with a platform that carries no collision report is removed.
- `platform-artifact`: each release that the contract inventory names is 1.2.0; the scenarios that pinned an old core 2 prerelease use a hand-built value.
- `catalog-acquisition`: the provider set reads the core pin on the kernel's core major, with `ProvidesSince` at 1.2.0; a pin on another major decides by presence.
- `platform-module-generation`: the generated module file pins `opmodel.dev/core@v1`.
- `deps-cascade`: the task's core key is `opmodel.dev/core@v1`; a text-pinned tree crosses to the core key.
- `fixture-pin-maintenance`: the hand-run task names `opmodel.dev/core@v1`; the frozen-pins file lists what the tests still hold; the catalog modules pin a released catalog on the kernel's core major (added).
- `render-parity`: the render on core 1 was compared with the render before the move (added).
- `artifact-types`, `test-fixture-registry`: the docs and the shared cache name `opmodel.dev/core@v1`.

## Impact

**SemVer: breaking, on the beta line.** The title is `feat(schema)!: ...`, and the change releases as the next beta: 1.0.0-beta.11 when the open release pull request is still open at the merge, else 1.0.0-beta.12. The module path of the library stays.

**Public surface in `opm/`:** the values of `schema.DefaultSchemaModule`, `schema.ProvidedBySince`, `schema.ProvidesSince` and `platformmodule.CorePath`, and the release that `PlatformCoreTooOldError` names. No type and no signature changes.

**What a consumer must change (the cli, the controller, any embedder):**

1. Pin a catalog that is built on core 1 (`opmodel.dev/catalogs/opm` at `v4.9.0` or later) in every platform and module. A render with catalog 4.8.0 or older fails in a transformer with `output is not concrete`.
2. Give every module `opmodel.dev/core@v1` in its dependency list, through its own imports or through a catalog on core 1. Without it `SynthesizeInstance` fails with `cannot find module providing package opmodel.dev/core@v1`.
3. Move a platform module that imports core to `opmodel.dev/core@v1` at `v1.2.0`. A generated platform module moves when it is generated again.
4. A consumer that passes its own `schema.OCILoader` names a core 1 release.

**Other repos:** the org workflow repo holds a copy of this repo's pin reader and the sha256 of its cascade files. A partner change there merges first (its content is in `design.md`), and this change then carries the new files and the pin to that commit in one squash commit.

**Open pull requests:** the release pull request (1.0.0-beta.11) and the seven Dependabot pull requests stay as they are. They change `go.mod`, `go.sum`, action versions in workflows, the changelog and the manifest. This change edits none of those lines: in the workflows it moves only the six references to the org workflow repo.

**Complexity (Principle VII):** the cascade task gains about 15 lines for the crossing of a text-pinned tree. The kernel crosses a core major again on the V2 road, so the code has a second use.

## Enhancement

None.
