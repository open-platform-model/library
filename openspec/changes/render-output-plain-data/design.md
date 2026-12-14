# Design

## Context

See `proposal.md` for the reason. This section holds the state of the code today.

`Kernel.Render` returns `RenderResult.Compiled`, a list of `*kernel.Compiled`. Each holds `Value cue.Value` and three strings of provenance. The decode step of `Render` checks the output of each matched pair for concreteness. A struct output becomes one `Compiled`, and a list output becomes one for each item.

The Kubernetes tier wraps each `Compiled` in an `object.Resource` and exports it: `object.Export` calls `cue.Value.MarshalJSON` once for each object, decodes the object from those bytes, and returns `Exported` (`JSON`, `Object` and the provenance). `inventory.RenderDigest` reads only `Exported.JSON`. `object.Duplicates` reads four fields off the CUE value.

The production code of both frontends reaches a rendered object only through `object.Duplicates`, `object.Resources`, `object.Export` and `inventory.RenderDigest`. Neither reads `Compiled.Value` or an accessor of `Resource`. Their tests do build the old types by hand. The lookup is in `evidence/02-frontend-use/README.md`.

### Every CUE value of the public API

| Symbol | Kind | Who uses it | In this change |
| --- | --- | --- | --- |
| `kernel.Compiled.Value` | Render output | Both frontends, through the tier only; their tests build it | Replaced by `JSON []byte` |
| `object.Resource.Value`, with `Resource`, `NewResource`, `Resources` | Render output, wrapped | Both frontends pass it to `Export`; their tests build it and call `ToUnstructured` | Removed |
| `Module.Package`, `Instance.Package`, `Platform.Package`, `Catalog.Package` | Artifact, an input of the kernel | The cli (`mod eval`, the first values of an instance, a platform build test). The controller reads the module version off `Instance.Package` | Stays |
| `Module.ConfigSchema()`, `Module.DebugValues()`, `Instance.Components()`, `Instance.ConfigSchema()`, `Instance.Values()` | Reads of an artifact | The cli (vet, the values of a render, the first values of an instance) | Stays |
| `module.NewModuleFromValue`, `platform.NewPlatformFromValue`, `catalog.NewCatalogFromValue` | Constructors from a value | The cli (publish vet); the tests of this repo | Stays |
| `Kernel.ValidateConfigDetailed(schema cue.Value, sources) (cue.Value, error)` | Validation, in and out | The cli, at two call sites; both drop the returned value | Stays |
| `schema.Cache.Get()`, `schema.Loader.Load`, `schema.OCILoader.Load`, the paths of `opm/schema` | Schema access | The cli looks up `#IdentityPackage` for vet and publish. The controller calls `Get` to resolve the schema version and uses two paths | Stays |
| The error types of `opm/errors` | Errors | Both frontends | No exported field has a CUE type. A cause may wrap a CUE error, as today |
| `RenderDiagnostics` and the other fields of `RenderResult` | Render output | Both frontends | They hold no CUE type today |

## Goals / Non-Goals

**Goals:**

- The result of `Render` holds no CUE value, and a test holds that.
- No byte that a frontend writes or hashes changes.
- The Kubernetes tier holds no CUE value, and lint holds that.

**Non-Goals:**

- A change to an artifact value, an accessor, a constructor, the config validation or the schema access.
- A plain error for a tool and a catalog that do not fit together.
- A new read helper on `Compiled`. A caller decodes the JSON with the decoder it has.

## Research & Decisions

The decisions stand in `decisions.md`. This section holds what the research found.

### The kernel's JSON against today's export

**Context**: The change moves the JSON export from the Kubernetes tier into `Render`. Each byte that a frontend writes, and each render digest that a cluster holds, rests on those bytes.
**Explored**: A prototype in a copy of the library that makes the JSON in the decode step and keeps the CUE value beside it, with a compare at the end of `Render` and a second compare in today's export: `evidence/01-kernel-json-bytes/README.md`, with the patch in `evidence/01-kernel-json-bytes/prototype.patch`.
**Finding**: The bytes are equal for all 226 objects that the kernel tests render and for the 22 objects of the controller's install module. The install manifest of the controller, rendered once with the released library and once with the patched one, has the same sha256. The kernel tests pass with the compare on.

