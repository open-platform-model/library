# Decisions

The context tool printed this file from the log. Do not edit it: the next print writes it again.

## Least confident

### What carries the answer on the provider fallback?

> The catalog-acquisition spec and the Deprecated comment of providesFold; the walkthrough log row h2 gets an amendment

**Doubt:** The walkthrough file says it is a log; an amendment of row h2 can be read as rewriting history.

### Does the README name the Go module path of the next major?

> Yes: github.com/open-platform-model/library/v2

**Doubt:** The owner may later choose another form for the next major, such as a new module, and the README then names a path that never comes.

### How do the deltas change the migration-docs spec?

> MODIFIED three requirements with their headers and scenario names kept, and two ADDED requirements: the rule from 1.0.0, and review that enforces it until the gates run

**Doubt:** The kept header 'Repo guidance states the pre-GA migration policy' now also covers the rule from 1.0.0, which can read as a mismatch.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| library 1.0.0 arms its migration rule. Must the CI gates of that rule exist before the tag? | Release now: the switch states the rule as armed and enforced by review, and an issue tracks the gates, to be built before the first break after 1.0.0 | owner |
| library keeps a fallback that its spec says is removed before GA. Keep it in 1.x, or remove it before 1.0.0? | Keep it through 1.x: the switch changes the spec and the comment to say so | owner |
| How does library reach 1.0.0? | Set prerelease to false on the package and merge a visible feat carrier, with no release-as | rule |
| Which texts does the switch change? | Each text that 1.0.0 makes false, in its smallest true form; a text scoped to the beta line that stays true is left | agent |
| Does the Pre-GA clause of CONSTITUTION.md and openspec/config.yaml change? | Leave it as written | agent |
| Do the authoring comments of the Embed the kernel page change? | Leave them | agent |
| What does the README promise at 1.0.0? | SemVer for opm/: a minor adds, a patch fixes; a break is a new major with the Go path library/v2 and a migration fragment; go get ...latest gives the newest stable release; beta-line breaks stay in the CHANGELOG; enhancement 0021 named as the GA exit criteria with the library's own | agent |

### library 1.0.0 arms its migration rule. Must the CI gates of that rule exist before the tag?

> Release now: the switch states the rule as armed and enforced by review, and an issue tracks the gates, to be built before the first break after 1.0.0

**Why:** The owner took the recommendation.

**Not chosen:**

- Build the gates first, as an OpenSpec change in library, then release: Delays every 1.0.0 by a full change

---

### library keeps a fallback that its spec says is removed before GA. Keep it in 1.x, or remove it before 1.0.0?

> Keep it through 1.x: the switch changes the spec and the comment to say so

**Why:** The owner took the recommendation.

**Not chosen:**

- Remove it before 1.0.0: one more library change and beta, then the cascade into the controller and the cli: One more beta and a cascade round before every 1.0.0

---

### How does library reach 1.0.0?

> Set prerelease to false on the package and merge a visible feat carrier, with no release-as

**Why:** The rule prerelease_line of i2c.yaml says so, and the rehearsal of 2026-12-12 showed this form proposes exactly 1.0.0.

**Not chosen:**

- Force 1.0.0 with release-as in the config: A forced version pins every later release until a second pull request removes it

---

### Which texts does the switch change?

> Each text that 1.0.0 makes false, in its smallest true form; a text scoped to the beta line that stays true is left

**Why:** The owner asked for the smallest true text for wording that is wrong at 1.0.0; records stay records.

**Not chosen:**

- Rewrite every text that names the beta line: Rewrites records such as ADRs and the walkthrough log, which are history, and grows the diff for no reader

---

### Does the Pre-GA clause of CONSTITUTION.md and openspec/config.yaml change?

> Leave it as written

**Why:** The clause is scoped until the first GA release and ends with: the MAJOR line above applies from GA. It stays true at 1.0.0.

**Not chosen:**

- Rewrite it as a stable clause: An edit of the principle source is an amendment the switch does not need: the MAJOR line above the clause already states the stable rule

---

### Do the authoring comments of the Embed the kernel page change?

> Leave them

**Why:** The owner rewrites the docs; the comments are HTML comments with no rendered text.

**Not chosen:**

- Name v1.0.0 in them: They are briefs for the owner's rewrite of the docs, each marked Verify at writing, and no reader of the site sees them

---

### What does the README promise at 1.0.0?

> SemVer for opm/: a minor adds, a patch fixes; a break is a new major with the Go path library/v2 and a migration fragment; go get ...latest gives the newest stable release; beta-line breaks stay in the CHANGELOG; enhancement 0021 named as the GA exit criteria with the library's own

**Why:** The exit rule of enhancement 0021 asks that the published API-stability statement describe the GA promise, and the migration-docs spec asks the README to name 0021 with the library's own criteria. The words are those of the earlier record with no bare at sign.

**Not chosen:**

- Only drop the beta words and keep the rest: Leaves the reader with no statement of the stable promise, which the exit rule of enhancement 0021 asks for

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| From 1.0.0 a breaking change of the exported API carries a migration fragment | public-contract | Embedders outside the repo read the migration fragment to move to a new major. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Where does the rule 'armed at 1.0.0, enforced by review until the gates exist' live? | In migrations/README.md and the migration-docs spec; ADR-004 and ADR-010 get a Status amendment line; AGENTS.md and README.md link to migrations/README.md | rule |
| Seam of the part: the release config and the texts | Not proven by a test | agent |
| Gap: no seam proves the critical behaviour that a break from 1.0.0 carries a migration fragment | Not proven by a test: review checks it until the gates exist | agent |
| What carries the answer on the provider fallback? | The catalog-acquisition spec and the Deprecated comment of providesFold; the walkthrough log row h2 gets an amendment | agent |

