# Getting started

This guide walks through embedding the OPM kernel in a Go program: loading a Module, validating user values against its `#config` schema, acquiring an instance and a platform module, and rendering the instance down to `*kernel.Compiled` values.

The recommended entry point is the `kernel.Kernel` struct, which owns the schema cache used by every operation and no build context: every operation creates its own `cue.Context`, builds in it, and drops it when the call returns, so an artifact you hold pins the context that built it, what a rendered `*kernel.Compiled` holds is stated in the [`opm/kernel` package documentation](../opm/kernel/doc.go), and the Kernel retains nothing (ADR-005, ADR-007). **A single Kernel is safe for concurrent use across its method calls**; construct one per process and share it between goroutines, with nothing else shared.

## Prerequisites

- Go 1.22+
- A CUE module containing a `Module` artifact, a `ModuleInstance` package (or the typed inputs to synthesize one), and a Platform module: a CUE module whose `#registry` entries import their catalogs.
- `CUE_REGISTRY` configured. The kernel resolves the OPM core schema (`opmodel.dev/core@v1`) at runtime through CUE's module system, and your own modules and catalogs go through the same mechanism. The library does NOT auto-set `CUE_REGISTRY`; configure it explicitly before constructing the Kernel.

## What the kernel needs from your modules and catalogs

The kernel builds on core major 1, `opmodel.dev/core@v1`. Two things follow for what you feed it:

- **A catalog built on core 1.** Pin `opmodel.dev/catalogs/opm` at `v4.9.0` or later. A catalog built on core 2 (4.8.0 or older) is refused when the platform is loaded: see [`Kernel.AcquirePlatformFromDir`](../opm/kernel/acquire.go) and [Core major mismatch](site/diagnostics/core-major-mismatch.md).
- **`opmodel.dev/core@v1` in the dependency list of each module.** List it directly, or take it through a catalog on core 1. [`Kernel.SynthesizeInstance`](../opm/kernel/synth.go) refuses a module without it, with an error that names the missing core: see [Module core missing](site/diagnostics/module-core-missing.md).

## Configure CUE_REGISTRY

The library exports `schema.PublicRegistry` as the documented mapping for the canonical GHCR location:

```go
import (
    "os"

    "github.com/open-platform-model/library/opm/schema"
)

// Once at startup, before kernel.New:
os.Setenv("CUE_REGISTRY", schema.PublicRegistry)
// → "opmodel.dev=ghcr.io/open-platform-model,registry.cue.works"
```

Operators in air-gapped environments set `CUE_REGISTRY` to an internal mirror, or pre-seed `$CUE_CACHE_DIR` with the extracted `opmodel.dev/core@v1` module and the catalogs the platform imports (run any schema-touching command and one render once with registry access, then ship the populated cache directory).

### A registry that does not answer

Since 1.2.0 the library stops waiting for a registry that accepts the connection and never answers: after one minute without a response header the operation fails, names the registry host and classifies as unreachable. A large download over a slow link is not affected, because the transfer of a response has no limit. If your registry needs more than one minute before it answers, set a longer `ResponseHeaderTimeout` on `http.DefaultTransport` before you use the kernel.

A registry client that your program builds itself, for example to publish, gets the same limits from `registryhttp.Transport()` in `opm/helper/registryhttp`.

## Construct a kernel

```go
import "github.com/open-platform-model/library/opm/kernel"

k := kernel.New()
```

`kernel.New` accepts functional options (`WithSchemaLoader`, `WithRegistry`). None are required. `WithRegistry` sets the ONE registry mapping every kernel operation resolves through; the [`opm/kernel` package documentation](../opm/kernel/doc.go) lists the operations, and without the option the kernel inherits the process `CUE_REGISTRY`.

Each Kernel owns one schema cache for its lifetime; the godoc of [`kernel.New`](../opm/kernel/kernel.go) and [`Kernel.SchemaCache`](../opm/kernel/kernel.go) states when the schema loads and that the cache lives as long as its Kernel.

### Pin a specific schema version

