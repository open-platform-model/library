# OPM Library

The OPM kernel: a Go library that acquires Modules, Platforms and Catalogs, builds Module Instances and
renders them against a Platform. Every frontend (`cli`, `opm-controller`) embeds it. These terms win over
generic architecture words such as module, interface, seam or adapter.

## Language

### Kernel and tiers

**Kernel**:
The single struct, in `opm/kernel/`, through which a frontend calls every acquire, synthesize, validate and render verb. It holds a schema cache and no build context.
_Avoid_: Engine, runtime, core library, SDK

**Frontend**:
A program that embeds the Kernel and owns presentation, I/O policy and cluster actions, such as the `cli` or the `opm-controller`.
_Avoid_: Consumer app, client, runtime

**Kernel tier**:
The `opm/` packages every frontend must honour: `kernel`, `module`, `platform`, `catalog`, `registration`, `schema` and `errors`.
_Avoid_: Core, public API layer

**Kubernetes tier**:
The `opm/k8s/` packages beside the Kernel that hold the Kubernetes decisions OPM makes. A Kubernetes frontend must honour them; the Kernel never imports them.
_Avoid_: Kubernetes adapter, k8s helpers

**Helper tier**:
The opt-in `opm/helper/` packages. A frontend may skip them, and no kernel or Kubernetes-tier package may import them.
_Avoid_: Utils, convenience layer

**Verb**:
A public Kernel method that does one operation: acquire, synthesize, validate or render. It shares nothing with other verbs.
_Avoid_: Command, endpoint, API call

**Finding**:
One problem that `errors.Explain` reads off an error of the Kernel: the field in the user's terms, a message in simple words and the places in files, as plain data.
_Avoid_: Diagnostic (the rows of a render), issue, violation

### Artifacts

**Artifact**:
One of the four kinds the Kernel holds: Module, Module Instance, Platform and Catalog. Each has the shape Metadata plus Package, plus a Source when the Kernel staged it.
_Avoid_: Object, definition

**Module**:
The `#Module` artifact (`*module.Module`): a published or on-disk CUE module that declares components and a `#config` schema.
_Avoid_: Package, app, chart

**Module Instance**:
The `#ModuleInstance` artifact (`*module.Instance`): a Module with concrete values filled in, ready to render.
_Avoid_: Release, deployment, install

**Platform**:
The `#Platform` artifact (`*platform.Platform`): a CUE module that imports its Catalogs and is the only platform input of Render.
_Avoid_: Environment, cluster

**Catalog**:
The `#Catalog` artifact (`*catalog.Catalog`): an acquired kind that the Kernel reads and derives from but never renders and never judges beyond its shape.
_Avoid_: Registry, library of resources

**Component**:
A unit inside a Module Instance, read through `Instance.Components`, that the matcher pairs with Transformers.
_Avoid_: Service, workload, part

**Source**:
The staged tree an artifact was loaded or built from (`module.Source`), in on-disk mode or in overlay mode (files as bytes in memory, so a render writes no staging file). It lets a later build import the artifact as a package.
_Avoid_: Files, checkout, bundle

**Values source**:
One values input, CUE source bytes plus an origin, that the Kernel validates and layers (`kernel.Source`). It is not a staged tree.
_Avoid_: Values file, config input

### Registration

**Claim**:
A transformer registration as the rules read it (`registration.Claim`): a provider module's statement that a Catalog at one version implements named Provider-fulfilled contracts. A frontend stores it and records its verdict.
_Avoid_: Request, subscription, Registry entry

**Stranded instance**:
A Module Instance that demands a contract the Platform would lose. It keeps running and cannot be rendered again.
_Avoid_: Broken instance, orphan

### Rendering

**Render**:
The single verb that builds one CUE module importing a Module Instance and a Platform, then decodes verdicts and output. Matching and execution happen in CUE, not Go.
_Avoid_: Compile, materialize, build, deploy

**Transformer**:
A Catalog entry (`#ComponentTransformer`) that matches a Component and produces output objects from it. The Platform composes the Transformers of its Catalogs.
_Avoid_: Plugin, generator

**Contract**:
A key, a Resource or Trait FQN, that a Catalog defines in its contract maps. The Platform's `#contracts` inventory records which keys are defined, required and provided.
_Avoid_: Capability, interface, requirement

**Demand**:
A Component's requirement of a Contract: every declared Resource is a required demand, and a Trait is one unless it is optional. A demand nothing on the Platform fulfils is an unresolved demand.
_Avoid_: Request, dependency

**Resource**:
A kind of Contract (`#Resource`) that a Catalog defines in `#resources` and a Component declares. Not a Kubernetes object.
_Avoid_: Object, manifest

**Trait**:
A kind of Contract (`#Trait`) that a Catalog defines in `#traits` and a Component declares. An optional Trait that no Transformer handles is reported as an unhandled trait, not as a refusal.
_Avoid_: Option, feature, annotation

**Provider-fulfilled contract**:
A Contract whose demand carries `fulfilment: "provider"`, so the Platform must carry exactly one Provider for it.
_Avoid_: Singleton transformer, platform service