### A value that passes the concreteness check and does not export

**Context**: The decode step checks concreteness first. The plan needs to know whether the export can still fail after it.
**Explored**: 21 forms of value, each run through both calls: `evidence/01-kernel-json-bytes/probe_test.go.txt`.
**Finding**: The two calls agree for every form. No value was found that passes the check and fails the export. The kernel still handles the failure, and its test hands the decode step a value that skips the check.

### What the result of a render reaches

**Context**: The goal is a result with no CUE value, so the plan needs the list of CUE types that the result reaches today.
**Explored**: A walk with `reflect` over the types of `RenderResult` and `RenderError`, in the copy of the library.
**Finding**: The walk reaches 34 types. One is a CUE type: `Compiled.Value`. `RenderError` holds one `error`, which may wrap a CUE error at run time.

### How the frontends use the output

**Context**: The size of the break depends on what the frontends call.
**Explored**: The production code and the tests of opm-controller and of cli at their `main`: `evidence/02-frontend-use/README.md`.
**Finding**: Production code calls four functions of the tier and reads `Exported`. The controller maps a failure at the decode step to a failed apply and any other export failure to a failed render. About 20 test files of the controller and two of the cli build the old types by hand.

## Decisions

The decisions of this change stand in `decisions.md`.

## The form in files

### The kernel

```go
// opm/kernel
type Compiled struct {
	// JSON is the object as CUE exports it to JSON: the fields in the order
	// the build emits them, each number in its literal form. Do not change
	// the bytes.
	JSON []byte

	Instance    string
	Component   string
	Transformer string
}
```

The decode step makes the JSON after the concreteness check, with `cue.Value.MarshalJSON` on the struct or on each item of the list. A failure is a transform error of the pair whose cause starts with `exporting output to JSON`, joined with the other transform errors of the render as today. The CUE value is not kept.

### The Kubernetes tier

```go
// opm/k8s/object
func Export(compiled []*kernel.Compiled) ([]Exported, error)

type ExportError struct {
	Index       int    // the position in the input
	Component   string // empty for a nil entry
	Transformer string // empty for a nil entry
	Err         error
}
```

`Exported` keeps its five fields. `Exported.JSON` is the slice of the `Compiled`, not a copy. The files `resource.go` and `convert.go` go, with `resource_test.go`. `Duplicates` decodes `apiVersion`, `kind`, `metadata.namespace` and `metadata.name` from the JSON; a field of another type than a string reads as empty, as today.

The text of an `ExportError` is `export object <index> (component "<component>", transformer "<transformer>"): <cause>`.

### The lint fence

The rule `k8s-tier-allow-list` in `.golangci.yml` loses its two CUE entries. Test files stay outside the list, so a test of the tier may still build a fixture with CUE.

### The record

ADR-005 gets one more sentence in its status, in the form of its earlier amendments: the day, the name of this change, and that render output is JSON bytes. Its second rule loses the sentence on a held build and says that a `*Compiled` holds JSON bytes and no reference to the build. The option, the drivers and the consequences of the record stay, so this is an amendment and no new record.

ADR-013 held the table of the walkthrough decisions, and this change amends its row on the render output. At the result gate the owner read the record and found that it decides no architecture, so it is no ADR. The table moves to `references/walkthrough-decisions.md`, a decision log, with the words that named it an ADR changed and nothing else. `adr/013-kernel-plan-walkthrough-decisions.md` stays as a short pointer with the status "Withdrawn as an ADR", so that every citation of the form `ADR-013, decision <id>` still resolves, in the library and in the cli. No citation is rewritten. The requirement "Each runtime contract has one home" of `kernel-runtime` names the log in its two scenarios on those citations, and `CONTEXT.md` routes to the log.

