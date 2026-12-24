// Package diaghint carries what the kernel knows about an error at the moment
// it returns it and that opm/errors.Explain cannot read off the error itself,
// and the one reading of a CUE path that both of them use.
package diaghint

import (
	"strconv"
	"strings"
)

// Values marks an error about values. Its text and its chain are those of Err.
//
// Explain quotes a user's value only for a field that Fields says it may, so an
// error without this mark, and a field this mark does not list, show types.
type Values struct {
	// Err is the error as the kernel would return it without the mark.
	Err error

	// Fields holds what the kernel knows about a field, by [Key].
	Fields map[string]Field

	// Bare says that every path of Err is one below the values, as in an error
	// of the merge of the sources or of the check against the schema. It is
	// false for a check of the whole instance, whose paths name its parts.
	Bare bool

	// Origins are the files of the values sources.
	Origins []string
}

// Field is what the kernel knows about one field below `values`.
type Field struct {
	// Kind is the CUE kind of the user's value, "" when the sources do not
	// give one value.
	Kind string

	// Literal is that value as CUE writes it, "" when it is a struct or a
	// list. It tells which side of a CUE message is the user's; it is printed
	// only when Quote is set.
	Literal string

	// Literals are the plain values that the sources write as literals at the
	// field. A value that a reference or an expression gives there can come
	// from a secret, so no other value of a message is the user's to be shown.
	Literals []string

	// Quote says that the schema of the field is known, takes one plain value
	// and holds no secret at the field or above it.
	Quote bool

	// Schema is the schema of the field as CUE writes it, "" when it is not
	// known. A constant of a message is shown only when it stands in it, so a
	// value the schema takes from another field is not.
	Schema string

	// Secret says that the field or something above it is a secret.
	Secret bool

	// BelowSecret says that something above the field is a secret, so a name
	// the user writes here stands where a secret value belongs.
	BelowSecret bool

	// Hidden is the number of names at the end of the path that the user wrote
	// below a secret and the schema does not declare. They stand where a secret
	// value belongs.
	Hidden int

	// Set says that a values source holds something at the field.
	Set bool

	// Fields are the names of the fields the schema declares at the field, in
	// its order, when it takes a group of fields. Empty for a secret and for
	// anything below one.
	Fields []string

	// File, Line and Column are the place of the user's value.
	File         string
	Line, Column int
}

// Error returns the text of Err, unchanged.
func (e *Values) Error() string { return e.Err.Error() }

// Unwrap returns Err.
func (e *Values) Unwrap() error { return e.Err }

// ValuesRoot is the first element of every path below the values.
const ValuesRoot = "values"

// Key names a path in [Values.Fields].
func Key(path []string) string {
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = Unquote(p)
	}
	return strings.Join(parts, "\x00")
}

// Unquote is the name a path element stands for.
func Unquote(s string) string {
	if u, err := strconv.Unquote(s); err == nil {
		return u
	}
	return s
}

// Path names a CUE path as the user knows the field.
//
// sources is set for an error of the values alone, where a path that names no
// schema is a field below `values`. authored is set for the build of a module
// or catalog and for a transformer's output, where a path is the author's own.
// internal reports a path into the kernel's or the schema's own workings, which
// names no field of the user.
func Path(path []string, sources, authored bool) (user []string, internal bool) {
	// The output of one matched pair stands at rendered.<pair>.
	if len(path) > 1 && path[0] == "rendered" {
		path = path[2:]
	}
	if len(path) > 0 {
		switch path[0] {
		case "diagnostics", "match", "_demand":
			return nil, true
		}
	}
	root := ""
	if len(path) > 0 {
		root = path[0]
	}
	schema := root == "#module" || root == "unifiedModule"
	switch {
	case authored:
	case schema && len(path) > 1 && path[1] == "#config":
		path = append([]string{ValuesRoot}, path[2:]...)
	case root == "#config":
		path = append([]string{ValuesRoot}, path[1:]...)
	case root == ValuesRoot:
	case sources && len(path) > 0:
		path = append([]string{ValuesRoot}, path...)
	case len(path) == 2 && root == "metadata" && (path[1] == "name" || path[1] == "namespace"):
		path = path[1:]
	case schema:
		path = path[1:]
	}
	if len(path) > 0 && path[0] == "#components" {
		path = append([]string{"components"}, path[1:]...)
	}
	// A hidden field is the module's own working.
	for i, p := range path {
		if strings.HasPrefix(p, "_") {
			return path[:i], i == 0
		}
	}
	return path, false
}
