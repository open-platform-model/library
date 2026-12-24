## Context

A dependency resolution failure has no coordinate. The request that got no answer is in the cause with its address, which can hold a credential.

## Decisions

- Addresses are removed before a module name is searched for.
- The end of a cause is taken from a list of known phrases, else its last part when that part is plain words.

## Alternatives

- Quote the cause: rejected, it holds the address of the request.
