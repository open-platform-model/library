# Spec Delta

## ADDED Requirements

### Requirement: The kernel reads the core imports of a platform's modules from its load graph
The kernel SHALL read, from the load graph that a built platform package value carries, the module path of the platform module and, for each module of that graph, the core modules that the imports of its packages resolved to, each as the module path with its major (for example `opmodel.dev/core@v1`). The read SHALL evaluate nothing and SHALL make no registry call.

#### Scenario: A platform and a catalog on one core major

- **WHEN** the read runs on a platform package that imports `opmodel.dev/core@v1` and registers a catalog whose packages import `opmodel.dev/core@v1`, loaded through the kernel's loader
- **THEN** it names the module path of the platform module
- **AND** it gives exactly `opmodel.dev/core@v1` for the platform module and exactly `opmodel.dev/core@v1` for the catalog module, under the module path of the catalog with its major

#### Scenario: A catalog on another core major

- **WHEN** the read runs on a platform package that imports `opmodel.dev/core@v1` and registers a catalog whose packages import `opmodel.dev/core@v2`
- **THEN** it gives exactly `opmodel.dev/core@v1` for the platform module and exactly `opmodel.dev/core@v2` for the catalog module

### Requirement: The spelling of a core import does not change the read
The read of the core imports SHALL take the module that CUE resolved each import to and SHALL NOT parse the import strings. The spelling of a core import SHALL NOT change the result.

#### Scenario: The spelling of a core import does not change the read

- **WHEN** the read runs on loaded packages that write their core import as `"opmodel.dev/core@v1:core"`, `"opmodel.dev/core@v1"`, `"opmodel.dev/core:core"` or `"opmodel.dev/core"`, and each import resolves to `opmodel.dev/core@v1`
- **THEN** it gives exactly `opmodel.dev/core@v1` for the importing module, for each of the four spellings
- **AND** a catalog module and a platform module that write different spellings of an import of the same core module give the same core path

### Requirement: A value with no load graph gives no answer and no error
When a value carries no load graph, the read of the core imports SHALL say that it has no answer and SHALL NOT return an error.

#### Scenario: A value with no load graph gives no answer

- **WHEN** the read runs on a value that was compiled from a string and not loaded as a package
- **THEN** it says that it has no answer and returns no error

### Requirement: A test fails when a CUE release changes the load graph
A test of the read of the core imports SHALL fail when the `cuelang.org/go` release that the tests build against (the version that the `go.mod` of the repo requires) gives no load graph for a loaded package, or gives a module path or a resolved core module path in another form. Its message SHALL name that release and the core major mismatch error of `Kernel.Render`, which depends on the read.

#### Scenario: A CUE release that changes the load graph is noticed

- **WHEN** the test of the read runs under a `cuelang.org/go` release whose value of a loaded platform package carries no load graph, or names a module or a resolved core module in another form
- **THEN** the test fails
- **AND** its message names the `cuelang.org/go` version that the `go.mod` of the repo requires and says that the core major mismatch error of `Kernel.Render` depends on this read

### Requirement: A non-concrete output of a catalog on another core major is reported as a core major mismatch
When a matched pair fails the kernel's per-pair concreteness check, its transformer is listed by an enabled entry of the platform's `#registry`, and the module of that entry imports an `opmodel.dev/core` path that is not the one core path of the platform module, the error of the render SHALL hold a `*CatalogCoreMismatchError` of `opm/errors` for that catalog in place of the transform error of the pair. The failed render SHALL stay a `*RenderError` with its diagnostics.

#### Scenario: A catalog on another core major gives the mismatch error

- **WHEN** a platform that imports `opmodel.dev/core@v1` registers one enabled catalog whose packages import `opmodel.dev/core@v2`, and a component is matched by a transformer of that catalog whose output never becomes concrete
- **THEN** `Render` returns a `*RenderError` from whose cause `errors.As` extracts a `*CatalogCoreMismatchError`
- **AND** that error names the platform, `opmodel.dev/core@v1` as the core of the platform, the registry key and the version of the catalog, and `opmodel.dev/core@v2` as the core of the catalog

#### Scenario: The published catalog on core 2 gives the mismatch error on a core 1 platform

- **WHEN** the flow test renders the `web_app` fixture against a platform on the core major of the kernel that pins the published catalog `opmodel.dev/catalogs/opm@v4` at 4.8.0, with the public registry
- **THEN** `Render` fails with a `*CatalogCoreMismatchError` that names `opmodel.dev/catalogs/opm@v4`, the version `4.8.0`, `opmodel.dev/core@v1` for the platform and `opmodel.dev/core@v2` for the catalog
- **AND** when that render gives objects in place of the error, the test fails with a message that names the `cuelang.org/go` version that the `go.mod` of the repo requires and says that the mismatch error no longer covers the published case

### Requirement: The mismatch error holds the transform errors of the pairs of its catalog
The error of the render SHALL hold one `*CatalogCoreMismatchError` for each enabled catalog on another core major than the platform that has a pair which failed the concreteness check. That error SHALL hold the transform errors of those pairs, in pair order. A failed pair of another catalog SHALL keep its `*TransformError` beside it.

#### Scenario: The mismatch error keeps the cause of each pair

