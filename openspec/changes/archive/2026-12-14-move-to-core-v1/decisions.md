# Decisions

The ledger tool printed this file from questions.yaml. Do not edit it: the next print writes it again.

## Least confident

### What does the kernel do with a module, a catalog or a platform that stays on core 2?

> No new check in this change: the kernel builds on its own core major and reads no core major of its inputs; the measured results go into the breaking note and the docs, and a plain refusal is a follow-up

**Doubt:** Until the follow-up, a user who renders with a catalog on core 2 gets CUE's error that an output is not concrete, which does not name the cause.

### What happens to the tests that rest on an old core 2 release?

> Each test keeps what it protects where a core 1 literal or a hand-built value can carry it; a test that only a real older release can carry is removed with its reason, and its requirement changes

**Doubt:** The removed render test was the only proof through a real build that a platform without the collision report renders unchanged, so the code that tolerates it stays with no render test.

### Test seam of the record of the move: how is the equality with the render before the move proven?

> Not proven by a lasting test: one comparison of the flow fixture, kept in the change as the record and made again on the built branch

**Doubt:** The comparison covers one fixture with five objects, so a transformer that the fixture does not use could render differently on core 1 and the record would not show it.

### How do the 31 module files move that cue cannot resolve or that the task keeps as text (the testdata root and the 30 trees under testdata/render)?

> The repo's cascade task learns to cross: a tree that names core only at another major gets the key and the version of the task's core key, as text, in the step that already keeps these trees

**Doubt:** The crossing code runs once for each move across a core major, so a fault in it can stay unseen between two moves, with one suite scenario as its only guard.

### How is the change cut into slices?

> Four slices: the kernel builds on core 1 (the tracer: constants, cascade key and crossing, fixtures, every test that the move makes false, the record made again); new scenarios of the cascade suite for the crossing (tests only); the docs; the released catalog pin and the org workflow pin

**Doubt:** The first slice is large, because the default, about 90 fixture files and their tests are true only together, so a review of it rests on the tests more than on reading.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| How does the catalog on core 1 get released, and which catalog does this change pin? | Minor 4.9.0 on the same path, cut only when library's move is built and green on the dev build | owner |
| Does library move its kernel to core 1.2.0 as a breaking change with a note for consumers, and take the catalog on core 1 and end the hold of the catalog pin in the same change? | One breaking change: the kernel, the catalog pin and the end of the hold together | owner |
| Which core releases does the kernel name after the move, in its constants and in its errors? | One line: the kernel knows core major 1, and every release that it names is 1.2.0, the first core 1 release that holds today's schema | agent |
| What does the kernel do with a module, a catalog or a platform that stays on core 2? | No new check in this change: the kernel builds on its own core major and reads no core major of its inputs; the measured results go into the breaking note and the docs, and a plain refusal is a follow-up | agent |
| What happens to the tests that rest on an old core 2 release? | Each test keeps what it protects where a core 1 literal or a hand-built value can carry it; a test that only a real older release can carry is removed with its reason, and its requirement changes | agent |
| What does this change leave out? | The render output as plain data, the moves of the cli and the controller, any change to core or the catalog, the removal of the deprecated provider fallback and of the code that tolerates a missing collision report, and the open pull requests of the release bot and of Dependabot | agent |

### How does the catalog on core 1 get released, and which catalog does this change pin?

> Minor 4.9.0 on the same path, cut only when library's move is built and green on the dev build

**Why:** Minor 4.9.0, cut only when library's move is built and green on the dev build

**Not chosen:**

- Major 5.0.0 on the path opmodel.dev/catalogs/opm at major 5: Every import of the catalog and the catalog key of each cascade change
- A core 1.2.1 first that loosens the output field, then 4.9.0: A new core release and a new round of checks before any tool moves

---

### Does library move its kernel to core 1.2.0 as a breaking change with a note for consumers, and take the catalog on core 1 and end the hold of the catalog pin in the same change?

> One breaking change: the kernel, the catalog pin and the end of the hold together

**Why:** The approved road of the V1 release: the tools release 1.0.0 on core 1.2.0, library moves with a breaking change and a note that says what a consumer must change, and each tool moves its kernel and its catalog pin in one change.

**Not chosen:**

- Two changes: the kernel first, the catalog pin later: Between the two, every render test with the catalog fails

---

### Which core releases does the kernel name after the move, in its constants and in its errors?

> One line: the kernel knows core major 1, and every release that it names is 1.2.0, the first core 1 release that holds today's schema

