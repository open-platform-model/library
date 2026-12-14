# render-parity Specification

## Purpose
The differential contract between the kernel's render path and pure-CUE unification of the same inputs: which inputs a parity case names, what it means for the two rendered values to agree, how a known divergence is recorded and retired, and the rule that a divergence is closed by removing kernel behaviour rather than by weakening the comparison.

## Requirements

### Requirement: Pure-CUE unification is the render oracle
The test suite SHALL include a differential parity harness that renders each parity case twice, once through `Kernel.Render` and once by plain CUE unification of the transformer's `#transform` with its declared inputs in a single CUE build, and SHALL treat the CUE result as the reference. When the two disagree the harness SHALL report the kernel as the defective side, naming the case, the (component, transformer) pair, and the first differing path.

#### Scenario: Agreement on a shipped transformer

- **WHEN** a case pairs a fixture component with a published `catalogs/opm` transformer
- **THEN** `Render`'s object for that pair and the oracle's `output` for the same pair compare equal, and the case passes

#### Scenario: Disagreement is attributed to the kernel

- **WHEN** `Render`'s value for a pair differs from the oracle's at any path
- **THEN** the failure message names the case, the pair, and the first differing path, and describes the difference as a kernel divergence from unification

### Requirement: Both renderers resolve identical inputs

Every parity case SHALL name its instance, component, and transformer by fixture, and the harness SHALL supply the same fixture bytes and the same dependency pins to both renderers. The instance and the platform SHALL enter the kernel side as source-carrying artifacts from the same on-disk packages the oracle build imports; the harness MUST NOT construct either kernel-side input by extracting and re-filling values from a separately compiled parent.

#### Scenario: Instance enters both sides by import

- **WHEN** a case is rendered
- **THEN** the kernel stages the instance and platform packages the oracle build imports, and both resolve `core` and the catalog from the same pinned versions

#### Scenario: Divergent inputs are refused

- **WHEN** a case would require the kernel side and the oracle side to construct an input differently
- **THEN** the case is not admitted to the table; the harness carries no per-case input-construction override

### Requirement: Known divergences are recorded and asserted to reproduce

A case MAY carry an expected divergence naming the kernel behaviour that causes it. A case with an expected divergence SHALL be asserted to diverge in the named way; the suite SHALL fail when such a case unexpectedly agrees, so that a change closing the divergence must also retire the entry. A case without an expected divergence SHALL be asserted to agree.

#### Scenario: Expected divergence reproduces

- **WHEN** a case expecting divergence because the kernel strips definition fields is rendered, and the kernel side fails or differs as named
- **THEN** the case passes and the divergence remains recorded

#### Scenario: Expected divergence stops reproducing

- **WHEN** a kernel change makes a case with an expected divergence agree with the oracle
- **THEN** the case fails with a message directing the author to remove the expected-divergence entry

### Requirement: Probe transformers expose definition and instance inputs

The parity fixtures SHALL include transformers that read `#component.#names` and `#moduleInstance` respectively, so that whether the kernel supplies those inputs is observable in rendered output. Each probe case SHALL pin the value the oracle renders for the probed input, and SHALL carry no expected divergence: the kernel supplies both inputs, and a case that stops agreeing fails the harness.

#### Scenario: Names probe under the oracle

- **WHEN** the names probe is unified with a component whose `#names.dns.fqdn` is computed
- **THEN** the oracle renders an object carrying that fqdn concretely

#### Scenario: Instance probe agrees

- **WHEN** the instance probe is rendered through the kernel and through the oracle
- **THEN** both render an object carrying the instance's name and namespace concretely, and the harness reports the case as agreeing

### Requirement: Matched pair sets agree

For each case the harness SHALL compare the set of (component, transformer) pairs `Render` reports against the pairs the oracle's predicate matching produced, and SHALL require them equal. No exemption exists: the always-unify rung is plain unification on both sides.

