## ADDED Requirements

### Requirement: A frontend's own registry client gets the library's limits
The library SHALL offer the HTTP transport of its own registry clients as the opt-in helper `opm/helper/registryhttp`, so that a registry client that a frontend builds itself has the limits of requirement "A registry that does not answer fails within a limit" in `fetch-error-classification`.

#### Scenario: A frontend's request to a silent registry

- **WHEN** a frontend sends a request through `registryhttp.Transport()` to a registry that accepts the connection and never answers
- **THEN** the request fails with an error that names the registry host and says that it timed out
- **AND** the error classifies as `FetchUnreachable`
