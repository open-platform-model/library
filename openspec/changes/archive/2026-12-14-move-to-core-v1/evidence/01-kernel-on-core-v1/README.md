# The kernel on core 1: what renders, and how the test trees move

Run on 2026-12-13 in a scratch copy of library at `cefa0d12` (the head of `main`). Nothing was
committed, pushed or published. CUE v0.17.1, Go 1.26.10, the registry GHCR (read only).

## Hypothesis

With the kernel's default schema module on `opmodel.dev/core@v1.2.0`, (a) a module on core 1 renders
with the catalog on core 1, (b) a module whose own imports stay on core 2 renders too, (c) a render
with the released catalog 4.8.0 (core 2) fails in the deployment transformer, (d) a module with no
core 1 in its dependency list fails when the kernel makes its instance, and the repo's own cascade
task can move the test trees that `cue` cannot resolve.

## Setup

The scratch copy is a detached git worktree of library at `cefa0d12`. The trial move, in this order:

1. The import text `opmodel.dev/core@v2` became `opmodel.dev/core@v1` in 57 CUE source files (not in
   any `cue.mod/module.cue`) and in the Go files that `.cascade-frozen` does not list.
2. `DefaultSchemaModule` became `opmodel.dev/core@v1.2.0` and `CorePath` became `CoreModule + "@v1"`.
3. `cascade/edit-task.py` wrote the planned edit of `.tasks/cascade/lib.sh` and
   `.tasks/cascade/cascade.sh` (`cascade/cascade-files.patch`; the results are
   `cascade/lib.sh.planned` and `cascade/cascade.sh.planned`).
4. `CASCADE_ALLOW_DIRTY=1 task -x deps:cascade` ran with the real resolver while the four catalog
   modules still pinned catalog 4.8.0 (`cascade/task-run.log`). It moved 31 module files as text:
   `testdata/cue.mod/module.cue` and the 30 files under `testdata/render`.
5. In `modules/opm_platform`, `testdata/modules/web_app`, `testdata/parity` and
   `testdata/parity/opm_platform`:
   `cue mod get opmodel.dev/core@v1.2.0 opmodel.dev/catalogs/opm@v4.8.0-0.dev.1797166409.g426c2a3`,
   then `cue mod tidy`.
6. `proto_cases_test.go.txt` was copied to `opm/kernel/zz_proto_cases_test.go`. It acquires one
   module directory and one platform directory, makes the instance with `SynthesizeInstance` from
   the module's debug values, renders, and writes each object as one JSON line.

The four cases use copies of `testdata/modules/web_app` and `modules/opm_platform`. Each
`cue.mod/module.cue` of a case was written by `cue mod get` and `cue mod tidy` only; the files are
`cases/<case>/*.module.cue.txt`.

| Case | Module | Catalog | Platform |
| --- | --- | --- | --- |
| base | core 2, as on `main` | 4.8.0 | as on `main`, kernel of `main` |
| a | core 1 | dev build | core 1, dev build |
| b | imports and pin on core 2 | dev build | core 1, dev build |
| c | core 1 | 4.8.0 | core 1, 4.8.0 |
| d | core 2 only, as on `main` | 4.8.0 | core 1, dev build |

## Run

```sh
export CUE_REGISTRY='opmodel.dev=ghcr.io/open-platform-model,registry.cue.works'
PROTO_MODULE_DIR=<case>/web_app PROTO_PLATFORM_DIR=<case>/opm_platform PROTO_OUT=<case>/out.txt \
  GOTOOLCHAIN=go1.26.10 go test ./opm/kernel/ -run '^TestProtoCase$' -count=1 -v
```

The base case runs the same test file in a second worktree at `cefa0d12` with no change.

## Outcome

- **a** renders: 5 objects, none unmatched, none unresolved (`cases/a/run.log`).
- **b** renders: 5 objects, the same bytes as case a.
- **base, a and b give the same bytes**: `sha256sum cases/*/out.txt` prints
  `cd83c34a524d1e59aab9d1aad0c5e9abc862220ff09ed53e4086dfee5a634543` three times.
- **c** fails at render (`cases/c/run.log`):
  `render refused: executing transforms: component "web", transformer
  "opmodel.dev/catalogs/opm/transformers/deployment-transformer@4.8.0": output is not concrete:
  ... containers: error in call to list.Concat: non-concrete value _`.
- **d** fails when the kernel makes the instance (`cases/d/run.log`):
  `Kernel.SynthesizeInstance: instance synthesis: loading instance package from ... (./opm-synth-instance):
  import failed: ... cannot find package "opmodel.dev/core@v1": cannot find module providing package
  opmodel.dev/core@v1`.
- **The mirror of d**: a kernel whose loader pins `opmodel.dev/core@v2.0.0-beta.4`, with the fixture
  module on core 1, fails the same way with the package `opmodel.dev/core@v2`
  (`cases/other-major-kernel.log`). No core 2 release is resolved for it.
- **The task moves the trees.** The text move of the task equals the result of `cue mod get` and
  `cue mod tidy` byte for byte on the four files that `cue` can resolve (`testdata/cue.mod` and the
  three registry fixtures with no other dep). After steps 1 to 5, `go test ./...` fails only in
  tests that hold a core 2 literal or an old core 2 release (`first-test-run.summary.txt`); every
  render test of the moved trees passes.
- **Core 1.1.0 cannot stand in as an older core.** A platform fixture pinned to
  `opmodel.dev/core@v1` `v1.1.0` does not build (`#catalog.metadata.modulePath: invalid value ...
  out of bound`), and a catalog fixture fails the same way: 1.1.0 holds the schema of the old v1
  generation.
- **A hand-built platform value keeps the floor tests.** With a platform made by
  `platform.NewPlatformFromValue` from a value whose `#contracts` holds no `providedBy`, and the
  `Source` of the served fixture, the four floor tests pass with the release `1.2.0` in the error.
- The planned cascade files: `lib.sh` sha256
  `6e8972723694ea9a0ce4417ef4df63f5575f0336bdbf034b551da4aac0659253`, `cascade.sh` sha256
  `d9deadcbb77a9884335bede1523758591a8e75fbb070996df489bfdc015576eb`; `pins.sh` and `classes` keep
  their bytes. `.tasks/cascade/pins.sh WORKTREE` then prints the core row under the key
  `opmodel.dev/core@v1`. `CASCADE_TEST_SET=offline task -x deps:cascade:test` fails in the scenarios
  whose test data still names core 2 (`older`, `S1`, `S7`): the suite's data moves in the build.

Hypothesis held.