### The breaking note

The pull request body holds this footer in a fenced block, and the merge passes the same text as the squash message:

```text
BREAKING CHANGE: the render output holds no CUE value. kernel.Compiled.Value is replaced by kernel.Compiled.JSON, the JSON of the object as CUE exports it. In opm/k8s/object, Resource, NewResource and Resources are removed: pass RenderResult.Compiled to Export and read each object from Exported.Object and Exported.JSON. ExportStep, ExportMarshal, ExportDecode and ExportError.Step are removed, and ExportError.Resource is replaced by ExportError.Component and ExportError.Transformer. An output that CUE cannot export to JSON now fails Render with a transform error. A kernel.Compiled value is no longer comparable with ==, because it holds a byte slice; a pointer to one still is.
```

### What the frontends change after the release

The cascade bot moves the pin and cannot change code, so each frontend gets a hand-made pull request, the controller first and then the cli. Each pull request moves the pin to the release of this change.

opm-controller:

- `internal/render/module.go`: its `RenderResult` holds the kernel's `[]*kernel.Compiled` in place of `[]*object.Resource`.
- `internal/render/kernel_module_renderer.go`: the call of `object.Resources` goes; `object.Duplicates` stays.
- `internal/reconcile/converted.go`: `object.Export` takes the compiled list. Every `*object.ExportError` maps to the reason that the decode step has today; the branch for the other step goes. The drop of the Resources after the export goes.
- `hack/controller-module/manifest/manifest.go`: the same two calls.
- About 20 test files build `&kernel.Compiled{JSON: ...}` in place of `&object.Resource{Value: ...}`, and about 6 use `object.Export` in place of `ToUnstructured`.
- Its check: the install manifest and the render digests keep their bytes.

cli:

- `internal/workflow/render/render.go`: the call of `object.Resources` goes, and `object.Export` takes the compiled list.
- `tests/integration/render-parity/main.go`: the same.
- `internal/workflow/render/digest_test.go` and `render_test.go` build the new form.

## Risks / Trade-offs

- The two `consumer-build` jobs of the pull request fail, because the `main` of each frontend uses the removed names. They are not required checks, and the failing files are the list above.
- Until its hand-made pull request merges, a frontend stays on library 1.0.0-beta.11, and the bot pull request for the new pin stays red.
- `Exported.JSON` and `Compiled.JSON` share one slice. A caller that changes one changes the other. The doc comments say that the bytes are read-only.
- `Render` now exports every object, also for a caller that reads only the diagnostics. The cost was not measured; the export walks a value that is already evaluated.
- `Duplicates` decodes four fields of each object from its JSON, and `Export` decodes the object again. The second pass is small beside a render.
- A consumer that wants a CUE value of a rendered object compiles the JSON in its own context and loses what JSON does not carry, such as attributes and positions. No consumer of today reads them.
- The compare of the prototype is one run on one day. After the change, the parity harness holds the kernel's bytes equal to the pure-CUE oracle on every shipped case, in field order, as it does today.

## Open Questions

No question of this change is open. Three points are outside this change, and the owner answered each at the plan gate.

