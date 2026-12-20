## Why

The diagnostics page `docs/site/diagnostics/core-major-mismatch.md` says that the controller reports a platform on another core major as a build failure with reason `BuildFailed`, and that its message starts with "building platform module: ". Since opm-controller#390 both are false: the Platform reports `Ready=False` and `Stalled=True` with reason `CoreMajorMismatch`, the kernel's error text as the message, and a Warning event of the same reason. A reader who follows the page looks for the wrong reason.

Part of https://github.com/open-platform-model/.github/issues/46

## What Changes

- The "Where it is raised" comment of the page names the controller's new report: `Ready=False` and `Stalled=True` with reason `CoreMajorMismatch` and the kernel's text as the message, plus a Warning event of the same reason, and points to the Controller conditions entry, in the form of the other diagnostics pages.
- The "The message" comment of the page says that the controller's message is the kernel's text with no wrap: the first block without the `Kernel.AcquirePlatformFromDir: ` wrap, or the second block as it stands.
- The "Check against" lists of the two comments name the controller files that hold the new statements.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. No spec states what the controller reports, so this change has no spec delta, and `.openspec.yaml` sets `skip_specs: true`.

## Impact

**SemVer: no release.** No `opm/` code changes, and no downstream consumer is affected. The commit is `docs`, which release-please hides in this repo.

The fix reaches the site with the next library release. No docs revision of `v1.0.0-beta.15` is made, because the controller behaviour is not in a controller release yet.

## Enhancement

None.