**Why:** On core major 1 every field that the kernel reads appears in 1.2.0, so one release name is true for all of them, and the advice in the floor error (pin core 1.2.0 or later) is what a user must do.

**Not chosen:**

- Keep the names of the core 2 prereleases where a field first appeared: The floor error would tell a user to pin a core 2 prerelease, which the kernel on core 1 cannot use, and every catalog on core 1 would take the deprecated fallback because 1.2.0 sorts below 2.0.0-beta.3
- A table with both majors: No consumer needs it: the V1 road moves every tool and fleet to core 1

---

### What does the kernel do with a module, a catalog or a platform that stays on core 2?

> No new check in this change: the kernel builds on its own core major and reads no core major of its inputs; the measured results go into the breaking note and the docs, and a plain refusal is a follow-up

**Why:** Measured: a module whose imports stay on core 2 renders with the same bytes when the catalog is on core 1; a catalog on core 2 fails at render with CUE's error from the transformer; a module with no core 1 in its dependency list fails when the kernel makes the instance, with an error that names the package opmodel.dev/core at major 1. A precise refusal needs a design of its own.

**Not chosen:**

- A new refusal in this change that names the core major of the catalog or the module: A new refusal is a public contract of its own; a check by core major alone would also refuse the module on core 2 that renders today, and Render does not read the core major of a catalog yet

---

### What happens to the tests that rest on an old core 2 release?

> Each test keeps what it protects where a core 1 literal or a hand-built value can carry it; a test that only a real older release can carry is removed with its reason, and its requirement changes

**Why:** Core 1.1.0 holds the schema of the old v1 generation and builds none of today's fixtures (measured), so no core 1 release is an older core. The floor tests pass with a hand-built platform value (measured).

**Not chosen:**

- Keep them as cases across majors, with fixtures on old core 2 prereleases: A platform on core 2 with catalogs on core 1 is the mix that fails, and main would pin core 2 prereleases again, against the V1 road
- Remove also the code paths that only an older core reaches: It changes the render glue and the provider fallback, which this move does not need

---

### What does this change leave out?

> The render output as plain data, the moves of the cli and the controller, any change to core or the catalog, the removal of the deprecated provider fallback and of the code that tolerates a missing collision report, and the open pull requests of the release bot and of Dependabot

**Why:** The brief lists the first three as other changes of the V1 road. The fallback and the tolerant code are not needed for the move, and the open pull requests belong to their own flow.

---

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| The render on core 1 was compared with the render before the move | public-contract | A consumer that moves to this release must get the same Kubernetes objects for the same module. | agent |
| A module needs the core major of the kernel in its dependency list | public-contract | Module authors and the fleets rely on which modules the kernel accepts after the move. | agent |
| DefaultSchemaModule names an exact release of core major 1 | public-contract | The cli, the controller and every embedder build their platforms and instances on the core release that this constant names. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Which parts does the change have? | Six parts: the schema default and its constants; the render on core 1 with its fixtures; the provider set of a catalog; the cascade task; the docs and the hand-run pin task; the record of the move | agent |
| Test seam of the schema default and its constants: where do its tests go? | The exported constants and functions of opm/schema and of the platform module helper, and Kernel.SynthesizeInstance, in the Go tests | agent |
| Test seam of the render on core 1: where do its tests go? | Kernel.Render and Platform.Contracts over the fixture trees, with the in-process registry for the fixtures, the parity harness and the flow test against the real catalog | agent |
| Test seam of the provider set of a catalog: where do its tests go? | Catalog.Provides over catalogs from a directory and over values with a committed module file | agent |
| Test seam of the cascade task: where do its tests go? | The command task -x deps:cascade and the pin report .tasks/cascade/pins.sh, run by the repo's cascade suite against the stub resolver | agent |
| Test seam of the docs and the hand-run pin task: where do their tests go? | Not proven by a test: the docs bundle check and the citation check run, and verify reads the docs list; the hand-run pin task runs once in the last slice | agent |
| Test seam of the record of the move: how is the equality with the render before the move proven? | Not proven by a lasting test: one comparison of the flow fixture, kept in the change as the record and made again on the built branch | agent |
| Gap: no seam proves that a module whose imports stay on core 2 renders. How is the gap closed? | With the words that it is not proven by a test: the prototype measured it once, and the kernel promises it nowhere | agent |

### Which parts does the change have?

> Six parts: the schema default and its constants; the render on core 1 with its fixtures; the provider set of a catalog; the cascade task; the docs and the hand-run pin task; the record of the move

**Why:** Each part has its own interface: the constants of opm/schema, Kernel.Render, Catalog.Provides, the cascade command, the files a reader opens, and one comparison that is made once.

