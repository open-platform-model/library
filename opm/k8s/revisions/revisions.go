package revisions

import (
	"encoding/json"
	"time"
)

// Restore says whether the record alone can build a version again. The empty
// value says that nobody has checked it.
type Restore string

// The results of that check.
const (
	// Exact: the record alone builds the same objects.
	Exact Restore = "Exact"
	// PackageFields: the files of the instance set something beside the
	// values.
	PackageFields Restore = "PackageFields"
	// LocalModule: the module came from files and not from a registry.
	LocalModule Restore = "LocalModule"
	// TooLarge: the values are too large to keep.
	TooLarge Restore = "TooLarge"
)

// Catalog is a catalog that a version was built with.
type Catalog struct {
	// Path is the module path with its major version.
	Path string
	// Version is the release, such as v5.0.0.
	Version string
}

// Revision is one version of an instance that was applied.
type Revision struct {
	// Number counts up from 1. [Add] sets it.
	Number int64
	// ModulePath and ModuleVersion name the module in its registry.
	ModulePath    string
	ModuleVersion string
	// Values is the JSON object of the values. Empty: no values.
	Values json.RawMessage
	// AppliedAt is when this version was applied.
	AppliedAt time.Time
	// HealthyAt is when it was first seen healthy. Zero: never.
	HealthyAt time.Time
	// RenderDigest is the digest of the objects.
	RenderDigest string
	// RestoredFrom is the number of the version that this one brought back. 0:
	// it is no way back.
	RestoredFrom int64
	// Catalogs are the catalogs that the instance was built with where no
	// Platform in the cluster names them.
	Catalogs []Catalog
	// Restore says whether the record alone can build this version again.
	Restore Restore
	// PackageFields names the fields that only the files of the instance set,
	// never their values.
	PackageFields []string
}

// Add returns the list, whose last entry is the newest, after next was applied.
//
// When module, version or values of next are not those of the newest entry,
// next is a new entry with the next number. Values are compared by meaning.
// Else the newest entry takes the render digest and the catalogs of next, and
// its times stay.
//
// The oldest entries above limit are dropped, but never the newest entry, which
// says what runs, or the last one before it that was seen healthy, which is the
// one to go back to. With a limit of 0 or less the list is empty.
func Add(list []Revision, next Revision, limit int) []Revision {
	_, _ = next, limit
	return list
}

// MarkHealthy returns the list after its newest entry was seen healthy at the
// given time. A time that stands there already stays.
func MarkHealthy(list []Revision, at time.Time) []Revision {
	_ = at
	return list
}