- **WHEN** `Render` returns a `*CatalogCoreMismatchError` for one failed pair
- **THEN** `errors.As` on the error of the render extracts a `*TransformError` that names the component and the transformer of that pair
- **AND** the text of the error holds the text of the concreteness failure of that pair, with the path of the field that has no concrete value

#### Scenario: Only the pairs of the catalog on another core major are named

- **WHEN** a platform that imports `opmodel.dev/core@v1` registers one enabled catalog on `opmodel.dev/core@v1` and one enabled catalog on `opmodel.dev/core@v2`, and one pair of each catalog fails the concreteness check
- **THEN** the error of the render holds one `*CatalogCoreMismatchError`, which names the second catalog and holds the transform error of its pair only
- **AND** the transform error of the pair of the first catalog stands beside it, outside any mismatch error

### Requirement: The mismatch is read as data and every other failed pair keeps its transform error
`Kernel.Render` SHALL read each fact of a core major mismatch as data and none from the text of an error. A failed pair of a catalog on the core major of the platform, a pair whose output carries a CUE error, and every failed pair of a platform package with no load graph SHALL keep its `*TransformError`. The catalog of a disabled entry SHALL NOT count.

#### Scenario: A missing value on one core major stays a transform error

- **WHEN** a platform and its one enabled catalog import the same `opmodel.dev/core` path, and a component is matched by a transformer whose output never becomes concrete
- **THEN** `Render` returns a `*RenderError` whose cause holds the `*TransformError` of the pair
- **AND** `errors.As` extracts no `*CatalogCoreMismatchError` from it

#### Scenario: A platform value with no load graph keeps the transform error

- **WHEN** a platform that was acquired from a folder has its `Package` replaced by a value with no load graph, its one enabled catalog is on another core major, and a matched pair fails the concreteness check
- **THEN** the error of the render holds the `*TransformError` of the pair and no `*CatalogCoreMismatchError`

#### Scenario: A disabled catalog on another core major changes nothing

- **WHEN** a platform that imports `opmodel.dev/core@v1` registers one enabled catalog on `opmodel.dev/core@v1` and one disabled catalog on `opmodel.dev/core@v2`
- **THEN** an instance whose pairs all give a concrete output renders
- **AND** a pair of the enabled catalog that fails the concreteness check gives a `*TransformError` and no `*CatalogCoreMismatchError`

#### Scenario: An output that carries a CUE error stays a transform error

- **WHEN** a platform that imports `opmodel.dev/core@v1` registers one enabled catalog on `opmodel.dev/core@v2`, and the output of a matched pair of that catalog carries a CUE error
- **THEN** the error of the render holds the `*TransformError` of the pair and no `*CatalogCoreMismatchError`
- **AND** the diagnostics of the render list the pair as a failed pair

### Requirement: A render that works is never refused for its core majors
`Kernel.Render` SHALL NOT refuse a render because of the core majors of the platform and its catalogs alone, and SHALL NOT read the load graph of the platform package before a pair failed the concreteness check.

#### Scenario: A render that works on two core majors is not refused

- **WHEN** a platform that imports `opmodel.dev/core@v1` registers one enabled catalog whose packages import `opmodel.dev/core@v2`, and each matched pair gives a concrete output
- **THEN** `Render` returns the rendered objects and no error

### Requirement: CatalogCoreMismatchError carries the platform, the catalog and both core paths
`opm/errors` SHALL export the type `CatalogCoreMismatchError` with the fields `Platform` (the name of the platform), `PlatformCore` (the core path that the platform module imports), `Catalog` (the registry key), `CatalogVersion` (the version of the entry), `CatalogCore` (the sorted core paths that the catalog module imports) and `Failed` (the transform errors of the pairs, in pair order). `Unwrap` SHALL return the held transform errors.

#### Scenario: The pair errors are reachable through the error

- **WHEN** a `CatalogCoreMismatchError` holds two transform errors
- **THEN** `Unwrap` returns both, in the order of the field `Failed`
- **AND** the message holds one line for each, after the first line

### Requirement: The message of CatalogCoreMismatchError names the facts and one action
The first line of the message SHALL name the platform, its core path, the catalog, its version and each core path of the catalog, SHALL say that a catalog on another core major than its platform can give an output that is not concrete, and SHALL name one action: to use a release of the catalog that is built on the core path of the platform. Each later line SHALL be the message of one held transform error. The message SHALL NOT name a release to move to or a tool.

#### Scenario: The message names the facts and the action

- **WHEN** a `CatalogCoreMismatchError` for the platform `p`, the platform core `opmodel.dev/core@v1`, the catalog `opmodel.dev/catalogs/opm@v4` at `4.8.0` and the catalog core `opmodel.dev/core@v2` is printed
- **THEN** its first line holds `p`, `opmodel.dev/core@v1`, `opmodel.dev/catalogs/opm@v4`, `4.8.0` and `opmodel.dev/core@v2`
- **AND** that line says to use a release of the catalog that is built on `opmodel.dev/core@v1`

#### Scenario: A catalog that imports two core paths lists both

- **WHEN** a `CatalogCoreMismatchError` whose `CatalogCore` holds `opmodel.dev/core@v1` and `opmodel.dev/core@v2` is printed
- **THEN** its first line names both paths
