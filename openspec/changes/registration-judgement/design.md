## Context

The rules live in the controller's claim reconciler, mixed with Kubernetes reads and writes.

## Decision

One package, `opm/registration`, in the kernel tier. It takes values and returns values.

- `Judge` returns a `Verdict` (accepted, or refused with a `Reason` and a message), or an error when no verdict can be reached. A caller treats the error as "wait".
- Rule order: provides, build compatibility, duplicate claim, contract subscribed, contract claimed. A refusal that needs no platform stands when there is no platform.
- The controller's identity check sits between the first two rules and needs the cluster. `ProvidesRefusal` is the first rule alone, so a caller can run its own check after it and then call `Judge`.
- `AcquisitionRefusal` words a failed acquisition. `Transient` says whether the failure passes by itself. Whether an earlier verdict stands stays with the caller.
- A claim with a zero creation time is not stored yet and is younger than every stored claim.
- `Stranded` answers for a refused upgrade, a smaller `provides` (`Dropped`) and a deletion.

Alternative: a callback inside `Judge` for the identity check. Rejected: a hook for one caller, where one exported rule does the same.

## Research & Decisions

### A verdict in the library

**Context**: ADR-009 admits the catalog kind on the term that the library reads and every verdict stays with the caller, and rejects a claim-verdict verb for that reason.
**Explored**: ADR-009. It had one consumer and says that its rejection is weaker with one than with two.
**Decision**: ADR-018 amends it for this one judgement. The kernel verbs and `opm/catalog` still judge nothing.
**Rationale**: the cli now needs the same verdict, and two copies of the rules give two answers.

## Public surface

New package `opm/registration`: `Judge`, `Input`, `Claim`, `Build`, `Verdict`, `Reason` and its constants, `ProvidesRefusal`, `AcquisitionRefusal`, `Transient`, `PlatformRequirements`, `Stranded`, `Instance`, `Loss`, `Dropped`.

## Risks

- A caller that leaves out an input gets a wrong acceptance. A missing catalog, platform or requirements map is an error, never an acceptance.
