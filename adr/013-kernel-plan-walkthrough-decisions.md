# ADR-013: The kernel-plan walkthrough decisions

## Status

Withdrawn as an ADR (2026-12-14, by `render-output-plain-data`). Accepted on 2026-10-05; until 2026-12-14 this file held the table of the walkthrough decisions. The owner read the record again and found that it decides no architecture: it is a log of the answers to the tasks of the beta.1 kernel plan. The log is `references/walkthrough-decisions.md`.

## Context

Committed files of the library and of the cli cite a row of the log as `ADR-013, decision <id>`, and some name the path of this file. The number and the path are part of those citations, and most of them are in the specs.

## Decision

This file stays as the pointer of that citation form. A citation `ADR-013, decision <id>` resolves to the row `<id>` of the table in `references/walkthrough-decisions.md`. This file records no decision of its own, and its number is not reused.

The other choice was to rewrite every citation to name the log. It changes every citing line here and the citations of the cli for no gain to a reader, and the archived changes would keep the old form anyway.

## Consequences

**Positive:** Every citation still resolves, in this repository and in the cli, and the table no longer sits among the ADRs.

**Negative:** A reader takes one more step from a citation to its row, and the citation form still says "ADR" for a row of a log.
