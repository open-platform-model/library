# Decisions

The ledger tool printed this file from questions.yaml. Do not edit it: the next print writes it again.

## Least confident

### What does the kernel's message tell the user to change?

> The facts and one neutral action: use a release of that catalog built on the platform's core major

**Doubt:** The message names no release of the catalog to move to, so a user must still find the release that is built on the right core major.

### Which condition does the kernel test before it gives the pairing error?

> A matched pair fails the kernel's own concreteness check, its transformer is listed by an enabled registry entry, and the catalog module of that entry imports a core major that the platform module does not import

**Doubt:** On a wrong pairing, a value that the module really left out also meets the condition, so the first line of the error can point at the pairing when the module is at fault.

### When does the kernel read the load graph of the platform package?

> Only after a pair failed the concreteness check, from the package value of the platform that the caller passed

**Doubt:** The kernel reads the load graph of the platform value that the caller passed; the graph of the render build itself was not read, and a platform value with no load graph gets no mismatch error.

### Through which seams do the tests of the pairing error go?

> Kernel.Render with a copy of the repo's fixture catalog on core 2 served by the in-process test registry, one flow test on the published catalog 4.8.0, and the reader of the load graph on packages loaded from the test registry

**Doubt:** The tests of the render error pull core 2.0.0-beta.4 from the public registry, and the test with two catalogs needs an instance package that the test authors, which was run with a module file that the cue tool wrote, not one that a test wrote.

### What does the kernel do for a module whose dependency list holds no core at the kernel's major?

> When the load of the synthesized package fails with an import that no module provides, and the module's dependency list holds no core at the kernel's major, a second typed error replaces the confusing one and keeps the cause, as a slice of this change

**Doubt:** The check after the failed build was not run as code; the failure and its class were measured, the wrap was not.

## Changed in the build

### Does the kernel read the core major from what CUE resolved, in this change?

- **Before:** From what does the kernel learn the core major of the platform and of each catalog?: The load graph of the built platform package (the import paths of each module)
- **Now:** Yes, in this change: the kernel takes the module that each import of the load graph resolved to, and parses no import string
- **Decided by:** owner

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| When does the kernel give the plain error for a platform and a catalog on different core majors? | Only when a transformer of a catalog on another core major gives an output that is not concrete: the plain error replaces the confusing one | owner |
| What does the kernel's message tell the user to change? | The facts and one neutral action: use a release of that catalog built on the platform's core major | agent |

### When does the kernel give the plain error for a platform and a catalog on different core majors?

> Only when a transformer of a catalog on another core major gives an output that is not concrete: the plain error replaces the confusing one

**Why:** The owner's words, 2026-12-14, Plannotator Inbox, passed on by the starter: 'Only when a transformer of a catalog on another core major gives an output that is not concrete; the plain error replaces the confusing one and keeps the cause'

**Not chosen:**

- Before the render, for every wrong pairing: Refuses a module that renders today (measured: config maps); refuses every render if a later CUE release repairs the cause
- As b, and the platform also reports the pairing so that a frontend can warn before any render: One more exported accessor, and each frontend needs a change to show the warning

---

### What does the kernel's message tell the user to change?

> The facts and one neutral action: use a release of that catalog built on the platform's core major

**Why:** The question was not put to the owner; the starter said to take the recommendation as an agent choice. The kernel can keep the promise of one neutral action from what it knows

**Not chosen:**

- As a, and also the second way out: a tool built on the catalog's core major: Points the user to an older or a prerelease tool, which is rarely the wanted fix
- The facts only; each frontend words the action: The controller shows the kernel's message as it is, so its users get no action

---

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| A render that works is never refused for its core majors | public-contract | Both frontends render through this verb, and a refusal of a working render would stop deployments after an upgrade of the tool. | agent |
| CatalogCoreMismatchError carries the platform, the catalog and both core paths | public-contract | The type and its fields are exported API that the 1.0.0 release freezes. | agent |
| ModuleCoreMissingError carries the module, the missing core package and the cause | public-contract | The type and its fields are exported API that the 1.0.0 release freezes. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Through which seams do the tests of the pairing error go? | Kernel.Render with a copy of the repo's fixture catalog on core 2 served by the in-process test registry, one flow test on the published catalog 4.8.0, and the reader of the load graph on packages loaded from the test registry | agent |
| Through which seam do the tests of the missing-core error go? | Kernel.SynthesizeInstance with module fixtures of the in-process test registry and a kernel whose loader pins another core major | agent |
| Does the kernel read the core major from what CUE resolved, in this change? | Yes, in this change: the kernel takes the module that each import of the load graph resolved to, and parses no import string | owner |

### Through which seams do the tests of the pairing error go?

> Kernel.Render with a copy of the repo's fixture catalog on core 2 served by the in-process test registry, one flow test on the published catalog 4.8.0, and the reader of the load graph on packages loaded from the test registry

**Why:** The fixture path was run: the kernel reaches the concreteness check for a fixture catalog on core 2, and the cause does not depend on the CUE defect

**Not chosen:**

- Only the flow test on published catalogs: It needs the public registry, so it skips in a short run, and it stops failing when CUE repairs the cause
- Only unit tests on hand-built graphs: A hand-built graph cannot show that a CUE bump changed what the API returns

---

### Through which seam do the tests of the missing-core error go?

> Kernel.SynthesizeInstance with module fixtures of the in-process test registry and a kernel whose loader pins another core major

**Why:** The repo has a test of this refusal at this seam today, which the change rewrites

