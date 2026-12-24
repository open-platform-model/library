## Why

A registry that accepts the connection and never answers makes every load wait for ever, with no output. Go's default HTTP transport limits the connect and the TLS handshake and not the wait for the response header.

## What Changes

- Every registry client that the library builds limits the wait for the response header to one minute, and keeps the limits on the connect (30 s) and on the TLS handshake (10 s).
- The transfer of a response body has no limit, so a large download over a slow link still completes.
- The error names the registry host, says that it timed out, and classifies as unreachable.
- The new helper package `opm/helper/registryhttp` offers this transport to a frontend that builds a registry client itself.

## User stories

- As an operator, I want a silent registry to end in an error that names it, so that I know what to fix.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `fetch-error-classification`: a silent registry fails within a limit and is unreachable.
- `helper-packages`: the transport is available to a frontend.

## Impact

**SemVer: MINOR.** One new package, `opm/helper/registryhttp`; no exported identifier changes. A request that waited more than one minute for a response header now fails. Affected packages: `opm/internal/cueenv`, `opm/internal/loader`, `opm/internal/renderstage`, `opm/kernel`, `opm/schema`, `opm/helper/platformmodule`. Downstream: `opm-controller` needs no code change. `cli` gets the limit for what it does through the library; the registry clients it builds itself take the transport from `opm/helper/registryhttp`.

## Enhancement

None.
