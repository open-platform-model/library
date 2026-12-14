# Proposal

## Why

`Kernel.Render` hands each rendered object to its caller as a live CUE value (`kernel.Compiled.Value`). A caller that holds one keeps the whole CUE build of that render in memory, and a frontend must import the CUE SDK to read what it rendered. ADR-005 records that render output moves to bytes before GA at the latest, in the last breaking beta. The tools are on the road to 1.0.0 (tracker open-platform-model/.github#38), so the move happens now: after 1.0.0 the field can only change in a new major.

## What Changes

- **BREAKING**: `kernel.Compiled` loses the field `Value cue.Value` and gains `JSON []byte`: the JSON of the object as CUE exports it. The kernel makes it once, inside `Render`, with the call that the Kubernetes tier makes today. The order of the fields, the form of each number and the bytes are the ones of today's export.
- An output that passes the concreteness check and that CUE cannot export to JSON fails `Render` with a transform error of its pair. No value was found that does this; the error is a guard.
- **BREAKING**: in `opm/k8s/object`, the type `Resource`, its methods (`Kind`, `Name`, `Namespace`, `APIVersion`, `GVK`, `Labels`, `Annotations`, `String`, `MarshalJSON`, `ToUnstructured`) and the functions `NewResource` and `Resources` are removed. After the change a `Resource` would repeat `Compiled` field for field.
- **BREAKING**: `object.Export` takes the kernel's list, `Export(compiled []*kernel.Compiled)`, and returns the same `[]Exported` as today. It decodes the kernel's bytes and exports nothing from CUE.
- **BREAKING**: `object.ExportStep`, `object.ExportMarshal`, `object.ExportDecode` and the field `ExportError.Step` are removed, because the export has one way to fail. `ExportError.Resource` is replaced by `ExportError.Component` and `ExportError.Transformer`.
- `object.Duplicates` keeps its signature and reads the four identity fields from the JSON.
- The lint allow list of the Kubernetes tier drops the CUE SDK for non-test files. The lint gate then fails when a CUE value comes back into the tier.
- The result of `Render` reaches no type of the CUE SDK, and a test holds that.
- ADR-005 gets a status amendment, and the package docs and the guides say that a rendered object is JSON.

The other CUE values of the public API stay as they are: the artifact values (`Package`), their accessors, the constructors from a value, `ValidateConfigDetailed` and the schema access. `design.md` lists each one with its consumers.

## User stories

- As a maintainer of the cli or the controller, I want each rendered object as plain bytes, so that my tool holds no CUE build after a render.
- As an embedder, I want to read a rendered object without the CUE SDK, so that my program needs only a JSON decoder.
- As an embedder, I want one note that says what I must change, so that I can move to this release in one step.
- As a maintainer of this repo, I want lint to refuse a CUE value in the Kubernetes tier, so that the property holds without a reviewer.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `single-build-render`: `Compiled` holds `JSON []byte` in place of the CUE value; each rendered object is its JSON export (added); an output that does not export fails the render (added); the result of a render holds no CUE value (added); a held result keeps no build alive.
- `kernel-runtime`: a `*kernel.Compiled` keeps no build alive; the holder-bounded rule stays for an artifact's `Package` only; the docs requirement on a held `Compiled` is replaced; ADR-005 records that the move to bytes is made; the two scenarios on `ADR-013, decision <id>` citations name the decision log `references/walkthrough-decisions.md`, where the table of ADR-013 moves by the owner's answer at the result gate.
- `kubernetes-tier`: the five requirements on `Resource` and on its export are removed, and three requirements on the export of compiled objects take their place; the tier's allow list holds no CUE SDK.
- `duplicate-object-identities`: the check reads the identity off the JSON of each compiled object, and skips JSON that is not an object.

## Impact

**SemVer: breaking, on the beta line.** The title is `feat(kernel)!: return each rendered object as JSON bytes`, and the change releases as the next beta of the library, 1.0.0-beta.12. The module path stays.

**Public surface in `opm/`:** `opm/kernel` (one field of `Compiled`) and `opm/k8s/object` (`Resource` and its functions removed, the signature of `Export`, the fields of `ExportError`, `ExportStep` removed). No other package changes its surface.

**What a consumer must change (the cli, the controller, any embedder):**

1. Read a rendered object from `Compiled.JSON`, not from `Compiled.Value`. A consumer that wants a CUE value compiles the bytes in its own context.
2. Pass `RenderResult.Compiled` to `object.Export`, and remove each call of `object.Resources` and `object.NewResource`.
3. Read the fields of an object from `Exported.Object`, and its JSON from `Exported.JSON`, in place of the accessors of `Resource` and of `ToUnstructured`.
4. Treat every `*object.ExportError` as a failed decode, and remove each read of `ExportError.Step`. An output that CUE cannot export now fails `Render`.
5. Remove code that drops the render output after the export to free memory: the output holds no build.

Both frontends pin library 1.0.0-beta.11 and do not compile against this change. Each needs a hand-made pull request after the release: the cascade bot moves the pin and cannot change code. `design.md` lists the files of each. The two `consumer-build` jobs of this repo build the frontends' `main` against the pull request and fail by design; they are not required checks.

**What does not change:** the bytes that a frontend writes, the render digest, the order of the objects, and the install manifest of the controller. A prototype compared the planned bytes with today's export: `evidence/01-kernel-json-bytes/README.md`.

**Complexity (Principle VII):** the public surface shrinks by one type with twelve functions and methods and by one enum. The kernel gains one export call for each object and one error path.

## Enhancement

None.
