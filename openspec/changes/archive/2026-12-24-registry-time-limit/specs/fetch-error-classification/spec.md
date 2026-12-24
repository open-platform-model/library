## ADDED Requirements

### Requirement: A registry that does not answer fails within a limit
Every registry client that the library builds SHALL limit the wait to connect, for the TLS handshake and for the response header, and SHALL NOT limit the transfer of a response body. The error of a request that runs into a limit SHALL name the registry host, SHALL say that it timed out and SHALL classify as `FetchUnreachable`. A limit that `http.DefaultTransport` sets SHALL be kept.

#### Scenario: A silent registry

- **WHEN** a registry accepts the connection and never answers
- **THEN** a module fetch, a directory load, a values file load, a schema load and a platform module file fetch each fail
- **AND** the error names the registry host and says that it timed out
- **AND** its classification is `FetchUnreachable`, which is transient

#### Scenario: A slow download

- **WHEN** a registry sends its response header at once and its body slowly, for longer than the header limit
- **THEN** the download completes
