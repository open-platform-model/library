## ADDED Requirements

### Requirement: A text-pinned tree on another core major crosses to the core key
A text-pinned module file (requirement "The text-pinned test trees take the core version DefaultSchemaModule names") that holds no `"opmodel.dev/core@v1"` block and holds a block of `opmodel.dev/core` at another major SHALL cross: the key of that block SHALL become `"opmodel.dev/core@v1"` and its `v:` the loader value, and no other byte of the file SHALL change. A file that `.cascade-frozen` lists for the key that it holds SHALL be left byte-unchanged.

#### Scenario: A tree on another core major crosses to the core key

- **WHEN** one render tree holds the block `"opmodel.dev/core@v2"` and no block `"opmodel.dev/core@v1"`, and the task runs
- **THEN** that tree holds the block `"opmodel.dev/core@v1"` with the loader value, it holds no block of another core major, every other dependency of the file is unchanged, and the task exits 0

#### Scenario: A frozen tree does not cross

- **WHEN** `.cascade-frozen` lists the module file of a render tree for the core key that the file holds, and that key is on another major
- **THEN** the file is byte-unchanged after the run

## MODIFIED Requirements

### Requirement: The docs examples follow the loader's core
In a run that moves `DefaultSchemaModule`, the task SHALL rewrite the version in every `Module: "opmodel.dev/core@<v>"` literal in `docs/getting-started.md` and `AGENTS.md` whose `<v>` is a full release of the loader's major (`vMAJOR.MINOR.PATCH` with an optional prerelease, and nothing between the version and the closing quote) to the new loader value. Source: workspace `RELEASING.md`, sections "What each repo's task moves" and "Title from diff class".

#### Scenario: Core moves and the examples follow

- **WHEN** `DefaultSchemaModule` and both examples name `v1.2.0`, and the resolver returns `v1.3.0`
- **THEN** both examples name `opmodel.dev/core@v1.3.0`, no other line in either file changed, and no warning names either file

#### Scenario: A lagging example catches up on the next core move

- **WHEN** `DefaultSchemaModule` names `v1.2.0`, the example in `docs/getting-started.md` names `v1.1.0`, and the resolver returns `v1.3.0`
- **THEN** the example in `docs/getting-started.md` names `opmodel.dev/core@v1.3.0`

#### Scenario: No core move, no docs edit

- **WHEN** the resolver keeps core where it is and the example in `docs/getting-started.md` names an older `v1` release
- **THEN** the task exits 3, the file is unchanged, and the warnings name it

#### Scenario: Another major is left alone

- **WHEN** core moves within `v1` and `AGENTS.md` names `opmodel.dev/core@v2.0.0-beta.4`
- **THEN** that literal is unchanged and the warnings name `AGENTS.md`

#### Scenario: A release named in prose is left alone

- **WHEN** core moves within `v1` and a prose line in `AGENTS.md`, outside any `Module: "…"` literal, names an older `v1` release
- **THEN** that line is unchanged and the warnings name `AGENTS.md`

### Requirement: The core pin moves to the newest published release the resolver returns
The task SHALL move the core pin `DefaultSchemaModule` in `opm/schema/loader.go` to the newest published `opmodel.dev/core@v1` release the resolver returns. It SHALL edit only that string literal. It SHALL NOT edit any other Go file. Source: owner selection 9 ("Bot proposes, glue review", label `need-human-review`); workspace `RELEASING.md`, section "Labels".

#### Scenario: A newer core is published

- **WHEN** `DefaultSchemaModule` names `v1.2.0` and the resolver returns `v1.3.0`
- **THEN** the loader names `opmodel.dev/core@v1.3.0`, no other Go file changed, and the body's `cascade-labels` marker lists `need-human-review`

### Requirement: The core pin never moves backwards or across a major, stops at a hold and counts prereleases while it is a prerelease
The task SHALL move the core pin `DefaultSchemaModule` in `opm/schema/loader.go` to the newest published `opmodel.dev/core@v1` release the resolver returns. Prereleases SHALL count while the current pin is a prerelease. The pin SHALL NOT move backwards, SHALL NOT cross a major, and SHALL stop at an in-date `.cascade-hold` `max`. Source: owner selection 9 ("Bot proposes, glue review", label `need-human-review`); workspace `RELEASING.md`, section "Labels".

#### Scenario: The resolver keeps core where it is

- **WHEN** the resolver answers exit 3 for `opmodel.dev/core@v1`, as it does when an in-date `.cascade-hold` caps core at the current value
- **THEN** the loader is unchanged

#### Scenario: The resolver warns of a new core major

- **WHEN** the resolver answers exit 3 for `opmodel.dev/core@v1` and emits a warning naming a new major
- **THEN** the loader stays on `opmodel.dev/core@v1` and the warning reaches the cascade warnings file under the key `opmodel.dev/core@v1`

### Requirement: A frozen loader keeps the core pin and every later step uses that core
The task SHALL move the core pin `DefaultSchemaModule` in `opm/schema/loader.go` to the newest published `opmodel.dev/core@v1` release the resolver returns. When `.cascade-frozen` lists `opm/schema/loader.go` for `opmodel.dev/core@v1`, the pin SHALL stay, and every later step, the catalog check included, SHALL use that unchanged core. Source: owner selection 9 ("Bot proposes, glue review", label `need-human-review`); workspace `RELEASING.md`, section "Labels".

