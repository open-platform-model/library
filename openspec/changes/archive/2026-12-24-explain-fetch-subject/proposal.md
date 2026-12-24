## Why

A registry finding could name no module although a wrap around the failure named it. "The registry did not answer" hid what stopped the request, so a frontend had to show the raw error beside it.

## What Changes

- A fetch failure without a coordinate is named by the module that its cause or a wrap around it holds.
- A request that got no answer ends with what stopped it, without the address.

## User stories

- As a user, I want to be told which module failed and why the registry did not answer, so that I can act on one message.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `error-findings`: the sentences of a failed registry request.

## Impact

**SemVer: PATCH.** Message texts only.

## Enhancement

None.