`WithSchemaLoader` configures the underlying `schema.Loader`. The default is `schema.OCILoader{}`, which resolves `schema.DefaultSchemaModule` (the pinned core release the kernel was built against). To pin a reproducible version explicitly:

```go
import "github.com/open-platform-model/library/opm/schema"

k := kernel.New(kernel.WithSchemaLoader(schema.OCILoader{
    Module: "opmodel.dev/core@v1.2.0",
}))

// After a schema load (SchemaCache().Get(); no verb runs one on a pinned kernel):
log.Printf("resolved schema: %s", k.SchemaCache().ResolvedVersion())
// → the version after the "@" in Module
```

## Acquire a module

Two verbs return a typed, source-carrying `*module.Module`: `AcquireModuleFromDir` reads a CUE package directory, `AcquireModuleFromRegistry` fetches a published module by `path@version`. Both run the same shape gate and stamp `Module.Source` as an in-memory overlay of the module's `.cue` files and the files they embed, which is what makes the result a valid `SynthesizeInstance` input. Read `Module.Package` when only the raw `cue.Value` is wanted; there is no separate load-then-construct tier, and no verb takes a registry argument — `kernel.WithRegistry` is the one mapping.

```go
mod, err := k.AcquireModuleFromDir(ctx, "./module/")
if err != nil {
    return err
}

// …or, for a published module:
mod, err = k.AcquireModuleFromRegistry(ctx, "example.com/modules/hello@v0", "v0.0.2")
if err != nil {
    return err
}
```

A module acquired from a subdirectory of its CUE module is fine to read, but not to synthesize from: the synthesized instance imports the module by its module path, which resolves to the root package, so `SynthesizeInstance` refuses it.

Need the acquired module's tree on disk (scaffolding from a published template)? `mod.Source.WriteTo(dest)` writes every file under `dest` at its module-relative path and returns the paths it wrote, sorted — no second fetch, no walk of your own.

### Embed a data file

A module can keep data in a file beside its CUE and read it with the CUE `embed` attribute. The file that uses the attribute also declares `@extern(embed)` above its package clause.

```cue
@extern(embed)

package web_app

_settings: _ @embed(file="data/settings.json")
_parts:    _ @embed(glob="parts/*.yaml")
```

A path is relative to the directory of the CUE file, stays inside the module, and cannot point to a parent directory. `Source.Overlay` carries the files that the attributes name beside the `.cue` files, so the module renders from a directory and from the registry. It carries no other file. A file or a glob that matches nothing fails the build with the CUE error. Instance and catalog packages follow the same rules.

## Validate user values (layered)

Layered validation compiles every values source in the schema's own context, unifies them in stack order, then validates the merged value against the module's `#config` schema. A `kernel.Source` is a values payload plus its origin, bound to no context; the loader helpers check the payload and evaluate no CUE, and the kernel compiles each source with `cue.Filename(Origin)` where it is used, so error positions report the originating file (or a stable identifier for non-file sources). You need no `cue.Context` of your own.

```go
defaults, _ := k.LoadSourceFromBytes("embedded", []byte(`replicas: 1`))
user, _    := k.LoadSourceFromFile("./values.cue")
prod, _    := k.LoadSourceFromFile("./prod.cue")

vErr := k.ValidateConfigDetailed(mod.ConfigSchema(), []kernel.Source{
    defaults, user, prod,
})
if vErr != nil {
    // CUE-native error tree. Values that fail the schema are marked with
    // *errors.ConfigValidationError (opm/errors), for errors.As. For the
    // user, explain it: one finding for each problem. The frontend owns
    // presentation.
    for _, f := range oerrors.Explain(vErr).Findings {
        fmt.Fprintln(os.Stderr, f, f.Positions)
    }
    return vErr
}
```

`ValidateConfigDetailed` is the whole validation surface: a single value is a one-element `[]kernel.Source`, and there is no partial-mode entry. For what it returns, and where to read the merged values, see the godoc of `Kernel.ValidateConfigDetailed`. Compose it with the `ConfigSchema()` accessors on `*module.Module` / `*module.Instance` — see the `opm/kernel` package documentation.

