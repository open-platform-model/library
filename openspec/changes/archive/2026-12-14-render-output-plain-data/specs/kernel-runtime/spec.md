# Spec Delta

## ADDED Requirements

### Requirement: The docs state that render output holds no build

ADR-005 and the `opm/kernel` package documentation SHALL state that the kernel holds no built value between calls and that a `*kernel.Compiled` holds JSON bytes and no reference to its render's build. Neither SHALL state that a held `*Compiled` keeps a build alive.

#### Scenario: The docs state that render output holds no build

- **WHEN** a developer reads rule 2 of `adr/005-shares-nothing-renders.md` and the Goroutine safety section of the `opm/kernel` package documentation
- **THEN** both state that the kernel holds no built value between calls and that a `*Compiled` holds JSON bytes and no reference to its render's build
- **AND** neither states that a held `*Compiled` keeps its render's build alive

## MODIFIED Requirements

### Requirement: Each runtime contract has one home
Each runtime contract of the library SHALL be stated in the doc comment of the package, type or function that owns it; the rationale behind a contract SHALL live in an ADR under `adr/`, and its testable obligations in a requirement under `openspec/specs/`. `README.md`, `AGENTS.md` and `docs/getting-started.md` SHALL link to a contract's home instead of restating it, and MAY keep a short orientation sentence that names the home. Source: ADR-013, decision c4.

#### Scenario: The render contract is stated once

- **WHEN** a developer looks for the render gate's cause order outside `opm/`
- **THEN** `README.md`, `AGENTS.md` and `docs/getting-started.md` link to the `opm/kernel` package doc or the `RenderError` doc for it, and none lists the order itself

#### Scenario: The env-override rule is stated in its homes

- **WHEN** a developer searches the non-test Go code under `opm/` for `os.Setenv`
- **THEN** the hits are the `opm/internal/cueenv` package doc and the `OCILoader` type doc; the acquire verbs link `[WithRegistry]` or the `opm/kernel` package doc, and the loader options link `[cueenv.Override]`, instead

#### Scenario: Published doc comments carry no ADR pointer

- **WHEN** a developer searches the doc comments of the exported packages under `opm/` for `ADR-`
- **THEN** none is found; ADR pointers appear only in non-doc comments

#### Scenario: No session-local citation

- **WHEN** a developer runs `git grep -nE '\bSD[0-9]+\b|[Ss]upervisor' -- . ':!openspec/changes'`
- **THEN** it prints nothing; each rule cites a source a reader can open

#### Scenario: A walkthrough decision resolves through ADR-013

- **WHEN** a developer collects every id cited as `ADR-013, decision <id>` or `ADR-013, decisions <id> and <id>` in the committed files outside `openspec/changes/`
- **THEN** `adr/013-kernel-plan-walkthrough-decisions.md` names `references/walkthrough-decisions.md` as the log of those decisions, each id has exactly one row in that log, and that row has a non-empty Landed cell

#### Scenario: No walkthrough id without ADR-013

- **WHEN** a developer runs `git grep -nE "[Oo]wner('s)? (walkthrough )?([Dd]ecisions?|[Tt]asks?|[Ii]tems?) [a-j][1-5]\b|walkthrough ([Dd]ecisions?|[Tt]asks?|[Ii]tems?) [a-j][1-5]\b|(walkthrough|checklist) items? [a-j][1-5]\b|(beta\.1|kernel[ -]plan) walkthrough|owner decision 2026-10-0[23]|[Oo]wner('s)?,? [a-j][1-5]\b|(walkthrough|kernel[ -]plan),? \(?[a-j][1-5]\b" -- . ':!openspec/changes' ':!adr/013-*' ':!references/walkthrough-decisions.md'` and `git grep -nE "\b([Dd]ecisions?|[Tt]asks?|[Ii]tems?) [a-j][1-5]\b" -- . ':!openspec/changes' ':!adr/013-*' ':!references/walkthrough-decisions.md' | sed -E 's/ADR-013, decisions? [a-j][1-5]((, | and )[a-j][1-5])*//g' | grep -E "\b([Dd]ecisions?|[Tt]asks?|[Ii]tems?) [a-j][1-5]\b"`
- **THEN** both print nothing

### Requirement: A returned value keeps its operation's context alive as long as the caller holds it

The operation and its `cue.Context` are those of requirement "Goroutine Safety Contract". An artifact's `Package` that an operation returns SHALL keep that context alive for as long as the caller holds it, and no longer: the context's lifetime is bounded by its holder (ADR-007). The result of `Render` holds no CUE value and SHALL keep no context alive.

#### Scenario: A held value keeps its context alive

- **WHEN** a caller holds an artifact's `Package`
- **THEN** the value keeps the context of its operation alive for as long as the caller holds it, and no longer

### Requirement: Kernel.Render shares nothing between renders

`Kernel.Render` SHALL share nothing between renders: each render is its own CUE build in a fresh `cue.Context` whose references the kernel drops when `Render` returns, and no built value is retained by the kernel. A `*kernel.Compiled` holds JSON bytes and no reference to its render's build, so the build can be collected when `Render` returns.

#### Scenario: A render shares nothing with another render

- **WHEN** a caller invokes `Render` twice on one Kernel
- **THEN** each render is its own CUE build in a fresh `cue.Context` whose references the kernel drops when `Render` returns, and no built value is retained by the kernel

### Requirement: The kernel retains no built value between calls

The kernel SHALL retain no built value between calls. A `*kernel.Compiled` that `Render` returns holds JSON bytes and no `cue.Value`, so a caller that holds one keeps no build alive. For an acquired artifact, retention is bounded by what the caller holds: its `Package` keeps its build alive until the caller releases it (ADR-007).

#### Scenario: The kernel retains no built value

- **WHEN** a caller renders and holds the returned `*kernel.Compiled`
- **THEN** the kernel retains no built value between calls, and the held `*kernel.Compiled` keeps no build alive

### Requirement: ADR-005 records that Render output moves to bytes before GA

ADR-005 SHALL record that Render output moved from `cue.Value` to bytes before GA, and SHALL name the change that made the move. The deadline of the move was enhancement 0021 ("A beta line reaches GA only when its exit criteria hold").

#### Scenario: The move to bytes is recorded

- **WHEN** a developer reads the Status of `adr/005-shares-nothing-renders.md`
- **THEN** it states that Render output is JSON bytes and no longer a `cue.Value`, and names the change that made the move

## REMOVED Requirements

### Requirement: ADR-005 and the package documentation state the holder-bounded rule

**Reason**: A `*kernel.Compiled` holds no CUE value, so the rule that this requirement asked the docs to state is no longer true for render output.

**Migration**: The requirement "The docs state that render output holds no build" says what the docs state now. The rule for an artifact's `Package` stays in "A returned value keeps its operation's context alive as long as the caller holds it".
