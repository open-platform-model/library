# ADR-017: The migration rule is armed at v1.0.0, and review enforces it

## Status

Accepted (2026-12-21). Implemented by `library-1-0-0`. Supersedes [ADR-004](004-migration-docs-structure.md) for the time and the means of enforcement. The format of an ADR has no partial supersede, so ADR-004 is marked Superseded as a whole. Its layout and its correlation rule stay in force and are restated by reference below. Reversibility: two-way. Arming the gates later changes no rule of this ADR.

## Context

ADR-004 chose per-change migration fragments under `migrations/`, and chose to arm their enforcement "at GA, not before". It also said that the GA change would build the gates, the graduation job and the skill. The `library-1-0-0` change makes `v1.0.0` the first stable release. That change holds no code, and the gates need design of their own. They are tracked in https://github.com/open-platform-model/library/issues/290.

If the rule waited for the gates, a break after `v1.0.0` would carry no fragment rule at all. If the release waited for the gates, `v1.0.0` would slip for work that is not part of it.

The api-diff check compares the exported API with the last release tag. It sees a break of an exported type or signature. It cannot see a break of documented behaviour, such as a changed default or a changed error text.

## Decision

From the `v1.0.0` release, the migration rule is armed:

- A breaking change of the exported `opm/` API is a new major. Its pull request carries a fragment `migrations/unreleased/<slug>.md` and a `Migration: <slug>` trailer, or `Migration: none, <reason>`. The layout, the slug correlation and the escape hatch are those of ADR-004.
- Until the gates of issue 290 run, review enforces the fragment and the trailer. Review does not merge a breaking pull request that carries neither.
- The api-diff check fails a break of an exported type or signature, and names the folder `migrations/unreleased/`. It does not see a break of documented behaviour. Review finds that break.
- The gates, the release backstop that graduates fragments, and the `migration` skill are built later, in the work of issue 290, before the first breaking change after `v1.0.0`.

Alternatives rejected: keeping the rule dormant until the gates exist (a break after `v1.0.0` would then have no rule); delaying `v1.0.0` until the gates run (the release would wait for work that it does not need); editing the text of ADR-004 in place (a change to a chosen option is a new decision).

## Consequences

**Positive:** The rule is true from the first stable release. A consumer can rely on a fragment for each break, and the release does not wait for new CI work.

**Negative:** Until the gates run, a missing fragment or trailer is caught only by a reviewer, and a break of documented behaviour is caught only by a reviewer.

**Trade-off:** The api-diff check gives a partial automatic guard now: it fails a type or signature break. The rest rests on review until issue 290 is done.