### Values files in JSON and YAML

`LoadSourceFromFile` reads `.cue`, `.json`, `.yaml` and `.yml` files. A JSON or YAML file is plain data: it has no imports, references or constraints. It is limited compared with CUE, and a source in any format unifies with the others: a YAML file cannot override a value that another file or the instance package states. The godoc of `Kernel.LoadSourceFromFile` lists what is refused.

A frontend that merges values itself reads each file with `Kernel.SourceJSON`. A frontend that accepts CUE files asks `Kernel.IgnoredSourceFields` for the fields beside `values` that nothing applies, and warns.

## Explain an error to a user

`errors.Explain` (`opm/errors`) reads any error that the kernel returns and gives an `Explanation`: a list of findings and the number of findings left out. Each finding has a kind, the field in the user's terms (`values.image.tag`, `name`, `components.web`), a message in simple words, the positions in the user's own files and values sources, and apart from them the positions inside published modules, as module path, version, file and line.

```text
values.mesage: the module has no field "mesage", did you mean "message"?
values.cms: got string "three", want int
values.replicas: 1000 is out of bounds, want <=200
```

The error itself does not change: its text, `errors.Is`, `errors.As` and the `cue/errors` helpers work as before. A position of a values source that is not a file (a JSON form of a Kubernetes object, for example) counts in the bytes you passed, so show it only when the user can see those bytes. The text of the error can quote any value, secret ones included, so do not show it beside the findings.

### When a finding shows a value

A finding quotes a value that the user wrote, as a literal at the field, only when the kernel knows the schema of that field and knows that neither the field nor anything above or below it is a secret. That holds for:

- a plain value (a string, a number, a boolean) that `ValidateConfigDetailed`, `SynthesizeInstance` or `AcquireInstanceFromDir` refuses against the module's `#config`;
- an instance name or namespace.

While a module or catalog is built, the constants of its own code are shown. A field in `debugValues` shows no value, but a value of `debugValues` that the module's own code reads, or unifies into `#config`, is part of that code and can be shown: it is the author's own file. In every other case the finding names the type and not the value (`got a string, want int`): a render, a package that does not build for another reason than its values, the build of a module or catalog, a group of fields or a list, a conflict that the merge of values sources reports before the schema is applied, and any error that does not come from the kernel. Constants and bounds that stand in the schema of the field are shown, and the names of fields and keys are always shown, also one that a module builds from a secret value. Where a group of fields is wanted and the schema declares them, the finding names up to four (`values.image: got a string, want a group of fields: repository, tag, digest`); it names none for a secret.

## Upgrading to 1.9.0

No Go API changes or goes away. A frontend that targets Kubernetes should check:

- New: `fieldowner.KeepUnmanaged` leaves the fields alone that an object names in the annotation `opmodel.dev/unmanaged-fields`. Call it for each object before the other questions of `fieldowner`, and pass its `Apply` on to them as `Rendered`. Apply `Apply` in place of the render, with the resource version of the live object that you read. After a conflict read the object again, and begin again from the render, not from an earlier `Apply`. Show `NotFound` and `Differs` to the user: they hold names of fields and never a value.
- New: `health.Failed` says whether Kubernetes reports that an object failed for good, with `ReasonJobFailed` or `ReasonProgressDeadlineExceeded`. Use it to end a wait early. The report can be older than the last apply, also when you read the object after it: an apply that changes nothing in the object leaves its generation, and a stuck Deployment says so until its rollout moves on. So end a wait only on a failure that began after the apply, or that is still there when the time is over. `Evaluate` goes on answering `NotReady` for such an object.
- `health.Evaluate` now answers `NotReady` for an object of a kind without a rule of its own, such as a custom resource, while its `status.observedGeneration` or that of its `Ready` condition is an earlier one. Before, it answered `Ready` or `Applied`. A wait can take longer, and ends when the controller of that object has written the new generation into its status and its `Ready` condition. An object that is behind at the time of the upgrade turns from healthy to not healthy without a change of its own. A suspended object of Flux does not read a change, so it stays `NotReady` until it is resumed.
- An object without a `Ready` condition, such as an `HTTPRoute` or a `Gateway`, is now `NotReady` while every condition that names a generation names an earlier one, those under `status.parents` included. Before, it was always `Applied`. When the gateway program does not run, a wait for a changed route ends by its time limit. A new one that no program has read yet is still `Applied`, and so is one that the program has read and refused. Conditions in other places, such as `status.ancestors` of a policy, are not read.
- A kind of another API group that shares its name with one of Kubernetes, such as the `Service` of Knative, is now judged by its own `Ready` condition. Before, the rule of Kubernetes for that name counted, and a Knative service was healthy at once. After the upgrade an app can therefore turn from healthy to not healthy without a change of its own: its object was not ready before either. Such a kind without a `Ready` condition is now `Applied`, as other custom kinds are: the `Job` of Volcano was never healthy before. A `Deployment`, `StatefulSet` or `DaemonSet` of another group without that condition, such as those of OpenKruise, is still judged by its rollout, and is `NotReady` while it has no status.