#### Scenario: Pair sets agree on the fixtures

- **WHEN** the shipped fixtures are matched on both sides
- **THEN** the two pair sets are equal

### Requirement: The harness changes no kernel behaviour

Adding the harness SHALL NOT alter any value the kernel renders, any error it returns, or any public symbol under `opm/`. The harness SHALL live in test code and test fixtures only.

#### Scenario: Existing suite unchanged

- **WHEN** the harness is added
- **THEN** every previously passing test passes with identical output and no `opm/` package gains or changes an exported identifier

### Requirement: Equality is structural and order-sensitive

Each case SHALL compare the whole rendered value (`structural`). Comparison SHALL be order-sensitive: two values whose fields or list elements appear in different orders SHALL compare unequal. The harness MUST NOT sort, canonicalise, or otherwise reorder either value before comparing. The `output-fields-only` mode is retired: with the context projected by core (enhancement 0019) there is no runtime-built projection to exclude, and the harness SHALL refuse a table entry that declares it.

#### Scenario: Reordered output fails

- **WHEN** the kernel emits the same fields as the oracle for a pair but in a different order
- **THEN** the case fails, naming the first path whose order differs

#### Scenario: Retired mode is refused

- **WHEN** a case declares the retired `output-fields-only` mode
- **THEN** the harness refuses the table entry: `structural` is the only admitted mode

### Requirement: The shipped catalog stays discriminated
The shipped parity group SHALL assert that the inventory (Requirement: The discrimination read lives in a test function of its own beside the render cases) reports no comparable transformer pair and reads discriminated (enhancement 0015 ("Comparable predicates within one catalog-fulfilled bucket are refused, not arbitrated"); core derives the report and imports no catalog, so this is the one place the published catalog is checked against it).

#### Scenario: The published catalog is discriminated

- **WHEN** the shipped group runs against the `catalogs/opm` build the parity platform fixture pins
- **THEN** the inventory read off the acquired platform has an empty `Comparable` and `Discriminated` true, and the group's render cases are unaffected by the read

#### Scenario: A comparable pair in a catalog release fails the harness

- **WHEN** the pinned catalog build carries two transformers whose match predicates are comparable over a contract the catalog itself fulfils
- **THEN** the shipped group fails, and the failure names both transformer FQNs and the shared contract FQNs from the inventory row

### Requirement: The harness is the standing tripwire against a Go-side transformation being reintroduced
The harness SHALL be the standing tripwire against any Go-side transformation of a component, instance or context value being reintroduced.

#### Scenario: The harness catches a reintroduced Go-side transformation

- **WHEN** a Go-side transformation of a component, instance or context value is reintroduced
- **THEN** the harness is the standing tripwire against it

### Requirement: The old render path was compared with Render on every parity case before it was removed
Before the old render path was removed, the harness SHALL have rendered every parity case through both `Compile` (against the subscription-shaped platform on the prior core pin) and `Render` (against a platform module importing the same published catalog bytes, enhancement 0019) and asserted the rendered values equal per case, order-sensitively, with any ordering-only difference recorded per case.

#### Scenario: Both renderers were compared per case before the removal

- **WHEN** the old render path is about to be removed
- **THEN** the harness SHALL have rendered every parity case through both `Compile` and `Render` and asserted the rendered values equal per case, order-sensitively, with any ordering-only difference recorded per case

### Requirement: The proof of the comparison lives in the archive and after deletion the harness compares Render against the oracle only
The proof (Requirement: The old render path was compared with Render on every parity case before it was removed) SHALL live in the archive as the record; after deletion the harness SHALL compare `Render` against the oracle only.

#### Scenario: Proof gated the deletion

- **WHEN** a reader inspects this change's archive
- **THEN** the old-versus-new comparison is recorded as having passed on every parity case at the commit that deleted the old path

