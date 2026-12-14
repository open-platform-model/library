# The kernel's JSON equals today's export

## Hypothesis

When the kernel exports each rendered object to JSON once, inside `Kernel.Render`, the bytes equal the bytes that `object.Export` makes today from the CUE value after `Render` has returned, so nothing that a frontend writes changes.

## Setup

- A copy of library at commit `c642d9cee24e91760acc52333bc97ce14168516e` (`main`, release 1.0.0-beta.11), with `prototype.patch` applied. The patch keeps the CUE value beside the new bytes, so that the two can be compared:
  - `kernel.Compiled` gains a field `JSON`, filled in `splitOutput` with `cue.Value.MarshalJSON()`.
  - `Kernel.Render` compares, after the render has built its result, the bytes of a second export of each value with the bytes in `JSON`.
  - `object.Resource` carries the kernel's bytes, and `Resource.MarshalJSON` (the one export that `object.Export` makes today) compares its own export with them and hands out the kernel's bytes.
  - Each compare writes one line to the file that `OPM_PROTO_LOG` names, and a difference panics.
- A copy of opm-controller at commit `16968b93dfff7c7188c3a70f91b6a81d0362e785` (`main`), unchanged.
- A throwaway `go.work` outside both copies that points the controller at the patched library.
- `CUE_REGISTRY='opmodel.dev=ghcr.io/open-platform-model,registry.cue.works'`.

## Run

In the patched library, with Go 1.26.10:

```sh
OPM_PROTO_LOG=<log file> go test ./opm/kernel/... ./opm/k8s/...
```

In the controller copy, with Go 1.27.5, first with the released library and then with the workspace:

```sh
go run ./hack/controller-module/manifest/cmd > install-base.yaml
GOWORK=<go.work> OPM_PROTO_LOG=<log file> go run ./hack/controller-module/manifest/cmd > install-proto.yaml
cmp install-base.yaml install-proto.yaml
```

## Outcome

- Library: every package passed (`opm/kernel`: 225 tests passed, none skipped). The log, `library-compare.txt`, holds 226 lines, one for each rendered object of every render that the kernel tests make, and each says `equal`.
- Controller install module: `controller-compare.txt` holds 44 lines for the 22 objects of the manifest, 22 from the compare in the kernel and 22 from the compare in the export, and each says `equal`. The two manifests have the same bytes; `install-manifest-sha256.txt` holds the two checksums.
- The export inside `Render` costs no second evaluation: the value is concrete before the export, because the kernel validates it.

A second check, `probe_test.go.txt`, asked whether a value can pass the kernel's concreteness check (`Validate(cue.Concrete(true))`) and still fail the JSON export. It was run once in the patched library as `go test ./opm/kernel/zprobe/ -v`. For all 21 forms of value the two calls agree: 18 pass both, and the three that fail the check (a field of type `string`, a required field that is absent, and `1 & 2`) fail the export too. So no form was found that reaches the export and fails there; the kernel still handles that failure, and its test hands the decode step a value that skips the check.

A third check asked whether a fixture of the kernel tests renders a float. The compare in `Kernel.Render` also matched each object's JSON against a pattern for a number with a decimal point, in one more run of `go test ./opm/kernel/`. None of the 226 objects holds one. So the test of the literal form of a number needs a value that the test builds itself.

Not measured: the heap that a caller holds after the change. A slice of bytes holds no reference to the CUE build, so the build can be collected when `Render` returns; ADR-005 holds the measured cost of a held build.

Hypothesis held. All 248 compared objects have equal bytes, and the install manifest of the controller is byte for byte the same.
