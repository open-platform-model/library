## Why

When a fetch failed during a load, a finding could say that a package cannot be found and to check `cue.mod/module.cue`. That is false for a registry that limits requests or sends a damaged answer. A refused tag lookup was called an absent module.

## What Changes

- The sentence of a registry finding follows the classification of the failure: rate limited, failing, damaged, not reachable, refused, absent.
- A failed fetch is never worded as a missing package.
- Without a status, an absent module is worded as absent or refused.
- An untrusted certificate and an unknown host name have their own sentences.
- Two values files that differ show both values for a plain field that is no secret.

## User stories

- As a user, I want to be told that the registry failed, so that I do not change a module file that is right.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `error-findings`: the sentences of a failed registry request.

## Impact

**SemVer: PATCH.** Message texts only. No API and no classification changes.

## Enhancement

None.