---

### Test seam of the schema default and its constants: where do its tests go?

> The exported constants and functions of opm/schema and of the platform module helper, and Kernel.SynthesizeInstance, in the Go tests

**Why:** The repo tests these values at the public Go surface only. They catch the core major and the shape of the default, the agreement of the core path with the default, and the error for a module that lacks the kernel's core major. They miss nothing that a consumer sees. The core schema comes from the real registry through the shared module cache.

---

### Test seam of the render on core 1: where do its tests go?

> Kernel.Render and Platform.Contracts over the fixture trees, with the in-process registry for the fixtures, the parity harness and the flow test against the real catalog

**Why:** The repo tests the render at this seam only. The tests catch a render that fails or changes on core 1, the floor refusal and the contract reports. They miss the equality with the render before the move and a module whose imports stay on core 2. Core and the catalog come from the real registry; the fixture modules come from the in-process registry.

---

### Test seam of the provider set of a catalog: where do its tests go?

> Catalog.Provides over catalogs from a directory and over values with a committed module file

**Why:** It is the one public entry of the provider set. The tests catch the wrong path for a catalog on core 1 and for a catalog whose only core pin is on another major. They miss a real catalog on an older core 1 release, which does not exist. Core comes from the real registry.

---

### Test seam of the cascade task: where do its tests go?

> The command task -x deps:cascade and the pin report .tasks/cascade/pins.sh, run by the repo's cascade suite against the stub resolver

**Why:** The suite catches a tree that does not cross to the core key, a frozen tree that moves, and a pin report under the wrong key. It misses the checksum check of the org workflow repo, which runs there, and a live bot run. The resolver is the suite's stub; the full set uses the real registry.

**Not chosen:**

- The shell functions of lib.sh, called one by one: The org workflow repo and the bot see only the command and the report, and the suite already runs the command in throwaway copies

---

### Test seam of the docs and the hand-run pin task: where do their tests go?

> Not proven by a test: the docs bundle check and the citation check run, and verify reads the docs list; the hand-run pin task runs once in the last slice

**Why:** The repo has no test for prose and none for the task cue:deps:update. The bundle check catches a broken docs build only. The hand-run task cannot run while the catalog pin is a dev build, because it would raise the pin to 4.8.0.

---

### Test seam of the record of the move: how is the equality with the render before the move proven?

> Not proven by a lasting test: one comparison of the flow fixture, kept in the change as the record and made again on the built branch

**Why:** The repo did the same when the old render path was removed: the comparison lives in the archive as the record. The parity harness keeps the kernel equal to the pure CUE oracle on every shipped case after the move.

**Not chosen:**

- A golden file of the rendered objects: A golden file would pin the bytes of the catalog's output, so each catalog release would break it, and it would not compare two kernels

---

### Gap: no seam proves that a module whose imports stay on core 2 renders. How is the gap closed?

> With the words that it is not proven by a test: the prototype measured it once, and the kernel promises it nowhere

**Why:** The requirement on the kernel's core major says what the kernel checks and what it does not read; the render of a module on core 2 follows from that and from CUE, and the fleets stage exercises it.

**Not chosen:**

- A lasting test with a module fixture on core 2: The test would resolve a core 2 beta from the registry on main, and the V1 road ends with no pin of a core 2 beta on any main

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| How does the repo keep the core path constant and the default schema module on one core major? | A test compares the major of the core path constant with the major of the default schema module | agent |
| How do the 31 module files move that cue cannot resolve or that the task keeps as text (the testdata root and the 30 trees under testdata/render)? | The repo's cascade task learns to cross: a tree that names core only at another major gets the key and the version of the task's core key, as text, in the step that already keeps these trees | agent |
| In which order do the pins move in the build, and with which commands? | First the cascade task with the hold file still in place, which crosses the 31 text files and leaves the catalog at 4.8.0; then cue mod get and cue mod tidy in the four modules that pin the catalog, with core v1.2.0 and the dev build; in the last slice the hold file goes and the cascade task itself moves the catalog pin to the release | agent |
| Which values does the last slice need from outside, and what does it do without them? | Two values from the parent session: the released catalog version and the commit of the org workflow repo that holds the partner change; without both it stops | agent |
| What does the frozen-pins file hold after the change? | One entry for each test file that still holds a core or catalog literal on purpose, with the key that the file names after the change; the entries of the files that lose their old core 2 literal go | agent |
| Which docs change? | The live docs that name core at major 2 as the kernel's schema or an old core 2 release as the origin of a field: the godoc, the repo guide, the readme, the glossary, the constitution, the getting-started page, two site pages on diagnostics and two references; decision records and the changelog stay as history | agent |
| Which commit type and version does the change take? | feat with the breaking mark and the scope schema; it releases as the next beta: 1.0.0-beta.11 when the open release pull request is still open at the merge, else 1.0.0-beta.12 | agent |