## Upgrading to 1.6.1

No Go API changes or goes away. A frontend that targets Kubernetes should check:

- New: `fieldowner.TakeOverRefused` answers an apply that the API server refuses because `kubectl` or the other OPM runtime still holds what the render replaced: a port, a variable, a volume source, a mount or a probe. Call it for each object whose dry run the API server refuses, before the first write. Pass every such error: a fixed node port that a Service has twice comes back as an internal error (500). When it returns a patch for every refused object, send the patches, repeat the dry run and go on. `fieldowner.Kubectl` is the function to pass as `From`.

## Upgrading to 1.5.0

No Go API changes or goes away. A frontend that targets Kubernetes should check:

- New: `opm/k8s/disks` refuses a new version whose StatefulSet would mount another claim than the one that holds the data, as between a mounted claim and a claim template. It refuses also when the other claim exists. With no live StatefulSet only a claim with the instance label counts as the one with the data. Call `disks.Moves` before the first write of an apply, in a dry run and in a diff, write nothing when it returns a move, and show `disks.Message`. Read the claims as the package documentation says, those of `disks.ClaimNames` included. No setting such as a forced apply or a data policy switches the rule off. The frontend needs the rights to list and get PersistentVolumeClaims and to get StatefulSets.
- A second provider of a contract is refused with `ContractClaimed` and the claim that holds it. Before, `registration.Judge` answered `ContractSubscribed` when the platform already held the first claim's catalog, and asked to disable a subscription that did not exist. Pass `HeldCatalogs` and `Subscriptions` as before.
- An answer of the registry that is cut before its end is now `FetchUnreachable`, and so transient. A web page in place of an answer, and a damaged file of a dependency, are now a `*FetchError` of kind `FetchOther`. Before, some of these came back with no type and read as a package that cannot be found.
- The sentences of `errors.Explain` changed. A function name and the words a schema writes inside `error()` are shown, where they read `(not shown)` before, and what is interpolated into those words stays hidden; a text joined or built before `error()` gets it is shown as before. A rule that wants one of several fields gives one finding that names them. A broken JSON file and a number that is too large say why. Do not match these texts.

## Upgrading to 1.4.0

No Go API changes or goes away. A frontend that targets Kubernetes should check:

- `object.Export` now holds a whole number as `int64`. Before, it held every number as `float64` and rounded one above 9007199254740992. A type assertion on `float64` for a whole number fails now: read numbers with the `unstructured` helpers, such as `NestedInt64`. The JSON bytes and the render digest do not change.
- `object.Decode` reads other JSON, such as values. Use it instead of `encoding/json` where a number is stored or sent on. Unlike `Export`, which keeps a whole number outside the range of `int64` as a rounded `float64` as before, `Decode` refuses it with `*NumberRangeError`.
- New: `opm/k8s/fieldowner` judges the replica hand-over and the stale Secret keys, and `health.EvaluateMissing` judges a recorded Job that is gone. Call `RemovedSecretKeys` on the live Secret before the apply and remove the keys it returns: the first apply that renders `data` drops the record they are found by.

