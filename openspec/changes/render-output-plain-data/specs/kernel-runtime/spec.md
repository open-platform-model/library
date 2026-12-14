# Spec Delta

## ADDED Requirements

### Requirement: The docs state that render output holds no build

ADR-005 and the `opm/kernel` package documentation SHALL state that the kernel holds no built value between calls and that a `*kernel.Compiled` holds JSON bytes and no reference to its render's build. Neither SHALL state that a held `*Compiled` keeps a build alive.

#### Scenario: The docs state that render output holds no build

- **WHEN** a developer reads rule 2 of `adr/005-shares-nothing-renders.md` and the Goroutine safety section of the `opm/kernel` package documentation
- **THEN** both state that the kernel holds no built value between calls and that a `*Compiled` holds JSON bytes and no reference to its render's build
- **AND** neither states that a held `*Compiled` keeps its render's build alive

## MODIFIED Requirements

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
