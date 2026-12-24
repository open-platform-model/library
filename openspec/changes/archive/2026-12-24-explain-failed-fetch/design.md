## Context

A load flattens a fetch failure into the text of a failed import. CUE reports a 403 on a tag lookup as not found and drops the status and the answer.

## Decisions

- The sentence is chosen from the kind and status of the `FetchError`. The text of the cause is read only for a limit on requests and a damaged answer.
- A damaged answer to a direct fetch has no `FetchError`. `Explain` words it, and the classification stays as it is.
- A not-found without a status says that access may be refused, because the two cannot be told apart.
- Of a certificate or host name failure only the last part of the cause is quoted, so no credential of the address is.
- Two sources that differ are refused before the schema is known, so the refusal builds the schema and looks the field up.
- A field name that a module builds from a secret stays shown: hiding it would cover only some verbs.

## Alternatives

- Classify more in `Classify`: rejected, it changes what a frontend branches on.