**Kept:** The seam is the same verb in both forms of the check: the test drives Kernel.SynthesizeInstance and reads the error that leaves it

**Not chosen:**

- A unit test of the check alone: It would not show that the error leaves the verb with the cause and its class

---

### Does the kernel read the core major from what CUE resolved, in this change?

> Yes, in this change: the kernel takes the module that each import of the load graph resolved to, and parses no import string

**Why:** The owner's words, 2026-12-16, at the result review, passed on by the starter: 'Yes, in this change: one more fix round, test first, then you see only that diff'

**Not chosen:**

- No: the kernel keeps reading the import strings as written: A catalog that writes opmodel.dev/core@v1:core under a platform that writes opmodel.dev/core@v1 gets a false mismatch, and a spelling with no major is not counted

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| Which error does the kernel return for the wrong pairing? | A new typed error in opm/errors with the platform, its core major, the catalog, its release and its core major as fields | agent |
| Which modules of the platform's load graph does the kernel compare with the platform's core major? | Only the catalog modules of enabled registry entries, by the core imports of all their packages | agent |
| Which condition does the kernel test before it gives the pairing error? | A matched pair fails the kernel's own concreteness check, its transformer is listed by an enabled registry entry, and the catalog module of that entry imports a core major that the platform module does not import | agent |
| What form does the pairing error take when several pairs fail? | One error for each catalog on another core major, which holds the transform errors of its pairs as its causes | agent |
| When does the kernel read the load graph of the platform package? | Only after a pair failed the concreteness check, from the package value of the platform that the caller passed | agent |
| What does the kernel do for a module whose dependency list holds no core at the kernel's major? | When the load of the synthesized package fails with an import that no module provides, and the module's dependency list holds no core at the kernel's major, a second typed error replaces the confusing one and keeps the cause, as a slice of this change | agent |

### Which error does the kernel return for the wrong pairing?

> A new typed error in opm/errors with the platform, its core major, the catalog, its release and its core major as fields

**Why:** It follows the error for a platform on an old core: additive exported API, a feat with no break, and both frontends print an unknown typed error as it is

**Not chosen:**

- The existing skew error: The skew error compares two versions of one path; here two paths of one module family differ, and the controller would show the reason SkewRefused
- A plain error with a sentinel: A frontend could not read the catalog and the majors without a text match, which both frontends forbid

---

### Which modules of the platform's load graph does the kernel compare with the platform's core major?

> Only the catalog modules of enabled registry entries, by the core imports of all their packages

**Why:** Only a registered, enabled catalog gives transformers that the platform types with its own core

**Not chosen:**

- Every module of the load graph: A disabled entry or a helper module on another major composes no transformer, so it would refuse a platform that renders

---

### Which condition does the kernel test before it gives the pairing error?

> A matched pair fails the kernel's own concreteness check, its transformer is listed by an enabled registry entry, and the catalog module of that entry imports a core major that the platform module does not import

**Why:** Each part is a fact that the kernel holds as data, and a right pairing can never meet the third part

**Not chosen:**

- As a, and also a pair whose output carries a CUE error: The owner's answer names an output that is not concrete; an output with a CUE error has a cause of its own that was never measured on a wrong pairing
- A match on the text of the CUE error: The text belongs to CUE and changes with it; both frontends forbid a text match

---

### What form does the pairing error take when several pairs fail?

> One error for each catalog on another core major, which holds the transform errors of its pairs as its causes

**Why:** The user reads the plain sentence once, each cause stays in the text and in the chain, and a search for a transform error still finds each pair

**Not chosen:**

- One error for each failed pair: The same sentence would repeat for each pair: five times for a module with five workloads

---

### When does the kernel read the load graph of the platform package?

> Only after a pair failed the concreteness check, from the package value of the platform that the caller passed

**Why:** A render that works pays nothing, and the change adds no exported symbol outside opm/errors

**Kept:** The read still happens only after a pair failed the concreteness check, from the platform value the caller passed; only the field it reads changed

**Not chosen:**

- At the construction of the platform, as a recorded fact with an accessor: It adds exported API and work to every platform build; the owner did not choose the report on the platform

---

### What does the kernel do for a module whose dependency list holds no core at the kernel's major?

> When the load of the synthesized package fails with an import that no module provides, and the module's dependency list holds no core at the kernel's major, a second typed error replaces the confusing one and keeps the cause, as a slice of this change

**Why:** It follows the owner's answer for the pairing error: nothing that builds is refused, and the cause stays in the error with its class

**Not chosen:**

- The check on the dependency list runs before the build: The error would lose the classified cause that the loader gives today, and a check before a build can refuse where the owner chose to refuse nothing that works
- The same error as the wrong pairing: Another verb, another cause and another fix: the module's dependency list, and no platform or catalog takes part
- Nothing in this change: The user keeps 'cannot find module providing package', which is the same confusion from the same move to core 1

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How does the repo notice that a CUE release changed what the load graph API returns? | A test of the reader loads a platform package from the test registry and fails with a message that names the CUE version when the graph is missing or holds other strings | agent |

### How does the repo notice that a CUE release changed what the load graph API returns?

> A test of the reader loads a platform package from the test registry and fails with a message that names the CUE version when the graph is missing or holds other strings

**Why:** The API was measured on CUE 0.17.1 only, and a silent change would turn the pairing error off without any failing test

**Kept:** The test still loads a platform package and fails with the CUE version when the graph is missing or gives another form; it now checks the resolved core module

**Not chosen:**

- No test; the flow test shows it: The flow test skips without the public registry, and it would fail with a message about a render, not about the API
