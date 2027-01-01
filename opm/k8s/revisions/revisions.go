package revisions

import (
	"bytes"
	"encoding/json"
	"math"
	"reflect"
	"slices"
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
	if limit <= 0 {
		return []Revision{}
	}
	out := slices.Clone(list)
	if n := len(out); n > 0 && SameVersion(out[n-1], next) {
		out[n-1].RenderDigest = next.RenderDigest
		out[n-1].Catalogs = next.Catalogs
	} else {
		next.Number = 1
		if n > 0 {
			next.Number = out[n-1].Number + 1
		}
		out = append(out, next)
	}
	return trim(out, limit)
}

// MarkHealthy returns the list after its newest entry was seen healthy at the
// given time. A time that stands there already stays.
func MarkHealthy(list []Revision, at time.Time) []Revision {
	n := len(list)
	if n == 0 || !list[n-1].HealthyAt.IsZero() {
		return list
	}
	out := slices.Clone(list)
	out[n-1].HealthyAt = at
	return out
}

// LastHealthy returns where a way back without a number goes, and the entries
// between that one and the newest, which it passes over, newest first.
func LastHealthy(list []Revision) (target Revision, skipped []Revision, ok bool) {
	return Revision{}, nil, false
}

// trim drops the oldest entries above the limit. The list has an entry, and
// the limit is at least 1.
func trim(list []Revision, limit int) []Revision {
	first := len(list) - limit
	if first <= 0 {
		return list
	}
	keep := list[first:]
	// The last healthy entry before the newest stays, also when it is too old.
	for i := len(list) - 2; i >= 0; i-- {
		if list[i].HealthyAt.IsZero() {
			continue
		}
		if i >= first {
			return keep
		}
		// It takes the place of the oldest entry that would stay, when that is
		// not the newest.
		if len(keep) > 1 {
			keep = keep[1:]
		}
		return append([]Revision{list[i]}, keep...)
	}
	return keep
}

// SameVersion reports whether both name the same module, version and values.
// Values are compared by meaning: no values, null and an empty object are the
// same, and so are two spellings of one number.
func SameVersion(a, b Revision) bool {
	return a.ModulePath == b.ModulePath && a.ModuleVersion == b.ModuleVersion && sameValues(a.Values, b.Values)
}

// sameValues compares two JSON objects by meaning. No values, null and an
// empty object are the same.
func sameValues(a, b json.RawMessage) bool {
	if bytes.Equal(a, b) {
		return true
	}
	x, okX := meaning(a)
	y, okY := meaning(b)
	// What cannot be read is the same only as the same bytes.
	return okX && okY && reflect.DeepEqual(x, y)
}

// meaning decodes the values of an instance into something to compare.
func meaning(values json.RawMessage) (any, bool) {
	if len(bytes.TrimSpace(values)) == 0 {
		return map[string]any{}, true
	}
	d := json.NewDecoder(bytes.NewReader(values))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, false
	}
	if v == nil {
		return map[string]any{}, true
	}
	return sameNumbers(v), true
}

// sameNumbers gives each number one spelling. It reads them as the API server
// does, a whole number as an int64 and another one as a float64, because what
// is compared comes back from there.
func sameNumbers(v any) any {
	switch v := v.(type) {
	case map[string]any:
		for k := range v {
			v[k] = sameNumbers(v[k])
		}
	case []any:
		for i := range v {
			v[i] = sameNumbers(v[i])
		}
	case json.Number:
		if i, err := v.Int64(); err == nil {
			return i
		}
		f, err := v.Float64()
		if err != nil {
			return v
		}
		// Up to here a float64 holds each whole number.
		const exact = 1 << 53
		if f == math.Trunc(f) && math.Abs(f) <= exact {
			return int64(f)
		}
		return f
	}
	return v
}
