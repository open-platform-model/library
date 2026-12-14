## MODIFIED Requirements

### Requirement: Tests that need only opmodel.dev keep the shared cache

Tests that serve no fixture (schema cache tests, file-loader tests, synth unit tests, and the flow and live tests that pull from GHCR) SHALL keep using the shared workspace cache directly through the shared-cache environment helper.

#### Scenario: Schema cache test

- **WHEN** a test configures the environment with the shared-cache helper and loads `opmodel.dev/core@v1`
- **THEN** it resolves from the shared workspace cache and no private cache is created