### Requirement: The discrimination read lives in a test function of its own beside the render cases
The shipped parity group SHALL, in a test function of its own beside the one rendering its cases, read the contract inventory off the platform fixture that imports the published `catalogs/opm` build both renderers resolve. The read SHALL NOT live inside the render-case function: a catalog release that breaks discrimination has to fail by name under `-run`, and a render-case divergence and a discrimination break must never mask each other.

#### Scenario: The inventory is read in a test function of its own

- **WHEN** the shipped parity group runs
- **THEN** the contract inventory is read off the platform fixture in a test function of its own beside the one rendering its cases, and the read does not live inside the render-case function

### Requirement: The discrimination assertion is gated as the shipped group is
The assertion (Requirement: The shipped catalog stays discriminated) SHALL be gated exactly as the shipped group is: skipped under `-short` and when the public registry is unreachable, and forced by the same variable CI sets.

#### Scenario: The discrimination assertion is skipped where the shipped group is skipped

- **WHEN** the public registry is unreachable or the tests run under `-short`
- **THEN** the assertion is skipped exactly as the shipped group is

### Requirement: A catalog build that ships comparable transformers fails the harness naming both transformers and the shared contracts
A published catalog build that ships two transformers whose predicates are comparable over a shared catalog-fulfilled contract SHALL fail the harness with a message naming both transformer FQNs and the shared contracts, so the break is attributed to the catalog release, not to a platform that later embeds it.

#### Scenario: A catalog build with two comparable transformers is attributed to the catalog release

- **WHEN** a published catalog build ships two transformers whose predicates are comparable over a shared catalog-fulfilled contract
- **THEN** the harness fails with a message naming both transformer FQNs and the shared contracts, so the break is attributed to the catalog release, not to a platform that later embeds it

### Requirement: The shipped case table names each transformer by its catalog-relative name and the harness builds each id from the parity module's pin
The shipped case table SHALL name each transformer by its catalog-relative name only. The harness SHALL build every transformer id from the `opmodel.dev/catalogs/opm` version the parity module's own `cue.mod/module.cue` pins. That module is the one the oracle builds in. No case row, helper or assertion in the parity harness SHALL spell a `catalogs/opm` version as a literal.

#### Scenario: A catalog bump edits only module files

- **WHEN** the catalog pin moves to a newer published build in the parity module, its platform module, and the other test modules that pin the catalog, and no other file changes
- **THEN** the shipped group resolves the new build on both sides, and every row is compared against the new build's transformer ids

#### Scenario: A pin naming no shipped transformer

- **WHEN** the pinned build no longer ships a transformer that a case row names
- **THEN** the row-coverage check fails, naming the row that is not a pair the oracle matches, as it does today

### Requirement: The harness checks that the catalog build the oracle reports equals the pin
The harness SHALL also check, before comparing any case, that the catalog build the oracle reports equals that pin (Requirement: The shipped case table names each transformer by its catalog-relative name and the harness builds each id from the parity module's pin); when the two differ, the failure SHALL name both versions and SHALL NOT report the difference as a kernel divergence.

#### Scenario: The oracle reports another build than the pin

- **WHEN** the catalog build the oracle reports differs from the parity module's pin
- **THEN** the harness fails before comparing any case, with a message naming the build the oracle reports and the pinned version

### Requirement: The render on core 1 was compared with the render before the move
The render of the flow fixture (`testdata/modules/web_app` on `modules/opm_platform`, with a synthesized instance) SHALL have been compared between the kernel before the move (core 2.0.0-beta.4, catalog 4.8.0) and the kernel after it (core 1.2.0, a catalog built on core 1). The rendered objects SHALL be equal byte for byte. The comparison SHALL live in the archive of the change as the record, made on a trial of the move and again on the built branch.

#### Scenario: The record shows equal bytes on the built branch

- **WHEN** the record of the comparison in the change is read
- **THEN** it names the two kernels, the fixture and one sha256 for the rendered objects of both, for the trial and for the built branch