### How does the repo keep the core path constant and the default schema module on one core major?

> A test compares the major of the core path constant with the major of the default schema module

**Why:** A search for the module path does not find the core path constant, because it is built from two parts; the trial move of the parent session missed it at first. One test makes a later move fail loudly.

**Not chosen:**

- Derive the core path from the default schema module at run time: The core path lives in an internal package that the schema package imports, so the derivation would turn the import around for one value

---

### How do the 31 module files move that cue cannot resolve or that the task keeps as text (the testdata root and the 30 trees under testdata/render)?

> The repo's cascade task learns to cross: a tree that names core only at another major gets the key and the version of the task's core key, as text, in the step that already keeps these trees

**Why:** The task already writes the version of these trees as text, by the repo's own design, because their other deps exist only in memory at test time. Measured: its text move equals the result of cue mod get and cue mod tidy byte for byte on the four files that cue can resolve. The V2 road crosses a core major again, so the code has a second use.

**Not chosen:**

- A helper serves the in-memory fixtures on a local port so that cue mod get and cue mod tidy can run in each tree: A new tool and a local registry for a move that happens once per core major
- A hand rename of the key, under the repo rule that a move across a major is a hand-made pull request: The workspace rule forbids a hand edit of a pin, and the stricter rule wins

---

### In which order do the pins move in the build, and with which commands?

> First the cascade task with the hold file still in place, which crosses the 31 text files and leaves the catalog at 4.8.0; then cue mod get and cue mod tidy in the four modules that pin the catalog, with core v1.2.0 and the dev build; in the last slice the hold file goes and the cascade task itself moves the catalog pin to the release

**Why:** Measured in the scratch copy: in this order the task exits 0, moves 31 files and names no module for cue; no pin is edited by hand at any step.

**Not chosen:**

- Run the cascade task after the dev build is pinned: The task would raise the dev build to 4.8.0, the newest release, which is on core 2 (the dev build sorts below 4.8.0)

---

### Which values does the last slice need from outside, and what does it do without them?

> Two values from the parent session: the released catalog version and the commit of the org workflow repo that holds the partner change; without both it stops

**Why:** The release pull request of library refuses a dev pin, and the org workflow repo refuses a receiver whose cascade files differ from the table of the commit that it pins. Both values exist only after this plan: the catalog release waits for a green build of this change, and the partner change is not written yet.

---

### What does the frozen-pins file hold after the change?

> One entry for each test file that still holds a core or catalog literal on purpose, with the key that the file names after the change; the entries of the files that lose their old core 2 literal go

**Why:** The file must list what is true: the floor, collision and provider tests no longer pin an old core 2 release, and the synthetic literals move to core 1.

---

### Which docs change?

> The live docs that name core at major 2 as the kernel's schema or an old core 2 release as the origin of a field: the godoc, the repo guide, the readme, the glossary, the constitution, the getting-started page, two site pages on diagnostics and two references; decision records and the changelog stay as history

**Why:** A decision record and a changelog say what was true when they were written.

---

### Which commit type and version does the change take?

> feat with the breaking mark and the scope schema; it releases as the next beta: 1.0.0-beta.11 when the open release pull request is still open at the merge, else 1.0.0-beta.12

**Why:** The repo's rule for the beta line: a break lands as a feat with the breaking mark, moves the beta counter and never the module path. The footer goes in the notes of the pull request body and is passed as the squash message at the merge.

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | Four slices: the kernel builds on core 1 (the tracer: constants, cascade key and crossing, fixtures, every test that the move makes false, the record made again); new scenarios of the cascade suite for the crossing (tests only); the docs; the released catalog pin and the org workflow pin | agent |

### How is the change cut into slices?

> Four slices: the kernel builds on core 1 (the tracer: constants, cascade key and crossing, fixtures, every test that the move makes false, the record made again); new scenarios of the cascade suite for the crossing (tests only); the docs; the released catalog pin and the org workflow pin

**Why:** The first slice is the least that renders on core 1 with green tests. The last slice waits for two values from outside.

**Not chosen:**

- Smaller slices: constants, then fixtures, then tests: No such slice ends green: the default, the fixtures and their tests are true only together