#### Scenario: A frozen loader holds back the catalog

- **WHEN** `.cascade-frozen` lists `opm/schema/loader.go` for `opmodel.dev/core@v1`, a newer core is published, and the newest catalog pins that newer core
- **THEN** the loader and every catalog pin are unchanged, the task exits 3, and the warnings file says the loader is frozen and that core must advance first

### Requirement: A core move records a warning that names it and need-human-review
The task SHALL move the core pin `DefaultSchemaModule` in `opm/schema/loader.go` to the newest published `opmodel.dev/core@v1` release the resolver returns. When it moves, the task SHALL record a warning that names the move and `need-human-review`. Source: owner selection 9 ("Bot proposes, glue review", label `need-human-review`); workspace `RELEASING.md`, section "Labels".

#### Scenario: A core move is recorded in a warning

- **WHEN** the core pin moves
- **THEN** the task records a warning that names the move and `need-human-review`

### Requirement: The text-pinned test trees take the core version DefaultSchemaModule names
The task SHALL set the core `v:` of `testdata/cue.mod/module.cue` and of every `testdata/render/**/cue.mod/module.cue` that a walk of `testdata/render` finds to the version `DefaultSchemaModule` names after the core step. In a file that already holds the `"opmodel.dev/core@v1"` block, it SHALL rewrite only the `v:` inside that block. A file that `.cascade-frozen` lists for `opmodel.dev/core@v1` SHALL be left byte-unchanged.

#### Scenario: Every render tree follows

- **WHEN** core moves and a render tree is added under `testdata/render` that no list names
- **THEN** that tree's core pin equals the new loader value after the run, and `TestDefaultCoreVersion_IsTheDefaultSchemaRelease` passes

#### Scenario: A lagging tree catches up

- **WHEN** core does not move but one render tree pins an older core than the loader
- **THEN** that tree is re-pinned to the loader value and the task exits 0

### Requirement: A frozen key is left out of the get and the task exits 1 if tidy changed it
For each module in scope, the task SHALL run one `cue mod get` that names core at the loader value and the catalog at the exact target, followed by one `cue mod tidy`. A key that `.cascade-frozen` lists for a module's `cue.mod/module.cue` SHALL be left out of the get, and the task SHALL exit 1 if tidy changed it anyway. The target and the modules in scope are those of requirement "A module is in scope when its core differs from the loader value or its catalog is below the target".

#### Scenario: Frozen module

- **WHEN** `.cascade-frozen` lists `testdata/modules/web_app/cue.mod/module.cue` for both OPM keys and both pins move
- **THEN** that file is byte-unchanged and every other module moves

#### Scenario: Tidy raises a frozen key

- **WHEN** `.cascade-frozen` lists a module's `cue.mod/module.cue` for `opmodel.dev/core@v1` only, and moving its catalog makes `tidy` raise that core
- **THEN** the task exits with a code other than 0 and 3, naming the file and the frozen key

### Requirement: pins.sh reports the core and catalog pins and reads them without running cue
`pins.sh` SHALL report two pins:

- `opmodel.dev/core@v1`, read from the loader, class `shipped`, label `need-human-review`;
- `opmodel.dev/catalogs/opm@v4`, read from the parity module file, class `test`.

`pins.sh` SHALL read them from the working tree or from a git ref without running `cue`.

#### Scenario: pins.sh reports two pins

- **WHEN** `pins.sh` runs
- **THEN** it reports `opmodel.dev/core@v1`, read from the loader, class `shipped`, label `need-human-review`, and `opmodel.dev/catalogs/opm@v4`, read from the parity module file, class `test`
- **AND** it reads them from the working tree or from a git ref without running `cue`

### Requirement: The full set runs the frozen-module scenario
`task -x deps:cascade:test` SHALL run the task in throwaway copies of the tree against the canonical resolver stub. With the full set, it SHALL also run these scenarios:

- **frozen module:** a module listed in `.cascade-frozen` stays byte-unchanged; in the same run, a `v2` release and an older `v1` release named in `AGENTS.md` prose stay unchanged and are warned about.

#### Scenario: A frozen module stays byte-unchanged

- **WHEN** the frozen-module scenario runs
- **THEN** a module listed in `.cascade-frozen` stays byte-unchanged; in the same run, a `v2` release and an older `v1` release named in `AGENTS.md` prose stay unchanged and are warned about

### Requirement: The docs examples leave a release of another major alone
The task SHALL NOT rewrite a release of another major. The literals are those of requirement "The docs examples follow the loader's core". Source: workspace `RELEASING.md`, sections "What each repo's task moves" and "Title from diff class".

#### Scenario: A release of another major is not rewritten

- **WHEN** core moves within `v1`
- **THEN** the task does not rewrite a release of another major

### Requirement: A frozen docs file stays byte-unchanged
A file that `.cascade-frozen` lists for `opmodel.dev/core@v1` SHALL be left byte-unchanged. The files are those of requirement "The docs examples follow the loader's core". Source: workspace `RELEASING.md`, sections "What each repo's task moves" and "Title from diff class".

#### Scenario: A frozen docs file is left byte-unchanged

- **WHEN** `.cascade-frozen` lists a file for `opmodel.dev/core@v1`
- **THEN** that file is left byte-unchanged
