## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: A held catalog is judged as its claim
A catalog the held platform took from a claim SHALL NOT be read as subscribed unless a subscription carries it. With no other claim it SHALL NOT count. With one it SHALL refuse with `ContractClaimed`, naming that claim.

#### Scenario: A second provider is named as a claim

- **WHEN** the platform holds the catalog of another claim and the judged claim provides one of its contracts
- **THEN** the verdict is `ContractClaimed` and names that claim, not a subscription
