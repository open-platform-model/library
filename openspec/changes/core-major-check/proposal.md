# Proposal

## Why

A core major is a breaking change of the core schema, but the kernel accepts a platform whose catalog is built on another core major than its own. When the schemas of the two majors agree, the platform builds and the controller reports it Ready, and the fault shows later as a render failure (opm-controller#379). When they differ, the build fails with a CUE error that names no core major (library#279). The advice for a module with no core at the kernel's major names actions only the module author can take (library#280).

Part of https://github.com/open-platform-model/.github/issues/46

## What Changes

- `Kernel.AcquirePlatformFromDir` refuses a platform whose module, or whose enabled catalog, imports a core major other than the kernel's (`opmodel.dev/core@v1`), lower or higher. It returns no platform.
- A platform that does not build gets the same refusal when a module of its load graph imports another core major. The CUE build error stays as the cause.
- **BREAKING**: a new error type `CoreMajorMismatchError` in `opm/errors` carries every core major refusal. `CatalogCoreMismatchError` is removed, together with the explanation that `Kernel.Render` gave after a failed pair. `Kernel.Render` runs the same check at its start, before staging, so a platform that a caller built by hand is refused too.
- The message of `ModuleCoreMissingError` names one action that both the module author and the instance owner can follow.

## User stories

- As a platform operator, I want a platform on a catalog of another core major refused when it is loaded, so that the controller never reports it Ready.
- As a cli user, I want the refusal to name the catalog, its version and both core majors, so that I know which release to pin.
- As an instance owner, I want the missing-core advice to tell me what to use, so that I can act without the module author.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `platform-artifact`: platform acquisition refuses a core major other than the kernel's, and the new error type and its message.
- `single-build-render`: the render explanation of a catalog on another core major and `CatalogCoreMismatchError` are removed; the load graph read also serves a platform that does not build.
- `schema-dispatch`: the advice of `ModuleCoreMissingError`, and the readers of the registry paths in `opm/internal/corepath`.
- `config-validation`: the list of exported error types in `opm/errors`.

## Enhancement

None.

## Impact

- Packages: `opm/kernel` (acquire and render), `opm/errors`, `opm/internal/loader`, `opm/internal/coregraph`, `opm/internal/corepath`.
- SemVer: a breaking change of the public API (a removed exported type), released as `feat!` with a `BREAKING CHANGE` note in the beta line.
- Downstream: no frontend uses `CatalogCoreMismatchError` (cli, opm-controller and opm-portal checked). opm-controller reads the new error type to set a new Ready reason (opm-controller#379); the cli prints the error as it does today.
- Migration: a caller that matched `CatalogCoreMismatchError` on a render error matches `CoreMajorMismatchError` on the error of `AcquirePlatformFromDir`.
