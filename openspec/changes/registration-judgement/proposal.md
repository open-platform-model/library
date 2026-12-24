## Why

The controller judges a `TransformerRegistration` only after it is installed. A refused provider upgrade then already runs its new software. The controller and the cli must both ask before they install: would this claim be accepted, and which instances would be stranded. Two frontends need one set of rules, so the judgement moves into the library.

## What Changes

- New package `opm/registration`: it judges a claim from plain values, the acquired catalog and the built platform, and says which instances a lost contract strands.
- The rules, their order, their tie-breaks and their message texts are those the controller has today.
- It says which failed catalog acquisition is a refusal and which one passes by itself.
- ADR-018 amends ADR-009: this one verdict about a catalog is the library's.

Out of scope: the provider identity check, conditions, requeue, activation and finalizers stay in the controller. The library reads no cluster.

## User stories

- As an operator, I want a provider upgrade that would be refused to be stopped before it is installed, so that the old software and the old catalog stay together.
- As a cli user, I want the same answer as the controller gives, so that the two tools never disagree.

## Capabilities

### New Capabilities

- `registration-judgement`: the pure verdict on a claim and the instances a loss strands.

### Modified Capabilities

- `helper-packages`: `opm/registration` joins the kernel tier.

## Impact

**SemVer: MINOR.** New exported package; no existing identifier changes. Downstream: `opm-controller` replaces its own rules with calls to the package; `cli` calls it before it installs. Complexity: one package, justified by two consumers that must agree.

## Enhancement

None.
