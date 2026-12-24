package kernel

import (
	"slices"

	"cuelang.org/go/cue"

	"github.com/open-platform-model/library/opm/internal/corepath"
	"github.com/open-platform-model/library/opm/internal/diaghint"
	"github.com/open-platform-model/library/opm/schema"
)

// secretDepth bounds the walk of a #config for secret fields, so a
// self-referencing schema ends.
const secretDepth = 12

// secretPath is the field that marks a schema as a secret.
var secretPath = cue.MakePath(cue.Str("$opm"))

// markSecrets returns err, marked with the secret fields of configSchema when
// it has any, so that [oerrors.Explain] prints no value of one. A nil err and
// a schema with no secret field leave err as it is.
func markSecrets(configSchema cue.Value, err error) error {
	if err == nil || !configSchema.Exists() {
		return err
	}
	var paths [][]string
	findSecrets(configSchema, nil, &paths)
	if len(paths) == 0 {
		return err
	}
	return &diaghint.Secret{Err: err, Paths: paths}
}

// configOf is the #config of the module an instance spec is built on.
func configOf(spec cue.Value) cue.Value {
	return spec.LookupPath(schema.Module).LookupPath(corepath.Config)
}

// isSecret reports whether v, or one branch of the disjunction v is, carries
// the secret mark.
func isSecret(v cue.Value, depth int) bool {
	if s, err := v.LookupPath(secretPath).String(); err == nil && s == "secret" {
		return true
	}
	op, args := v.Expr()
	if (op == cue.OrOp || op == cue.AndOp) && depth < secretDepth {
		return slices.ContainsFunc(args, func(a cue.Value) bool { return isSecret(a, depth+1) })
	}
	return false
}

// findSecrets appends to paths every secret field at or below v.
func findSecrets(v cue.Value, path []string, paths *[][]string) {
	if isSecret(v, 0) {
		*paths = append(*paths, slices.Clone(path))
		return
	}
	if len(path) >= secretDepth {
		return
	}
	if op, args := v.Expr(); op == cue.OrOp {
		for _, a := range args {
			findSecrets(a, path, paths)
		}
		return
	}
	if iter, err := v.Fields(cue.Optional(true)); err == nil {
		for iter.Next() {
			// A selector of an optional field prints with "?", so take the name.
			if sel := iter.Selector(); sel.IsString() {
				findSecrets(iter.Value(), append(slices.Clone(path), sel.Unquoted()), paths)
			}
		}
	}
	for _, sel := range []cue.Selector{cue.AnyString, cue.AnyIndex} {
		if elem := v.LookupPath(cue.MakePath(sel)); elem.Exists() {
			findSecrets(elem, append(slices.Clone(path), "*"), paths)
		}
	}
}