- The artifact values (`Package`), their accessors and the constructors from a value stay CUE values at 1.0.0. They are inputs, the cli works on CUE itself in its eval, vet, publish and instance commands, and hiding them is feature work of several changes.
- `Kernel.ValidateConfigDetailed` returns the merged CUE value, and no frontend reads it. A small breaking change of its own drops the result before 1.0.0, so that the hand-made pull requests of the frontends take both breaks at once. After 1.0.0 it can only go in a new major.
- The schema access (`SchemaCache().Get()`) stays as it is at 1.0.0. The cli reads `#IdentityPackage` from the schema value for vet and publish. A kernel verb for that check is a later feature: it is an addition, so it needs no break.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| Render output | `Kernel.Render` over the fixture trees and the parity harness, the exported types `RenderResult` and `Compiled`, and the decode step inside the kernel package for two cases that no render reaches: a number literal and a value that does not export | JSON that differs from the pure-CUE oracle in a value or in the order of the fields, a wrong count or order of the objects, a number that loses its literal form, a failed export that names no pair, a CUE type that the result reaches, another field set of `Compiled` | A difference from the release before that the oracle shares: the compare of the prototype covers it once. The heap that a caller holds | Core and the opm catalog: the real registry, through the shared module cache. The fixture modules and catalogs: the in-process registry |
| Kubernetes export | `object.Export`, `object.Duplicates` and `inventory.RenderDigest`, with `kernel.Compiled` values built by hand | Results that differ from the input bytes or are out of order, an input that changes, a failure that names no position or no pair, a panic on a nil entry, a duplicate row that is lost or wrong, a digest that changes for the same bytes | That the bytes of a real render decode: the frontends' own tests prove it after their move | None |
| Tier fence | Not proven by a test | With the rule in place, `task lint` passes only when no non-test file of the tier imports the CUE SDK | The refusal itself: the repo has no test that feeds a lint rule a forbidden import. Verify reads the rule | None |
| Records and docs | Not proven by a test | A broken docs build (`task docs:bundle:check`) and a wrong citation (`task cite-lint`), both in `task check` | The words of the record and of the docs: the repo has no test that reads them. Verify reads the docs list | None |

## Interface sheet

Settled at Program design.

### Render output

- Names: `Kernel.Render`, `RenderResult.Compiled`, `Compiled.JSON`, `Compiled.Instance`, `Compiled.Component`, `Compiled.Transformer`, and `TransformError` of `opm/errors`.
- A caller must know: the result holds one `Compiled` for each rendered object, in the order of the build: one for a struct output, one for each item of a list output in list order. `JSON` is the object as CUE exports it: the fields in the order that the build emits them, each number in its literal form. `Compiled` has these four fields and no other. The bytes are read-only. No type that the result reaches is a type of the CUE SDK, so a held result keeps no build alive. The kernel does not check that an item is a JSON object.
- Errors: an output that is not concrete fails the render as before. An output that passes that check and does not export fails the render with an error in which `errors.As` finds a `*TransformError` with the component and the transformer of the pair; its cause starts with `exporting output to JSON`. A failed render returns no object.
- Hidden: the decode step, and the moment of the export inside `Render`.

### Kubernetes export

- Names: `object.Export`, `object.Exported` with `JSON`, `Object`, `Instance`, `Component` and `Transformer`, `object.ExportError` with `Index`, `Component`, `Transformer` and `Err`, `object.Duplicates`, `inventory.RenderDigest`.
- A caller must know: `Export` takes the list of `*kernel.Compiled` and returns one `Exported` for each entry, in input order. `Exported.JSON` holds the bytes of the entry, byte for byte, and may be the same slice. `Exported.Object` is decoded from those bytes, and its map is never nil. The provenance is copied. The input is unchanged.
- Errors: `Export` stops at the first failure and returns no result and an `*ExportError` with the position and the pair. It fails for bytes that are not JSON, for JSON that is not an object (`null`, a list or a string) and for a nil entry, which has an empty pair. It does not panic.
- `Duplicates` keeps its signature and its rows. It reads the identity from the JSON, and skips an entry with no kind or no name and an entry whose JSON is not an object or does not parse. It returns no error.
- `RenderDigest` is unchanged: the same bytes give the same digest.
- Hidden: how the JSON is decoded, and whether the bytes are shared or copied.

### Tier fence

- Command: `task lint`. Exit code 0: no finding. Another exit code: a finding, which names the file and the import.
- A caller must know: a non-test file under `opm/k8s/` imports only the Go standard library, `k8s.io/apimachinery` and the library's own `opm/` packages. The CUE SDK is refused. A test file is outside this list.
- Hidden: the names of the rules in the lint config.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

