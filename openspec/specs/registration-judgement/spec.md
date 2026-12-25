# registration-judgement Specification

## Purpose

Define the verdict on a transformer registration and the instances a lost contract strands, as every frontend computes them from the same values (enhancement 0015).

## Requirements

### Requirement: A claim is judged from values alone
`registration.Judge` SHALL decide a claim from the claim, the acquired catalog, the built platform, the platform's resolved requirements, the enabled subscriptions, the other claims and the catalogs the held platform took from claims. It SHALL do no cluster, registry or file I/O of its own beyond what those values carry. It SHALL return an accepted verdict, or a refusal with a reason and a message that names what failed.

#### Scenario: A claim that passes every rule is accepted

- **WHEN** the catalog implements exactly the listed contracts, is build compatible and no other claim or subscription competes
- **THEN** the verdict is accepted and carries no reason

### Requirement: The listed contracts match the catalog exactly
A claim whose `Provides` differs from the provider-fulfilled contracts of the catalog, in either direction, SHALL be refused with `ProvidesMismatch`, naming both sorted lists. A catalog whose contracts cannot be derived SHALL be refused with the same reason. `ProvidesRefusal` SHALL give this one rule by itself.

#### Scenario: A subset is refused

- **WHEN** the claim lists fewer contracts than the catalog implements
- **THEN** the verdict is `ProvidesMismatch` and names both lists

### Requirement: A catalog needs no newer shared build than the platform
For each requirement of the catalog under `opmodel.dev/` or `testing.opmodel.dev/`, in path order, the claim SHALL be refused with `BuildIncompatible` when it is newer than the platform's version of the same major, or when the platform holds the module only at other majors. A requirement the platform does not carry, one without a version and one outside those prefixes SHALL NOT refuse. Unreadable requirements SHALL refuse with the same reason.

#### Scenario: A newer requirement is refused

- **WHEN** the catalog requires `opmodel.dev/core@v1` at a version above the platform's
- **THEN** the verdict is `BuildIncompatible`, naming the path, both versions and the author's fix

#### Scenario: Another major is refused without comparing versions

- **WHEN** the platform holds the module at other majors only
- **THEN** the message names each of them in sorted order, the same on every call

### Requirement: One claim holds one catalog
When another claim names the catalog of the judged claim, or contributes it, the claim with the earlier creation time SHALL hold it, ties broken by the lower name. A released claim SHALL NOT compete. A claim with a zero creation time SHALL count as younger than every stored claim. Every other claim SHALL be refused with `DuplicateClaim`, naming the holder.

#### Scenario: The younger claim is refused

- **WHEN** an older claim names the same catalog
- **THEN** the verdict is `DuplicateClaim` and names the older claim

#### Scenario: A claim not stored yet does not take over

- **WHEN** the judged claim has no creation time and a stored claim names its catalog
- **THEN** the verdict is `DuplicateClaim`

### Requirement: One contract has one provider
A claim that provides a contract which the platform counts for a catalog of its own SHALL be refused with `ContractSubscribed`, and one that provides a contract of another active, unreleased claim with `ContractClaimed`. A catalog the held platform took from a claim is judged by the requirement "A held catalog is judged as its claim". Each refusal SHALL report the first conflict in sorted order.

#### Scenario: Another provider on the platform refuses

- **WHEN** another enabled catalog provides a claimed contract
- **THEN** the verdict is `ContractSubscribed` and names the contract and the catalog

#### Scenario: The claim's own and its leaving catalog do not refuse

- **WHEN** the only counted providers are the claim's own catalog and a catalog that leaves the next platform
- **THEN** the claim is not refused for them

#### Scenario: An active claim holds its contract

- **WHEN** another active claim provides a claimed contract
- **THEN** the verdict is `ContractClaimed` and names the first such claim by name

### Requirement: No verdict is an error, never a refusal
`Judge` SHALL return an error, and no accepted or refused verdict, when the catalog, the platform requirements or the built platform is missing, or when the platform's providers cannot be read. A refusal of an earlier rule SHALL stand without the platform.

#### Scenario: No built platform

- **WHEN** the input holds no platform and no earlier rule refuses
- **THEN** `Judge` returns an error

### Requirement: The platform's requirements come from its module directory
`PlatformRequirements` SHALL read `cue.mod/module.cue` of a generated platform module and return each dependency's version by major-qualified path.

#### Scenario: An unreadable module file

- **WHEN** the directory holds no module file
- **THEN** an error is returned

### Requirement: A failed acquisition is a refusal or passes by itself
`AcquisitionRefusal` SHALL give `CatalogWrongKind` for an artifact of another kind and `CatalogUnresolved` for every other failure. `Transient` SHALL report true for a transient registry failure and for a rate limit (status 429) with no terminal typed cause, and false for every other error.

#### Scenario: A rate limit passes

- **WHEN** the registry answers 429
- **THEN** `Transient` reports true

#### Scenario: A missing catalog does not pass

- **WHEN** the registry does not hold the version
- **THEN** `Transient` reports false and the refusal is `CatalogUnresolved`

### Requirement: A loss names the instances it strands
`Stranded` SHALL return the lost contracts that at least one instance requires and the names of those instances, both sorted, and nothing when none is required. `Dropped` SHALL return the contracts of the old list that the new list leaves out.

#### Scenario: Only demanded contracts count

- **WHEN** two contracts are lost and instances require one of them
- **THEN** the result holds that contract and those instances in name order

### Requirement: A held catalog is judged as its claim
A catalog the held platform took from a claim SHALL NOT be read as subscribed unless a subscription carries it. With no other claim it SHALL NOT count. With one it SHALL refuse with `ContractClaimed`, naming that claim.

#### Scenario: A second provider is named as a claim

- **WHEN** the platform holds the catalog of another claim and the judged claim provides one of its contracts
- **THEN** the verdict is `ContractClaimed` and names that claim, not a subscription
