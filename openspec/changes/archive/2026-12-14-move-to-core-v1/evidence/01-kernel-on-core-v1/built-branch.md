# The built branch renders the same bytes as `main`

Run on 2026-12-13. CUE v0.17.1, Go 1.26.10, the registry GHCR (read only). Nothing was committed,
pushed or published. This record repeats the comparison of `README.md` on the built branch.

## The two kernels

| Kernel | Commit | Default schema module |
| --- | --- | --- |
| `main` before this change | `cefa0d12e36927e2c69e9453350ca1602ee9f80f` (detached worktree, no change) | `opmodel.dev/core@v2.0.0-beta.4` |
| The built branch | `afb4a6cd81205e2327d07383b567ac1cc048a40a` (the tests commit that the tree stands on), plus the uncommitted code of this slice: the cascade files, the Go constants and comments, `modules/opm_platform`, `Taskfile.yml` and `.cascade-frozen` | `opmodel.dev/core@v1.2.0` |

## The fixture

Each kernel renders its own tree of the same fixture:

- the module `testdata/modules/web_app` (core 2 on `main`, core 1 on the built branch);
- the platform `modules/opm_platform` (core 2 on `main`, core 1 on the built branch).

The test file is `proto_cases_test.go.txt` of this folder. It was copied to
`opm/kernel/zz_proto_cases_test.go` for the run only and deleted after it. It acquires the module
and the platform, makes the instance with `SynthesizeInstance` from the module's debug values,
renders, and writes each object as one JSON line.

## Command

Run in the root of each worktree, with `CUE_REGISTRY` set to GHCR and `GOTOOLCHAIN=go1.26.10`:

```sh
PROTO_MODULE_DIR=<root>/testdata/modules/web_app PROTO_PLATFORM_DIR=<root>/modules/opm_platform \
  PROTO_OUT=<out> go test ./opm/kernel/ -run '^TestProtoCase$' -count=1 -v
```

## Result

Both runs pass: the instance is made (uuid `bf5b9c54-bf4a-5cad-8cb7-77d4d526a16a` in both) and
the render gives 5 objects, 0 unmatched, 0 unresolved.

| Kernel | Objects | sha256 of the rendered objects |
| --- | --- | --- |
| `main` before this change | 5 | `cd83c34a524d1e59aab9d1aad0c5e9abc862220ff09ed53e4086dfee5a634543` |
| The built branch | 5 | `cd83c34a524d1e59aab9d1aad0c5e9abc862220ff09ed53e4086dfee5a634543` |

The two hashes are equal, and equal to the value in `README.md`. The bytes did not change when
the kernel moved to core 1.
