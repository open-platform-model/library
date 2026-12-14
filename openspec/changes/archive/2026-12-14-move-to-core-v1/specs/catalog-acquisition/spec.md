## ADDED Requirements

### Requirement: A core pin on another major decides the provider path by the presence of the field
The core pin that decides the path of the provider set SHALL be the pin on the kernel's core major, `opmodel.dev/core@v1`. A catalog whose committed `cue.mod` pins core only at another major SHALL be read as a catalog whose core is not known: the `provides` field is read when the catalog carries it, and the fallback runs when it does not.

#### Scenario: A core pin on another major decides by presence

- **WHEN** the derivation runs over a catalog that authors a `provides` field and whose committed `cue.mod` pins `opmodel.dev/core@v2` and no `opmodel.dev/core@v1`
- **THEN** it returns the contracts of that field, with no error

## MODIFIED Requirements

### Requirement: The provider set is read from provides when the catalog carries it
When the catalog was built against a core that derives `provides` (on the kernel's core major, `opmodel.dev/core@v1`, the release `schema.ProvidesSince` names, `1.2.0`, and later) and carries that field, the set (Requirement: The catalog artifact exposes the set of contracts it implements as a provider) SHALL be read from it.

#### Scenario: Core's provider set is read when the catalog carries it

- **WHEN** the derivation runs over a catalog that carries a `provides` field and does not pin `opmodel.dev/core@v1` older than `v1.2.0`
- **THEN** the returned set is that field's contracts, sorted and deduplicated
- **AND** the catalog's `#transformers` are not walked to produce it

### Requirement: The provider set falls back to a derivation from the catalog's #transformers for an older core or no provides field
The set (Requirement: The provider set is read from provides when the catalog carries it) SHALL instead be derived from the catalog's `#transformers` by the library's fallback, which is deprecated and removed before GA, when the catalog's committed `cue.mod` pins `opmodel.dev/core@v1` older than `v1.2.0`, whether or not the catalog authors a `provides` field, or when the catalog carries no `provides` field at all.

#### Scenario: A catalog built against an older core falls back

- **WHEN** the derivation runs over a catalog whose committed `cue.mod` pins `opmodel.dev/core@v1` older than `v1.2.0`
- **THEN** it returns the set derived from the catalog's `#transformers`, with no error
- **AND** a `provides` field the catalog authors beside its embedded `#Catalog` is not read, because an older core does not derive it
