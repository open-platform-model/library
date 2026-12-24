# ADR-019: The library explains its errors as findings

## Status

Accepted

## Context

A frontend shows the errors of the kernel to users. Their text is CUE's: it names schema definitions (`#module.#config`), in-memory directories and cache paths, repeats one mistake for every branch of a disjunction, and can name no field at all. Each frontend rewrote that text in its own way. ADR-015 says the library projects no CUE diagnostic into a Go type.

## Decision

`opm/errors` has one function, `Explain`, that reads any error of the kernel as findings in plain data. The error values do not change, so the rule of ADR-015 for `ConfigValidationError` stands. ADR-015's ban on a projection is narrowed: the findings are the one projection, and the library still ships no printer and no layout.

Leaving each frontend to do this was not chosen: the reading of CUE's messages is the same for all of them, and only the kernel knows which fields a schema has and which it marks as secret.

## Consequences

**Positive:** A failure reads the same in every frontend, and a frontend drops its own walk of the CUE errors.

**Negative:** `Explain` matches the message formats of CUE, so a CUE upgrade can turn a finding back into CUE's own words. Its tests run on real errors to show that.

**Trade-off:** A finding quotes a value only where the schema of its field is known and shows no secret, so many findings name a type and not the value. The error text still holds what it held, secret values included.
