# Spec Delta

## ADDED Requirements

### Requirement: One export returns each rendered object's JSON, decoded object and provenance

The library SHALL provide, in `opm/k8s/object`, an export of a render's compiled objects that returns for each one, in input order, its JSON as the kernel made it, the object decoded from those same bytes, and its instance, component and transformer. The export SHALL read no CUE value and SHALL export nothing from CUE again. Source: enhancement 0012 (the fenced Kubernetes tier).

#### Scenario: One export feeds every consumer of the object

- **WHEN** a list of compiled objects is exported
- **THEN** each result's JSON equals the `JSON` of its compiled object byte for byte, and each result's object equals what that JSON decodes to
- **AND** each result carries the instance, component and transformer of its compiled object, in input order

### Requirement: The export leaves its input alone

The export (Requirement: One export returns each rendered object's JSON, decoded object and provenance) SHALL NOT change its input. A result MAY share the bytes of its compiled object.

#### Scenario: The input survives the export

- **WHEN** a list of compiled objects is exported
- **THEN** the list and the JSON, instance, component and transformer of each compiled object are unchanged afterwards

### Requirement: A failing export names the position and the pair of the object

A failure (Requirement: One export returns each rendered object's JSON, decoded object and provenance) SHALL name the position of the failing object in the input and the component and the transformer that rendered it. Bytes that are not JSON, and JSON that is not an object (`null`, a list or a string), SHALL fail, so every exported object carries a non-nil object map. A nil entry SHALL fail and SHALL NOT panic. The export SHALL stop at the first failure and return no result.

#### Scenario: A value that is not an object fails the export

- **WHEN** one compiled object in the list holds JSON that is a list, a string or `null`
- **THEN** the export fails with an error that names its position, its component and its transformer, and returns no result

#### Scenario: Bytes that are not JSON fail the export

- **WHEN** one compiled object in the list holds bytes that do not parse as JSON
- **THEN** the export fails with an error that names its position, its component and its transformer

#### Scenario: A nil entry fails the export

- **WHEN** one entry of the list is nil
- **THEN** the export fails with an error that names its position, and does not panic

## MODIFIED Requirements

### Requirement: The Kubernetes tier imports no cluster client or controller framework

Beyond the standard library, a non-test file under `opm/k8s/` MAY import only the kernel's exported packages and `k8s.io/apimachinery`. No file under `opm/k8s/` SHALL import `k8s.io/client-go`, `sigs.k8s.io/controller-runtime`, any package under `github.com/fluxcd/` or any cluster client. Source: enhancement 0012 (the fenced Kubernetes tier).

#### Scenario: Lint refuses a cluster client in the tier

- **WHEN** a change adds an import of `k8s.io/client-go`, `sigs.k8s.io/controller-runtime` or a `github.com/fluxcd/` package to a file under `opm/k8s/`
- **THEN** `task lint` fails naming the forbidden import

#### Scenario: Lint refuses a Kubernetes module other than apimachinery in the tier

- **WHEN** a change adds an import of `k8s.io/api`, `k8s.io/utils`, `k8s.io/klog` or `sigs.k8s.io/yaml` to a file under `opm/k8s/`
- **THEN** `task lint` fails naming the forbidden import
- **AND** an import of `k8s.io/apimachinery` together with `opm/kernel` in the same file passes

#### Scenario: Lint refuses a Kubernetes module in the helper tier

- **WHEN** a change adds an import of `k8s.io/apimachinery` or any other `k8s.io` or `sigs.k8s.io` package to a file under `opm/helper/`
- **THEN** `task lint` fails naming the forbidden import

#### Scenario: Lint refuses a helper or internal import in the tier

- **WHEN** a change adds an import of a package under `opm/helper/` or `opm/internal/` to a file under `opm/k8s/`
- **THEN** `task lint` fails naming the forbidden import

#### Scenario: Lint refuses an unlisted third-party import in the tier

- **WHEN** a change adds an import of `github.com/google/uuid` to a non-test file under `opm/k8s/object/`
- **THEN** `task lint` fails naming the import

### Requirement: Non-test files of the Kubernetes tier import from a strict allow list

For non-test files under `opm/k8s/` the repository lint gate SHALL also enforce the allowed set as a strict allow list: the Go standard library, `k8s.io/apimachinery` and the library's own `opm/` packages, so any other third-party import is refused without a reviewer having to notice it. The CUE SDK is not in the list, because the tier reads a rendered object as JSON and holds no CUE value. Source: enhancement 0012 (the fenced Kubernetes tier).

#### Scenario: Lint refuses a sibling CUE module in the tier

- **WHEN** a change adds an import of `cuelang.org/go/cuego` to a non-test file under `opm/k8s/`
- **THEN** `task lint` fails naming the import

#### Scenario: Lint refuses the CUE SDK in the tier

- **WHEN** a change adds an import of `cuelang.org/go/cue` to a non-test file under `opm/k8s/`
- **THEN** `task lint` fails naming the import

## REMOVED Requirements

### Requirement: A Resource carries a rendered object and its provenance

**Reason**: A `kernel.Compiled` holds the JSON of a rendered object and its provenance, so a `Resource` would repeat it field for field.

**Migration**: Pass `RenderResult.Compiled` to the export of `opm/k8s/object`. `Resource`, `NewResource` and `Resources` are removed.

### Requirement: A Resource exposes the object's fields and its JSON and unstructured forms

**Reason**: `Resource` is removed. Each result of the export holds the JSON and the decoded object.

**Migration**: Read the kind, the name, the namespace, the labels and the annotations from the `Object` of a result of the export, and the JSON from its `JSON`.

### Requirement: One export returns each Resource's JSON, object and provenance

**Reason**: The kernel makes the JSON of each object inside `Render`, so the export exports nothing from CUE and takes no `Resource`.

**Migration**: See "One export returns each rendered object's JSON, decoded object and provenance".

### Requirement: The export leaves the input Resources alone

**Reason**: The input of the export is the list of compiled objects, which holds no CUE build to release.

**Migration**: See "The export leaves its input alone". A caller no longer drops its input after the export to free memory.

### Requirement: A failing export names the Resource, its position and the step

**Reason**: The export from CUE moved into `Render`, so the export of the tier has one way to fail, the decode, and has no step to name.

**Migration**: See "A failing export names the position and the pair of the object". An output that CUE cannot export fails `Render` with a transform error; treat every failure of the export as a failed decode.
