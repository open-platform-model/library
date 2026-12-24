# ADR-018: The registration verdict is in the library

## Status

Accepted (2026-12-24). Amends [ADR-009](009-catalog-is-an-acquired-kind.md). Implemented by `registration-judgement`.

## Context

ADR-009 admitted the catalog kind on the term that the library reads and every verdict about what it reads stays with the caller. It rejected a verb that returns a verdict on a transformer registration, because the library would then own what a refusal says, and it noted that the rejection was weak with one consumer.

There are now two. A provider upgrade has to be judged before it is installed: the controller judges it before it applies, and the cli judges it before it applies by itself. Two copies of the rules would give two answers about one claim, and a user would meet the difference as a stranded instance.

## Decision

`opm/registration` holds the rules of that one verdict and its messages. It takes plain values, holds no Kubernetes type, reads no cluster and no registry, and is not a Kernel verb. ADR-009 stands for everything else: `opm/catalog` and the kernel verbs still read and derive, and judge nothing. Its test for a fifth kind is unchanged.

A frontend keeps what needs its own state: whether the claim came from the instance it names, when a verdict is recorded, whether an earlier one stands through a registry failure, and when a claim activates or may be deleted.

Two alternatives were rejected. Each frontend with its own copy: the rules have tie-breaks and message texts that drift without notice. A judgement under `opm/k8s/`: nothing in it speaks Kubernetes, and a frontend for another target that accepts providers needs the same rules.

## Consequences

**Positive:** The controller and the cli cannot give different verdicts from the same values.

**Negative:** A change to a rule or to a message is now a library release followed by two frontend releases, and the message texts are part of what the package promises.

**Update, 2026-12-24:** the cli does not use the package. It installs the software of a provider module and leaves out the registration, because only the controller can let a provider serve instances. The controller is the one consumer again. The package stays: library 1.1.0 released it, and the controller judges a claim with it before and after an apply.