### Where does the rule 'armed at 1.0.0, enforced by review until the gates exist' live?

> In migrations/README.md and the migration-docs spec; ADR-004 and ADR-010 get a Status amendment line; AGENTS.md and README.md link to migrations/README.md

**Why:** AGENTS.md: a statement has one home, and README.md and AGENTS.md link to it. ADR-004 already carries two Status amendment lines.

**Not chosen:**

- Restate it in AGENTS.md, README.md and MIGRATIONS.md: Breaks the one-home rule of AGENTS.md (ADR-013, decision c4): a second copy drifts
- A new ADR: The decision is a date for an existing design, not a new design; the repo amends ADRs with a Status line

---

### Seam of the part: the release config and the texts

> Not proven by a test

**Why:** The change sets one config key that release-please reads after the merge, and changes text. The release pull request shows the proposed version before anything is tagged, and the rehearsal of 2026-12-12 proved the form. openspec validate --strict and task check:commit check the specs and the files.

**Not chosen:**

- A test that reads release-please-config.json: It would pin a config value that the release-please action reads, and prove nothing of what the action proposes

---

### Gap: no seam proves the critical behaviour that a break from 1.0.0 carries a migration fragment

> Not proven by a test: review checks it until the gates exist

**Why:** The owner decided that review enforces the rule until the gates of library issue 290 exist; the api-diff check already fails a break after a release tag and names the fragment.

**Not chosen:**

- Build the gate in this change: The owner decided to release before the gates exist

---

### What carries the answer on the provider fallback?

> The catalog-acquisition spec and the Deprecated comment of providesFold; the walkthrough log row h2 gets an amendment

**Why:** The owner's answer names the spec and the comment; the walkthrough log amends rows in place (g1 has an amendment).

**Not chosen:**

- Only the code comment: The spec keeps a requirement that 1.0.0 makes false

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| What is the README section of the promise called? | Stability promise, in place of Beta promise | agent |
| Does the README name the Go module path of the next major? | Yes: github.com/open-platform-model/library/v2 | agent |
| What does references/ci-gates.md say about the route for a deliberate break after 1.0.0? | The route is still open and comes with the release-branch path, before the first breaking change on main | agent |
| Where does the issue of the gates show in the repo? | A full URL in migrations/README.md and in the migration-docs spec; the ADR amendment lines name it as library issue 290 | agent |
| How do the deltas change the migration-docs spec? | MODIFIED three requirements with their headers and scenario names kept, and two ADDED requirements: the rule from 1.0.0, and review that enforces it until the gates run | agent |

### What is the README section of the promise called?

> Stability promise, in place of Beta promise

**Why:** The section states what a caller can rely on from 1.0.0; the migration-docs scenario names the section and changes with it.

**Not chosen:**

- GA promise: GA is a word of the policy; a reader of the README looks for stability

---

### Does the README name the Go module path of the next major?

> Yes: github.com/open-platform-model/library/v2

**Why:** Go puts the major in the module path from v2 on, and ADR-015 says the path has no major suffix today, so a removal is a path change for every consumer.

**Not chosen:**

- No: only say a break is a new major: A Go embedder then does not see that a major moves the import path

---

### What does references/ci-gates.md say about the route for a deliberate break after 1.0.0?

> The route is still open and comes with the release-branch path, before the first breaking change on main

**Why:** The roadmap puts the release-branch path before the first breaking V2 merge; the api-diff check fails a break after the release tag until then.

**Not chosen:**

- Leave 'an open point for GA': GA is then the past, and the sentence reads as a forgotten task

---

### Where does the issue of the gates show in the repo?

> A full URL in migrations/README.md and in the migration-docs spec; the ADR amendment lines name it as library issue 290

**Why:** A short form owner/repo#n does not link in a Markdown file; the README of the folder is the one home of the rule.

**Not chosen:**

- Only in migrations/README.md: A reader of ADR-004 meets an amendment with no pointer to what is still to build

---

### How do the deltas change the migration-docs spec?

> MODIFIED three requirements with their headers and scenario names kept, and two ADDED requirements: the rule from 1.0.0, and review that enforces it until the gates run

**Why:** The rule before 1.0.0 stays true and keeps its requirements; the three that 1.0.0 makes false are rewritten in place. The rule from 1.0.0 and its interim enforcement are two requirements, because strict validation refuses one body over 500 characters and each states one behaviour.

**Not chosen:**

- RENAMED headers that drop pre-GA and GA-time: A rename changes the names that other requirements and the critical mark cite, and renamed scenarios fail strict validation
- REMOVED and ADDED for each requirement: Retires live requirements whose rule before 1.0.0 stays true as history

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | One slice: the config switch, the spec deltas and the true texts | agent |

### How is the change cut into slices?

> One slice: the config switch, the spec deltas and the true texts

**Why:** A change of one slice has no tracer bullet; the switch and its texts are true only together, so the release ships true texts.

**Not chosen:**

- Two slices: the config switch, then the texts: The texts alone would land a promise of 1.0.0 before the switch, or the switch a release with false texts; neither half is true alone
