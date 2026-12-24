package kernel

import (
	"slices"

	"cuelang.org/go/cue"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/token"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/loader"
)

const fieldNotAllowed = "field not allowed"

// ValidateConfigDetailed is the kernel's one validation entry: it compiles an
// ordered slice of [Source] values in the schema's own context, unifies them
// in stack order, runs the closed-schema disallowed-field walk, and asserts
// concreteness on the merged value via [cue.Concrete](true). A single value
// is a one-element slice.
//
// Per-source attribution flows through [token.Pos.Filename]: each source is
// compiled with [cue.Filename](Origin) here, where it meets the schema, so
// every position in the returned error names the source's Origin — see
// [Kernel.LoadSourceFromFile] and [Kernel.LoadSourceFromBytes] for the
// constructors, and [Source] for what a file-backed origin means.
//
// Returns nil when the values satisfy the schema, and an error otherwise; the
// method returns no value, so a caller that needs the merged values reads
// them from the instance it builds. Values that do not satisfy the schema (a
// disallowed field, a type or constraint violation, a field left
// non-concrete) fail with a
// [*oerrors.ConfigValidationError], which wraps the raw CUE error tree
// unchanged: test for it with [errors.As], and walk the returned error via
// [cuelang.org/go/cue/errors.Errors] and
// [cuelang.org/go/cue/errors.Positions], or print it via
// [cuelang.org/go/cue/errors.Print], all of which see through the marker.
// A source that fails to compile or to load is returned as the raw error,
// without the marker. Presentation is outside the kernel's
// contract — frontends own their own formatting. Module-name framing is the
// caller's responsibility — wrap with [fmt.Errorf] if a context prefix is
// required.
//
// Empty sources, a zero schema, or a merged value that does not exist all
// succeed with a nil error — the "no values supplied" path documented across
// the kernel's validation surface.
func (k *Kernel) ValidateConfigDetailed(schema cue.Value, sources []Source) error {
	return validateSources(schema, sources, k.loadOptions(), true)
}

// validateSources compiles sources in the schema's own context, in stack
// order, and hands the values to [validateCompiled]. It backs
// [Kernel.ValidateConfigDetailed]; the acquire and synthesis paths compile
// their sources once for the merge and validate those values through
// [validateCompiled] instead. requireConcrete false still surfaces type
// errors, constraint violations and disallowed fields on the fields that are
// set, but not missing required fields. opts are the load settings a
// file-backed source's load uses ([Kernel.loadOptions]); the zero value
// reads the process environment and lets cue/load build its own registry.
//
// Returns nil when the values are valid and an error otherwise: the raw error
// of a source that does not compile or load, or a
// [*oerrors.ConfigValidationError] around the raw CUE error tree of the
// validation step. Callers wrap with [fmt.Errorf] if they want context
// framing. Empty sources, a zero schema or a merged value that does not
// exist succeed with a nil error.
func validateSources(schema cue.Value, sources []Source, opts loader.Options, requireConcrete bool) error {
	if len(sources) == 0 || !schema.Exists() {
		return nil
	}
	// The sources are compiled in the context that built the schema so the
	// two can unify; Value.Context is deprecated for combining values from
	// different contexts, which is exactly what compiling here avoids.
	values, err := compileSources(schema.Context(), sources, opts) //nolint:staticcheck // the schema's own context is the one the sources must be built in
	if err != nil {
		return markValues(valuesMark{schema: schema, sources: sources}, err)
	}
	if err := validateCompiled(schema, values, requireConcrete); err != nil {
		return markValues(valuesMark{schema: schema, users: values, sources: sources}, &oerrors.ConfigValidationError{Err: err})
	}
	return nil
}

// validateCompiled is the validation step of [validateSources] for values
// already compiled in the schema's context, returning the raw CUE error
// tree without the marker: no values or a zero schema succeed with a nil
// error, anything else goes to [validateValues].
func validateCompiled(schema cue.Value, values []cue.Value, requireConcrete bool) error {
	if len(values) == 0 || !schema.Exists() {
		return nil
	}
	return validateValues(schema, values, requireConcrete)
}