## Upgrading to 1.3.1

No Go API or classification changes. The sentences that `errors.Explain` gives for a failed registry request changed:

- A fetch that fails during a load no longer says that a package cannot be found. It says what the registry did: it limits requests, failed, sent a damaged answer, did not answer or refused access.
- A not-found without an HTTP status reads `is not in the registry, or access to it is refused`: CUE reports a refused version lookup the same way as an absent one.
- A certificate that is not trusted and a host name that cannot be resolved have sentences of their own.
- A failed request names the module also when only a wrap of the error held it. `the registry did not answer` ends with what stopped the request (`connection refused`, `timed out`), never with its address.
- A name that nothing declares reads `this is no value and no known name: put text in quotes, or check the name`, and another expression without a value reads `this expression gives no value`: the finding never repeats what was typed. The text of the error still holds it.
- A value is quoted only where the source writes it as a literal: not one that a reference or an expression gives to a field.
- A name written below a secret field is not shown, and a key written twice is not named.
- While a module is built, a finding shows the module's own constants, and the form of a wrong version or module path.
- A path or a module name is never cut.
- Two values files that differ show both values for a plain field that is no secret.

## Upgrading to 1.3.0

No Go API changes or goes away. `errors.Explain` is new. What you may see differently:

- Some error texts name the in-memory directory of a published module with another spelling (`/opm-registry-module/x.example~modules~app@v0@v0.1.0`). Do not parse such a path.
- `ValidateConfigDetailed` now refuses a field that the schema does not have below an optional field (`opt: {y: 5}` where `#config` declares `opt?: {x?: int}`). `SynthesizeInstance` and `AcquireInstanceFromDir` refused such values already, so no instance that was accepted is refused now.
- When an instance package does not build because a value is wrong, `AcquireInstanceFromDir` returns the error of the values check (`instance "web": #module.#config.replicas: ...`) instead of the build error.
- An object given where the schema takes a plain value is reported as a wrong type only, without "field not allowed" for each of its fields.
- A frontend that rewrites CUE error texts itself can use `errors.Explain` instead.

## Upgrading to 1.2.0

No Go API changes or goes away. Check the values files that your program passes to the kernel:

- A JSON, YAML or `.txt` file was accepted and not applied on the instance path. JSON and YAML files are now applied, so the result of a build can change. A `.txt` file, a file with another extension and a file with no extension are now refused.
- A JSON file with a field beside `values` is now refused. A CUE file with such a field works as before.

## Acquire an instance

`Render` imports the instance as a CUE package, so the instance must carry a `Source` (where its package lives). Two entry points produce one; both validate values where they are applied, inside the build, and assert concreteness on the built spec, so the result is concrete and schema-checked.

**From typed inputs** (a frontend that has the module and the values in hand): `Kernel.SynthesizeInstance` stages a virtual package that imports the module, writes the caller's values, and validates it in one build.

```go
inst, err := k.SynthesizeInstance(ctx, kernel.InstanceInput{
    Module:    mod,
    Name:      "web-app-demo",
    Namespace: "default",
    Values:    []kernel.Source{defaults, user, prod},
})
if err != nil {
    return err
}
```

`InstanceInput.Values` is the same `[]kernel.Source` `ValidateConfigDetailed` takes, so a frontend wraps its values once and passes the same slice everywhere. The kernel owns the schema cache; `InstanceInput` carries none.

**From an authored package on disk** (a `ModuleInstance` package that is already fully concrete): `Kernel.AcquireInstanceFromDir` loads it through the shape gate, processes it as authored (extra values are opt-in, below), and stamps its `Source`.

```go
inst, err := k.AcquireInstanceFromDir(ctx, "./instance/")
if err != nil {
    return err
}
```

**From an authored package plus extra values** (a frontend layering `-f` files onto an instance package): pass them as trailing `Source` arguments — the same values `ValidateConfigDetailed` takes. The kernel reads the package's on-disk files into an in-memory overlay, renders the unified sources as a package file declaring `values` beside them, and builds the package once through the instance shape gate, so the merge is the schema's own values unification. The caller's directory is never written to; the returned `Source` is overlay mode and renders like any other.

