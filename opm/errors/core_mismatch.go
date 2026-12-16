package errors

// CatalogCoreMismatchError reports that a failed render has a catalog on
// another core major than its platform. It carries the platform, the catalog
// and both core paths, and holds the transform errors of the pairs of that
// catalog.
type CatalogCoreMismatchError struct {
	// Platform is the name of the platform.
	Platform string

	// PlatformCore is the core path that the platform module imports.
	PlatformCore string

	// Catalog is the registry key of the catalog.
	Catalog string

	// CatalogVersion is the version of the registry entry.
	CatalogVersion string

	// CatalogCore holds the sorted core paths that the catalog module imports.
	CatalogCore []string

	// Failed holds the transform errors of the pairs of the catalog, in pair
	// order.
	Failed []*TransformError
}

// Error is not implemented yet.
func (e *CatalogCoreMismatchError) Error() string { panic("not implemented") }

// Unwrap is not implemented yet.
func (e *CatalogCoreMismatchError) Unwrap() []error { panic("not implemented") }