- An embedder must learn how to read a rendered object: `Compiled.JSON` holds its JSON, a JSON decoder reads it, and no CUE SDK is needed. `docs/getting-started.md` says it in its part on the render.
- The plan of the site page `docs/site/embedding/embed-the-kernel.md` must name a way to print the objects as YAML that reads `Compiled.JSON`, in its step on YAML.
- A Kubernetes frontend must learn that it passes `RenderResult.Compiled` to `object.Export`. The package doc of `opm/k8s/object` says it.

### Changed

- What a held `Compiled` keeps alive. Search for `keeps its render's build alive`, `keeps that build alive`, `pins` and `holder-bounded`. It stands in the package doc of `opm/kernel`, the package doc of `opm/k8s/object`, the doc comment of `inventory.RenderDigest`, the second rule of ADR-005 and `.claude/skills/security-audit/SKILL.md`.
- The export of the Kubernetes tier. Search for `Resource`, `exports each` and `drop its Resources`. It stands in the package doc of `opm/k8s/object`, the doc comment of `kernel.Compiled` and `docs/getting-started.md`.
- The status of ADR-005: render output is JSON bytes.

### Retired

- `Compiled.Value`.
- `object.Resource`, `object.NewResource`, `object.Resources` and `ToUnstructured`. `GLOSSARY.md` names `object.Resource` in its entry on the Resource contract.
- `object.ExportStep`, `object.ExportMarshal` and `object.ExportDecode`.

The records of the past keep these names: the log of the walkthrough decisions (`references/walkthrough-decisions.md`), the earlier amendments in the status of ADR-005, `docs/design/transformer-output-hidden-field-scope-bug.md`, `CHANGELOG.md` and the archived changes.

### Removed

none

## Slices

### S1: Render returns JSON and the tier reads it

Delivers: A rendered object carries its JSON; The JSON keeps the field order of the build; A number keeps its literal form; A failed export names its pair; The result reaches no CUE type; One compiled-output type; Compiled holds four fields; Repeated renders share nothing; Concurrent renders share the synthetic root; A held value keeps its context alive; A render shares nothing with another render; The kernel retains no built value; One export feeds every consumer of the object; The input survives the export; A value that is not an object fails the export; Bytes that are not JSON fail the export; A nil entry fails the export; Lint refuses a cluster client in the tier; Lint refuses a Kubernetes module other than apimachinery in the tier; Lint refuses a Kubernetes module in the helper tier; Lint refuses a helper or internal import in the tier; Lint refuses an unlisted third-party import in the tier; Lint refuses a sibling CUE module in the tier; Lint refuses the CUE SDK in the tier; A render with duplicates still succeeds in the kernel; A value without a name is ignored; JSON that is not an object is ignored
Seam: Render output; Kubernetes export; Tier fence
May affect: opm/kernel/flow_integration_test.go; opm/kernel/flow_synth_imported_test.go; opm/kernel/parity_harness_test.go; opm/kernel/parity_compare_test.go; opm/kernel/parity_compare_unit_test.go; opm/kernel/render_collision_test.go; opm/kernel/render_runtime_name_test.go; opm/kernel/render_test.go; opm/k8s/object/duplicates_test.go; opm/k8s/object/export_test.go; opm/k8s/object/resource_test.go; opm/k8s/inventory/render_digest_test.go
Depends on: none
Done when: `task check` passes, no file under `opm/` names `Compiled.Value` or `object.Resource`, and no non-test file under `opm/k8s/` imports the CUE SDK.
Evidence: `evidence/01-kernel-json-bytes/README.md` (the kernel's JSON equals today's export byte for byte, and no probed value passes the concreteness check and fails the export); `evidence/01-kernel-json-bytes/prototype.patch` (where the decode step makes the JSON)

### S2: The records and the docs say bytes

Delivers: The docs state that render output holds no build; The move to bytes is recorded
Seam: Records and docs
May affect: none
Depends on: S1
Done when: the docs list of this design has no open item, and `task check` passes.
Evidence: none