```go
prod, _ := k.LoadSourceFromFile("./prod.cue")

inst, err := k.AcquireInstanceFromDir(ctx, "./instance/", prod)
if err != nil {
    // A source conflicting with the package's own values or the module's
    // #config fails here, attributed to the source's Origin.
    return err
}
```

Only the two acquirers above produce a `*module.Instance`, and every instance they return carries a `Source`; the raw value is `Instance.Package`.

## Acquire a platform module

A platform is a CUE module on disk that imports its catalogs: every `#registry` entry embeds a catalog by import, and core derives the entry's version and the platform's `#composedTransformers` from it. The kernel acquires such a module with `Kernel.AcquirePlatformFromDir`, which loads the package through the platform shape gate and stamps its `Source`.

```go
plat, err := k.AcquirePlatformFromDir(ctx, "./platform/")
if err != nil {
    return err
}
```

The shape gate refuses a `#registry` entry that embeds no catalog (the pre-0019 subscription shape with a `version` scalar) as `oerrors.ErrMissingRequiredField`, the sentinel declared in `opm/errors` alongside `ErrInvalidPackage` and `ErrWrongKind`. There is no materialize step and no platform synthesis: the platform's catalogs are resolved by the render build, through `CUE_REGISTRY` or `WithRegistry`, exactly as any other CUE import.

