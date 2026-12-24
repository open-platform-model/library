## MODIFIED Requirements

### Requirement: Two tiers lie outside opm/helper
The packages outside `opm/helper/` SHALL fall into two tiers: the kernel (`opm/kernel`, `opm/module`, `opm/platform`, `opm/catalog`, `opm/registration`, `opm/schema`, `opm/errors` and `opm/internal/**`), whose contract every frontend MUST honour, and the Kubernetes tier under `opm/k8s/` (ADR-011, requirement "The Kubernetes tier binds a Kubernetes frontend" in `kubernetes-tier`), whose contract every frontend that targets Kubernetes MUST honour. Neither tier SHALL be described as opt-in.

#### Scenario: The packages outside the helper tree fall into two tiers

- **WHEN** the packages outside `opm/helper/` are read
- **THEN** they fall into two tiers: the kernel, whose contract every frontend MUST honour, and the Kubernetes tier under `opm/k8s/`, whose contract every frontend that targets Kubernetes MUST honour, and neither tier is described as opt-in

## REMOVED Requirements

### Requirement: The exported packages outside opm/helper and opm/k8s are exactly the six kernel packages
**Reason**: `opm/registration` is a seventh kernel package, so the count in the name is wrong.
**Migration**: none; see the requirement added below.

## ADDED Requirements

### Requirement: The exported packages outside opm/helper and opm/k8s are exactly the kernel packages
The exported packages outside `opm/helper/` and `opm/k8s/` SHALL be exactly `opm/kernel`, `opm/module`, `opm/platform`, `opm/catalog`, `opm/registration`, `opm/schema` and `opm/errors`: no publish-side or presentation package SHALL ship in the library.

#### Scenario: The exported packages outside the helper and Kubernetes trees are the kernel packages

- **WHEN** the exported packages outside `opm/helper/` and `opm/k8s/` are listed
- **THEN** they are exactly `opm/kernel`, `opm/module`, `opm/platform`, `opm/catalog`, `opm/registration`, `opm/schema` and `opm/errors`, and no publish-side or presentation package ships in the library