// validateValues unifies values (already compiled in schema's context) in
// stack order and validates the merged value against schema: the
// closed-schema disallowed-field walk first, so a stray field is reported at
// the source's own position, then CUE's own Validate on the unified value,
// with concreteness enforced when requireConcrete is set.
//
// Returns nil when the values are valid and the raw CUE error tree
// otherwise. A merged value that does not exist succeeds with a nil error.
func validateValues(schema cue.Value, values []cue.Value, requireConcrete bool) error {
	merged := unifyValues(values)
	if !merged.Exists() {
		return nil
	}

	acc := walkDisallowed(schema, merged, nil, nil)

	unified := schema.Unify(merged)
	var opts []cue.Option
	if requireConcrete {
		opts = append(opts, cue.Concrete(true))
	}
	if err := unified.Validate(opts...); err != nil {
		for _, ce := range cueerrors.Errors(err) {
			// walkDisallowed already reported every disallowed field at the
			// source's position; CUE's own copy would duplicate it.
			if msg, _ := ce.Msg(); msg == fieldNotAllowed {
				continue
			}
			acc = cueerrors.Append(acc, ce)
		}
	}
	if acc != nil {
		return acc
	}
	return nil
}

// walkDisallowed reports every field of val that schema does not allow, at
// the field's own position. It records the path as selectors, so a label
// that contains dots ("app.kubernetes.io/name") stays one step.
func walkDisallowed(schema, val cue.Value, pathPrefix []cue.Selector, acc cueerrors.Error) cueerrors.Error {
	iter, err := val.Fields(cue.Optional(true))
	if err != nil {
		return acc
	}
	for iter.Next() {
		sel := iter.Selector()
		child := iter.Value()
		fieldPath := append(slices.Clone(pathPrefix), sel)

		if !schema.Allows(sel) {
			acc = cueerrors.Append(acc, &fieldNotAllowedError{pos: child.Pos(), path: fieldPath, schema: schema})
			continue
		}

		// A struct where the schema takes no struct is a wrong type, which
		// CUE reports; its fields are not the mistake.
		if child.IncompleteKind() == cue.StructKind {
			childSchema := schema.LookupPath(cue.MakePath(sel))
			if !childSchema.Exists() && sel.IsString() {
				// An optional field of the schema, or a key a pattern takes.
				childSchema = schema.LookupPath(cue.MakePath(sel.Optional()))
			}
			if !childSchema.Exists() || childSchema.IncompleteKind()&cue.StructKind == 0 {
				continue
			}
			acc = walkDisallowed(childSchema, child, fieldPath, acc)
		}
	}
	return acc
}

type fieldNotAllowedError struct {
	pos  token.Pos
	path []cue.Selector
	// schema is the struct that does not allow the field.
	schema cue.Value
}

// KnownFields names the fields the schema has where the refused field
// stands, the ones of every branch of a disjunction included.
// [oerrors.Explain] suggests the nearest one.
func (e *fieldNotAllowedError) KnownFields() []string {
	var names []string
	collectFields(e.schema, 0, &names)
	return names
}

// collectFields appends the names of the regular and optional fields of v.
func collectFields(v cue.Value, depth int, names *[]string) {
	if op, args := v.Expr(); op == cue.OrOp && depth < secretDepth {
		for _, a := range args {
			collectFields(a, depth+1, names)
		}
		return
	}
	iter, err := v.Fields(cue.Optional(true))
	if err != nil {
		return
	}
	for iter.Next() {
		if sel := iter.Selector(); sel.IsString() && !slices.Contains(*names, sel.Unquoted()) {
			*names = append(*names, sel.Unquoted())
		}
	}
}

func (e *fieldNotAllowedError) Position() token.Pos         { return e.pos }
func (e *fieldNotAllowedError) InputPositions() []token.Pos { return nil }
func (e *fieldNotAllowedError) Error() string               { return fieldNotAllowed }

// Path returns "values" followed by one segment per selector, each in CUE's
// selector form (a definition as #name, a plain label bare, a label that
// needs quoting quoted), with the schema's leading #module #config steps
// omitted. A dotted label is one segment, so joining with "." gives the
// field's dotted path.
func (e *fieldNotAllowedError) Path() []string {
	out := []string{"values"}
	for _, sel := range trimSchemaPrefix(e.path) {
		out = append(out, sel.String())
	}
	return out
}
func (e *fieldNotAllowedError) Msg() (msg string, args []any) {
	return fieldNotAllowed, nil
}

// trimSchemaPrefix drops a leading #module #config pair, or a leading
// #config, comparing whole selectors. It is defensive: walkDisallowed iterates
// regular and optional fields only, which yields no definitions, so no path it
// builds starts with either selector today. The config-validation spec still
// requires the omission, so keep it until that clause goes.
func trimSchemaPrefix(path []cue.Selector) []cue.Selector {
	if len(path) >= 2 && path[0].String() == "#module" && path[1].String() == "#config" {
		return path[2:]
	}
	if len(path) >= 1 && path[0].String() == "#config" {
		return path[1:]
	}
	return path
}
