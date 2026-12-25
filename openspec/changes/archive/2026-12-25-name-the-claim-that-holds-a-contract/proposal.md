# Proposal

## Why

The built platform holds the catalogs of accepted claims beside its subscriptions. A second provider is then refused as if a subscription provided the contract, and the message asks to disable a subscription that does not exist.

## What Changes

- A provider the platform holds from another claim is refused with `ContractClaimed` and names that claim.

## User stories

- As a cluster operator, I want a refused provider to name what holds the contract, so that I remove the right thing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `registration-judgement`: the reason for a contract a claim holds.

## Enhancement

None.

## Impact

- Packages: `opm/registration`.
- SemVer: no Go API changes. A PATCH.
- Downstream: opm-controller and cli report the new reason.
