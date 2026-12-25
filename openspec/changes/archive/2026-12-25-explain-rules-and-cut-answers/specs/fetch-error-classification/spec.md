## MODIFIED Requirements

### Requirement: FetchUnreachable and FetchOther classify the other failed registry interactions and Status holds the answered code
`FetchUnreachable` SHALL mean no whole HTTP response was received: a refused or cut connection, a DNS or TLS failure, a timeout or an expired deadline. `FetchOther` is any other failed registry interaction, such as a 429 answer or a fetched archive that does not unzip. `Status` is the HTTP status the registry answered with, or 0 when there was none or it is unknown.
**Source**: enhancement 0021 (the GA exit criteria).

#### Scenario: A refused connection is unreachable

- **WHEN** no HTTP response was received because of a refused connection
- **THEN** the failure is a `*FetchError` of kind `FetchUnreachable` and `Status` is 0

#### Scenario: A 429 answer or an archive that does not unzip is another failed interaction

- **WHEN** the registry answers 429, or a fetched archive does not unzip
- **THEN** the failure is a `*FetchError` of kind `FetchOther`

#### Scenario: A cut answer is unreachable

- **WHEN** a registry answer ends before its announced length, for a module or for a dependency of the module graph
- **THEN** the failure is a `*FetchError` of kind `FetchUnreachable`, and `errors.Is(err, ErrTransient)` is true

#### Scenario: A web page or a damaged file of the graph is another failed interaction

- **WHEN** the registry answers with a web page, or a file of the module graph does not match its digest
- **THEN** the failure is a `*FetchError` of kind `FetchOther`, and a module file that does not parse stays a `*ResolutionError`

