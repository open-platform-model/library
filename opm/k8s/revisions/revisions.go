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
// When next is not the same version as the newest entry ([SameVersion]), it is
// a new entry with the next number. Else the newest entry takes the render
// digest, the catalogs and the result of the check of next, and its times stay.
// It keeps its own check when next has the same digest and was not checked, and
// when it is [TooLarge].
//
// The oldest entries above limit are dropped, and those that make the values of
// the list larger than 256 KiB. Never dropped are the newest entry, which says
// what runs, and the one that [LastHealthy] chooses, or, when there is none, the
// last one before the newest that was seen healthy. When the values of these two
// do not fit together, the newest one has none and is [TooLarge]. With a limit
// of 0 or less the list is empty.
func Add(list []Revision, next Revision, limit int) []Revision {
	if limit <= 0 {
		return []Revision{}
	}
	out := slices.Clone(list)
	if n := len(out); n > 0 && SameVersion(out[n-1], next) {
		newest := &out[n-1]
		if newest.Restore != TooLarge && (next.Restore != "" || next.RenderDigest != newest.RenderDigest) {
			newest.Restore, newest.PackageFields = next.Restore, next.PackageFields
		}
		newest.RenderDigest, newest.Catalogs = next.RenderDigest, next.Catalogs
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

// LastHealthy returns where a way back without a number goes: the newest entry
// that was seen healthy, without the newest entry, which says what runs,
// without every other entry of that same version, and without the versions that
// somebody went back from. skipped are the entries between the two, newest
// first. Without such an entry ok is false, and skipped holds every entry but
// the newest.
func LastHealthy(list []Revision) (target Revision, skipped []Revision, ok bool) {
	at := lastHealthy(list)
	for i := len(list) - 2; i > at; i-- {
		skipped = append(skipped, list[i])
	}
	if at < 0 {
		return Revision{}, skipped, false
	}
	return list[at], skipped, true
}

// lastHealthy is the index of what LastHealthy chooses, or -1.
func lastHealthy(list []Revision) int {
	newest := len(list) - 1
	for i := newest - 1; i >= 0; i-- {
		if !list[i].HealthyAt.IsZero() && !SameVersion(list[i], list[newest]) && !left(list, i) {
			return i
		}
	}
	return -1
}

// LeftBehind reports the revision that somebody went back from, when next is
// that same version and is not the newest entry, which says what runs. It reports
// none when the version was applied again after that.
func LeftBehind(list []Revision, next Revision) (behind Revision, ok bool) {
	newest := len(list) - 1
	if newest < 0 || SameVersion(list[newest], next) {
		return Revision{}, false
	}
	for i := newest - 1; i >= 0; i-- {
		if !SameVersion(list[i], next) {
			continue
		}
		if !left(list, i) {
			return Revision{}, false
		}
		return list[i], true
	}
	return Revision{}, false
}

// left reports whether somebody went back from the version of an entry: of the
// entries of that version before the newest one, the last has a way back right
// after it. Whoever applied it again after that wanted it.
func left(list []Revision, at int) bool {
	for i := len(list) - 2; i >= at; i-- {
		if i == at || SameVersion(list[i], list[at]) {
			next := &list[i+1]
			// An entry between the two can have been dropped.
			return next.RestoredFrom != 0 && next.Number == list[i].Number+1
		}
	}
	return false
}

// maxValues is how many bytes the values of a list may have together. A record
// can have about 1.4 MB, with the values of today and the inventory in it.
const maxValues = 256 << 10

// trim drops the oldest entries above the limit, and those whose values do not
// fit. Two stay always: the newest entry, and the one to go back to. When these
// do not fit together, the newest one loses its values. The list is a copy, it
// has an entry, and the limit is at least 1.
func trim(list []Revision, limit int) []Revision {
	stays, newest := lastHealthy(list), len(list)-1
	for i := newest - 1; stays < 0 && i >= 0; i-- {
		if !list[i].HealthyAt.IsZero() {
			stays = i
		}
	}

	size := len(list[newest].Values)
	if stays >= 0 {
		size += len(list[stays].Values)
	}
	if size > maxValues {
		list[newest].Values, list[newest].Restore, list[newest].PackageFields = nil, TooLarge, nil
	}

	size = 0
	for i := range list {
		size += len(list[i].Values)
	}
	over := len(list) - limit
	kept := make([]Revision, 0, len(list))
	for i := range list {
		if i != stays && i != newest && (over > 0 || size > maxValues) {
			over--
			size -= len(list[i].Values)
			continue
		}
		kept = append(kept, list[i])
	}
	return kept
}

// SameVersion reports whether both name the same module, version and values.
// Values are compared by meaning: no values, null and an empty object are the
// same, and so are two spellings of one number.
//
// When one of the two is [PackageFields] or [LocalModule], the render digests
// have to be equal too, because what its files changed shows nowhere else. One
// that is [TooLarge] has no values, and is compared by its render digest.
func SameVersion(a, b Revision) bool {
	if a.ModulePath != b.ModulePath || a.ModuleVersion != b.ModuleVersion {
		return false
	}
	sameObjects := a.RenderDigest != "" && a.RenderDigest == b.RenderDigest
	if a.Restore == TooLarge || b.Restore == TooLarge {
		return sameObjects
	}
	return (sameObjects || !a.hasMore() && !b.hasMore()) && sameValues(a.Values, b.Values)
}

// hasMore reports that the files of the version hold more than the record.
func (r *Revision) hasMore() bool {
	return r.Restore == PackageFields || r.Restore == LocalModule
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
