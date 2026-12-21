## MODIFIED Requirements

### Requirement: The provider set falls back to a derivation from the catalog's #transformers for an older core or no provides field
The set (Requirement: The provider set is read from provides when the catalog carries it) SHALL instead be derived from the catalog's `#transformers` by the library's fallback, which is deprecated and stays through the 1.x line, when the catalog's committed `cue.mod` pins `opmodel.dev/core@v1` older than `v1.2.0`, whether or not the catalog authors a `provides` field, or when the catalog carries no `provides` field at all.

#### Scenario: A catalog built against an older core falls back

- **WHEN** the derivation runs over a catalog whose committed `cue.mod` pins `opmodel.dev/core@v1` older than `v1.2.0`
- **THEN** it returns the set derived from the catalog's `#transformers`, with no error
- **AND** a `provides` field the catalog authors beside its embedded `#Catalog` is not read, because an older core does not derive it