**Provider**:
A Catalog whose Transformers fulfil a provider-fulfilled Contract that another Catalog defines (`Catalog.Provides`).
_Avoid_: Plugin, backend

**Registry entry**:
One `#registry` line of a Platform that embeds a Catalog by import. Two majors of one Catalog are two entries.
_Avoid_: Catalog install, plugin registration

**Verdict row**:
Plain data (no `Error` method) that the render build decided, such as an unresolved demand, an unmatched component or a contract collision. Rows travel on the render diagnostics.
_Avoid_: Error, warning, finding

**Gate cause**:
A pointer-receiver error that the fail-closed gate raises. All but the not-routable catch-all aggregate verdict rows, carry them unchanged and wrap nothing.
_Avoid_: Render error, failure

**Fail-closed gate**:
The Kernel check after the render build that turns refusing verdicts into a `*RenderError`, in a fixed cause order.
_Avoid_: Validation step, guard

**Core floor**:
The oldest core release a Platform may pin and still render, set by the presence of `providedBy` in `#contracts`. An older pin is refused.
_Avoid_: Minimum version, compat check

**Catalog skew**:
The case where an instance Module requires a newer OPM-namespace Catalog build than the Platform carries. A `SkewPolicy` chooses to warn or refuse.
_Avoid_: Version drift, mismatch (alone: Core major mismatch is another concept)

**Core major mismatch**:
The case where the Platform module, or the module of an enabled Catalog of the Platform, imports another `opmodel.dev/core` major than the kernel is built on. A core major is a breaking change, so `AcquirePlatformFromDir` refuses the Platform when it is loaded (`CoreMajorMismatchError`) and no Render runs with it. `Render` runs the same check before staging, on the core imports the Platform recorded when it was constructed, so a Platform built by hand with its Source set is refused too. When the Platform does not build, every module of its Load graph counts, a disabled Catalog included; `Render` counts them all too for a hand-built Platform whose `#registry` cannot be walked as fields. It concerns core majors, not the Catalog builds of Catalog skew.
_Avoid_: Core skew, core version clash

**Module core missing**:
The case where a Module lists no `opmodel.dev/core` at the major the kernel makes an instance on, so `SynthesizeInstance` cannot build it (`ModuleCoreMissingError`). The Platform plays no part.
_Avoid_: Missing core dependency

**Load graph**:
The record of the modules a CUE package was loaded from and the packages each one imports. A built package value carries it, and so does the loaded package of a Platform that does not build. The kernel reads from it the core module that each module of a Platform and its Catalogs resolved its core imports to (the module with its major, whatever way the import is spelled), and a value with no load graph gives no answer.
_Avoid_: Dependency graph, import tree

**Compiled**:
One rendered object from Render, as JSON bytes, with instance, component and Transformer provenance and no platform-native fields. It holds no CUE value.
_Avoid_: Manifest, output, resource

### Schema

**Core schema**:
The `opmodel.dev/core@v1` CUE module that defines the artifact shapes, resolved at runtime through `CUE_REGISTRY` and memoized per Kernel in a `*schema.Cache`. The default loader pins an exact release.
_Avoid_: Spec, API, types

### Kubernetes tier

**Inventory**:
The record of the objects a Module Instance owns, as a list of entries. A frontend stores it; the library owns no wire shape for it.
_Avoid_: State, status, manifest list

**Stale set**:
The previously applied objects that the current render no longer produces; a prune removes them. It ignores component and API version when it compares identity.
_Avoid_: Orphans, diff

**Ownership verdict**:
A pure per-object answer from `opm/k8s/ownership` on whether apply or delete may proceed, with a reason both frontends word the same.
_Avoid_: Permission, policy check

**Adopt annotation**:
The annotation a user sets on a live object, with an instance UUID as value, to let that instance apply over an object it does not own.
_Avoid_: Takeover flag, claim label

**Keep annotation**:
The annotation a module author or a user sets on an object so that OPM does not delete it. An object that it holds is **marked to stay**, and is still the instance's own.
_Avoid_: Delete protection, resource policy, pin

**Namespace mark**:
One of the two annotations a user sets on a Kubernetes Namespace, `opmodel.dev/suspend` and `opmodel.dev/prune`, to suspend its apps or to say whether their objects are deleted.
_Avoid_: Namespace label, policy, tenant setting

**Unmanaged field**:
A field that an object names in the annotation `opmodel.dev/unmanaged-fields`. An apply leaves it at the value of the cluster. Only when the module drops the list entry around it does the field go with the entry.
_Avoid_: Ignored field, drift exception

**Disk guard**:
The pure rule in `opm/k8s/disks` that refuses, before the first write, a new version whose StatefulSet would mount another claim than the one that holds the data. It returns one **move** for each such volume.
_Avoid_: Data policy, volume check

**Revision**:
One version of a Module Instance that was applied: its module, module version and values, with a number that counts up. The record of the instance remembers a list of them, by the rules in `opm/k8s/revisions`, and holds no objects for them.
_Avoid_: Snapshot, backup, release, history entry

**Deletion plan**:
The ordered list of inventory entries to delete, advanced one action per call with caller-owned state. Kernel plans, caller runs.
_Avoid_: Uninstall script, teardown workflow