**From catalog coordinates** (a Platform CR, a seeded local default): `opm/helper/platformmodule` generates the module. `Roots` turns the subscriptions into dependency roots (core pinned at the kernel's verified release, `schema.DefaultSchemaVersion()`; a frontend that needs another core build assembles the `[]Dep` roots itself), `Closure` derives the full dependency list from the published module files through a registry you configure explicitly (the once-at-generation tidy, enhancement 0019 ("The render module's `cue.mod` is derived by promotion, never computed, and a render refuses when derivation cannot cover a path")), `Generate` renders `cue.mod/module.cue` and `platform.cue` deterministically, and `Files.WriteTo` writes them into a directory you own. The frontend keeps the directory lifecycle (generations, caching); the kernel acquires the result as above.

```go
import "github.com/open-platform-model/library/opm/helper/platformmodule"

entries := []platformmodule.Entry{
    {Path: "opmodel.dev/catalogs/opm@v4", Version: "4.9.0", Enable: true},
}
src, err := platformmodule.NewRegistry(platformmodule.RegistryConfig{
    Registry:   registry,      // CUE_REGISTRY syntax
    ClientType: "opm-cli",     // reported to registries
    Env:        os.Environ(),  // where CUE_CACHE_DIR is read from
})
if err != nil {
    return err
}
deps, err := platformmodule.Closure(ctx, src, platformmodule.Roots(entries))
if err != nil {
    return err
}
files, err := platformmodule.Generate(platformmodule.Input{
    Name:       "local",
    Type:       "kubernetes",
    ModulePath: "opmodel.dev/platforms/local@v0", // reserved, never published
    Entries:    entries,
    Deps:       deps,
})
if err != nil {
    return err
}
if err := files.WriteTo(platformDir); err != nil {
    return err
}
plat, err := k.AcquirePlatformFromDir(ctx, platformDir)
```

Each `#registry` entry stamps the subscription's version as its expected `version`; core unifies it with the imported catalog's own readout, so a catalog build that does not match fails the acquire naming the entry.

## Render

`Kernel.Render` renders the instance against the platform as one CUE build: it stages a generated render module that imports both, builds it once in a fresh `cue.Context`, decodes the matching verdicts and the rendered output, and drops its own references to the context. Matching and transformer execution run inside the build as CUE; the instance is rendered as processed, and `Render` performs no validation pass of its own.

```go
import (
    "encoding/json"
    "errors"

    oerrors "github.com/open-platform-model/library/opm/errors"
)

result, err := k.Render(ctx, kernel.RenderInput{
    Instance:    inst,
    Platform:    plat,
    RuntimeName: "opm-cli",
    // Skew: kernel.SkewWarn (default) renders against the platform's build and
    // marks the path's ResolvedVersions row Newer; kernel.SkewRefuse fails
    // before evaluation with *oerrors.SkewError.
})
if err != nil {
    var rerr *kernel.RenderError
    if errors.As(err, &rerr) {
        // The build ran and the fail-closed gate refused: rerr.Diagnostics
        // carries every verdict (Pairs, Unmatched, Unresolved, Unify,
        // UnhandledTraits, OverSubscribed, Collisions, Routable,
        // ResolvedVersions, and RequiredContracts, the instance's contract
        // demand) and rerr.Err the typed causes, in the order the
        // RenderError doc gives, each reachable through errors.As.
        var unmatched *oerrors.UnmatchedComponentsError
        if errors.As(rerr.Err, &unmatched) {
            // unmatched.Components: one row per component, each carrying its
            // CandidateVerdicts (transformer, matched, missing labels).
        }
    }
    return err
}
// Advisory facts are rows, not messages: the frontend words them.
for comp, traits := range result.Diagnostics.UnhandledTraits {
    _, _ = comp, traits // an optional trait no matched transformer handles
}
for _, r := range result.Diagnostics.ResolvedVersions {
    if r.Newer {
        // the module requires r.ModuleVersion, the platform carries r.PlatformVersion
    }
}
for _, r := range result.Compiled {
    // Decode r.JSON with a JSON decoder, or marshal it to YAML.
    var obj map[string]any
    if err := json.Unmarshal(r.JSON, &obj); err != nil {
        return err
    }
    _ = obj // one rendered object
}
```

Each `*kernel.Compiled` carries Instance / Component / Transformer FQN provenance and the object in `JSON`; the `Compiled` doc comment and the [`opm/kernel` package documentation](../opm/kernel/doc.go) state the contract. Platform identity for compiled output is the frontend's concern: a Kubernetes frontend passes `result.Compiled` to `object.Export` (package `opm/k8s/object`), and any other frontend reads `Compiled.JSON` with the decoder it has.

### Dry run

There is no separate match verb. A dry run is `Render` with `Compiled` discarded: the build evaluates every matched pair regardless, and `result.Diagnostics` (or `rerr.Diagnostics` on a refusal) carries the pairing diagnosis.

```go
result, err := k.Render(ctx, kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "opm-cli"})
var rerr *kernel.RenderError
switch {
case err == nil:
    report(result.Diagnostics.Pairs, result.Diagnostics.Unmatched)
case errors.As(err, &rerr):
    report(rerr.Diagnostics.Pairs, rerr.Diagnostics.Unmatched)
default:
    return err // refused before evaluation: missing Source, uncovered path, skew under SkewRefuse
}
```

## Entry points

| Method                                | Frontend subcommand          | Purpose                                                                      |
| ------------------------------------- | ---------------------------- | ---------------------------------------------------------------------------- |
| `Kernel.AcquireModuleFromDir`         | (module load)                | Module package from disk, `Source` stamped as a byte overlay                 |
| `Kernel.AcquireModuleFromRegistry`    | (module fetch)               | Published module by `path@version`, `Source` stamped                         |
| `Kernel.AcquirePlatformFromDir`       | (platform load)              | Platform module from disk (hand-written or `platformmodule`-generated), `Source` stamped |
| `Kernel.AcquireInstanceFromDir`       | (instance load)              | Authored instance package, validated, `Source` stamped; trailing `Source` values layer on |
| `Kernel.SynthesizeInstance`           | (typed inputs)               | Instance from module + values, validated, `Source` stamped                   |
| `Kernel.Render`                       | `render` / `apply` / dry run | One CUE build — rendered `[]*kernel.Compiled` plus `RenderDiagnostics`         |

Values are validated where they are applied, inside the build each instance acquirer runs, and `Render` renders the instance as processed.

## Removed entry points

The previous entry points have all been removed. If you have old code calling any of these, migrate to the `*Kernel` methods listed in the table above:

| Removed                                          | Replacement                                                                 |
| ------------------------------------------------ | --------------------------------------------------------------------------- |
| `(*Kernel).Compile`, `kernel.CompileInput`       | `(*Kernel).Render`, `kernel.RenderInput`                                    |
| `(*Kernel).Match`, `kernel.MatchInput`           | `(*Kernel).Render`; read `RenderDiagnostics.Pairs` / `.Unmatched`           |
| `(*Kernel).Materialize`, `opm/materialize`       | `(*Kernel).AcquirePlatformFromDir`; the render build resolves the catalogs  |
| `(*Kernel).SynthesizePlatform`, `synth.Platform` | Write the platform as a CUE module importing its catalogs; acquire it       |
| `compile.UnmatchedComponentsError`               | `oerrors.UnmatchedComponentsError` (same shape)                             |
| `compile.CompileModuleInstance`                  | `(*Kernel).Render`                                                          |
| `compile.ProcessModuleInstance`                  | `(*Kernel).AcquireInstanceFromDir` / `(*Kernel).SynthesizeInstance`         |
| `module.ParseModuleInstance`                     | `(*Kernel).AcquireInstanceFromDir` / `(*Kernel).SynthesizeInstance`         |
| `(*Kernel).ProcessModuleInstance`                | `(*Kernel).AcquireInstanceFromDir` (with trailing values) / `(*Kernel).SynthesizeInstance` |
| `(*Kernel).ValidateConfig`, `ValidateConfigPartial`, `kernel.Partial` | `(*Kernel).ValidateConfigDetailed` with a one-element `[]kernel.Source`; no partial-mode entry |
| `(*Kernel).LoadSourceFromString`                 | `(*Kernel).LoadSourceFromBytes(origin, []byte(s))`                          |
| `(*Kernel).NewInstanceFromValue`, `module.NewInstanceFromValue` | `(*Kernel).AcquireInstanceFromDir` / `(*Kernel).SynthesizeInstance` |
| `module.CueContextOwner`, `platform.CueContextOwner` | `module.NewModuleFromValue(v)` / `platform.NewPlatformFromValue(v)` take the value only |
| `(*Kernel).CueContext()`                         | `cuecontext.New()` for a value that stands alone; `v.Context()` of the value it will unify with; the schema's is `k.SchemaCache().Get()` then `.Context()` |
| `kernel.Source{Value: v, Origin: o}`             | `kernel.Source{Origin: o, Data: b}` (`LoadSourceFromBytes` / `LoadSourceFromFile`; the kernel compiles the bytes where it uses them) |
| `(*schema.Cache).Get(ctx)`                       | `(*schema.Cache).Get()`; the cache owns a private context                  |
| `loaderfile.LoadInstanceFile`                    | `Kernel.AcquireInstanceFromDir`                                             |
| `opm/loader/` shim, `opm/helper/loader/**`       | `Kernel.Acquire*` (the loader is `opm/internal/loader`)                     |
| `loaderfile.LoadOptions{Registry: r}`            | `kernel.WithRegistry(r)` at construction                                    |
| `synth.InstanceInput{…}`                         | `kernel.InstanceInput{…, Values: []kernel.Source{…}}`                       |
| `(*Kernel).LoadModulePackage` + `NewModuleFromValue` | `(*Kernel).AcquireModuleFromDir`                                        |
| `(*Kernel).LoadPlatformPackage` + `NewPlatformFromValue` | `(*Kernel).AcquirePlatformFromDir`                                  |
| `(*Kernel).LoadInstancePackage`                  | `(*Kernel).AcquireInstanceFromDir`                                          |
| `kernel.AcquireOption`, `kernel.WithValues`      | trailing `...kernel.Source` on `AcquireInstanceFromDir`                     |

## Further reading

- [`README.md`](../README.md) — kernel scope, layout, the render pipeline.
- [`CONSTITUTION.md`](../CONSTITUTION.md) — design principles.
- [`adr/005-shares-nothing-renders.md`](../adr/005-shares-nothing-renders.md) — the render concurrency contract and pool sizing.
- [`docs/design/`](design/) — CUE evaluator notes.
