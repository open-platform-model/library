# Proposal

## Why

The kernel builds on core 1 since release 1.0.0-beta.11, and the first-party catalog moved to core 1 with its release 4.9.0. A platform on one core major that registers a catalog on another core major renders some components and fails others with `output is not concrete ... error in call to list.Concat: non-concrete value _`. A module whose dependency list holds no core at the major of the kernel fails with `cannot find module providing package opmodel.dev/core@v1`. Neither message names the cause or the fix. The tools are on the road to 1.0.0 (tracker open-platform-model/.github#38), and a user who meets the pairing after an upgrade must get one plain error.

A prototype measured the pairing on the released kernel and the published catalogs (`evidence/01-core-major-signals/README.md`). The trigger is the core major that the platform package imports against the core major that a registered catalog imports. A wrong pairing does not fail every render: a module with only config maps renders, with the same bytes as on the right pairing. The owner decided that the kernel refuses nothing that renders: the plain error replaces the confusing one when a render fails, and keeps the cause.

## What Changes

- When a transformer gives an output that is not concrete, and its catalog is on another core major than the platform, `Kernel.Render` fails with the new typed error `CatalogCoreMismatchError` in place of the bare transform errors of that catalog. The error names the platform, the core major of the platform, the catalog, its version, the core major of the catalog and one action. It holds each transform error as a cause.
- A render that works is not refused, on any pairing. The kernel reads the pairing only after a pair failed.
- The kernel learns the core major of the platform and of each catalog from the load graph of the built platform package. It evaluates nothing more and makes no registry call. No release of core or of a catalog is needed.
- When the synthesis of an instance fails because the module's dependency list holds no core at the major of the kernel, `Kernel.SynthesizeInstance` fails with the new typed error `ModuleCoreMissingError`. It names the module, the core package that is missing, the core packages that the module lists and one action, and it keeps the load failure with its class.
- A test fails with a message that names the CUE release when a CUE bump changes what the load graph gives. A flow test on the published catalog 4.8.0 fails when a CUE release starts to render the published case.
- The godoc of the render contract and of `SynthesizeInstance`, and the diagnostics pages of the site, name the two errors.

The action in each message is neutral: the kernel does not know which catalog release is built on the right core major, nor where the platform came from. This is the plan's own choice, and the owner can change it in review.

## User stories

- As an operator, I want a failed render to say that my catalog and my platform are on different core majors, so that I change the catalog release and do not search the catalog for a defect.
- As an operator, I want a pairing that renders my modules to keep rendering, so that an upgrade of the tool does not stop work that was fine.
- As a module author, I want a failed synthesis to say that my module lists no core at the major of the tool, so that I know which pin to change.
- As a maintainer of the cli or the controller, I want the cause as a typed error with fields, so that my tool can add a hint without a match on text.
- As a maintainer of this repo, I want a test that fails when a CUE bump changes the load graph, so that the plain error does not vanish in silence.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `single-build-render`: requirements are added on the read of the core imports from a platform's load graph (what it gives, that the spelling of an import does not change it, a value with no graph, the test that notices a CUE change), on the core major mismatch of a failed render (when it is given, what it holds, what keeps its transform error, that no working render is refused), and on the type `CatalogCoreMismatchError` and its message.
- `schema-dispatch`: the requirement on a module that needs the core major of the kernel names the typed error `ModuleCoreMissingError`, and requirements are added on that type, on its message, and on when the kernel gives it. Today's text stays in the error as its cause.
- `config-validation`: the scenario that lists what `opm/errors` exports names the two new error types.

## Impact

**SemVer: MINOR, additive, on the beta line.** The title is `feat(kernel): name a core major mismatch in a failed render`. The change releases as the next beta of the library, 1.0.0-beta.14. No exported symbol changes its signature or its meaning, and `task api:diff` shows two added types and nothing incompatible.

**Public surface in `opm/`:** `opm/errors` gains `CatalogCoreMismatchError` and `ModuleCoreMissingError`. `opm/kernel` gains no symbol. A new internal package reads the load graph.

**What a consumer sees:** a render or a synthesis that failed before still fails. The text of the error changes in two cases: it starts with the plain sentence, and the old text follows as the cause. `errors.As` with `*TransformError` and with `*ResolutionError` matches as before. A consumer that matched the old text of these two errors must match the type.

**The frontends:** neither needs a code change. The controller shows the reason `RenderFailed` with the kernel's message, as it does for a transform error today. The cli prints the message under its render-failed header. The controller takes the newest library once, after this change, and the bot pull request of the cli moves its pin. A hint of the cli for a platform that it built from the pins of a module is a later change of the cli.

**Complexity (Principle VII):** one internal package with one function, two error types, and one branch in each of two error paths. A render that works runs no new code. The alternative, a refusal before the render, needs no failed build first, but it refuses pairings that render, which the owner ruled out.

## Enhancement

None.
