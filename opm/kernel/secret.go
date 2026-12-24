package kernel

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/token"

	"github.com/open-platform-model/library/opm/internal/corepath"
	"github.com/open-platform-model/library/opm/internal/diaghint"
	"github.com/open-platform-model/library/opm/schema"
)

// secretDepth bounds the walk of a schema, so a self-referencing one ends.
const secretDepth = 12

// markedFields bounds the fields a mark describes. An explanation lists far
// fewer findings, and a field that is not described shows types only.
const markedFields = 200

// secretPath is the field that marks a schema as a secret.
var secretPath = cue.MakePath(cue.Str("$opm"))

// valuesMark is what [markValues] records about an error.
type valuesMark struct {
	// schema is the #config, the zero value when it is not known.
	schema cue.Value
	// instance is set for a check of the whole instance, whose paths are not
	// all below the values.
	instance bool
	// users are the values of the call, in the context of the error.
	users []cue.Value
	// sources are the values sources of the call.
	sources []Source
}

// markValues returns err, marked with what the kernel knows about the values
// behind it, so that [oerrors.Explain] can say what the user wrote and quote it
// only where the schema shows that it is no secret. A nil err stays nil.
func markValues(mark valuesMark, err error) error {
	if err == nil {
		return nil
	}
	// An absent value adds nothing.
	user := unifyValues(slices.DeleteFunc(slices.Clone(mark.users), func(v cue.Value) bool { return !v.Exists() }))
	fields := map[string]diaghint.Field{}
	for _, ce := range cueerrors.Errors(err) {
		path, internal := diaghint.Path(ce.Path(), !mark.instance, false)
		if internal || len(path) == 0 || path[0] != diaghint.ValuesRoot {
			continue
		}
		key := diaghint.Key(path)
		if _, done := fields[key]; done || len(fields) >= markedFields {
			continue
		}
		rel := path[1:]
		f := diaghint.Field{Quote: mayQuote(mark.schema, rel)}
		f.Schema = schemaText(mark.schema, rel)
		f.Fields = fieldNames(mark.schema, rel)
		f.Hidden = hiddenNames(mark.schema, rel)
		f.Secret = underSecret(mark.schema, rel)
		f.BelowSecret = len(rel) > 0 && underSecret(mark.schema, rel[:len(rel)-1])
		for _, source := range mark.users {
			at := lookupField(source, rel)
			f.Set = f.Set || at.Exists() || at.Source() != nil
			f.Literals = append(f.Literals, writtenLiterals(at, 0)...)
		}
		if v := lookupField(user, rel); v.Exists() && v.Err() == nil {
			f.Kind = v.IncompleteKind().String()
			f.Literal = literalOf(v)
			if pos := v.Pos(); pos.IsValid() {
				f.File, f.Line, f.Column = pos.Filename(), pos.Line(), pos.Column()
			}
		}
		fields[key] = f
	}
	origins := make([]string, 0, len(mark.sources))
	for _, s := range mark.sources {
		origins = append(origins, s.Origin)
	}
	return &diaghint.Values{Err: err, Fields: fields, Bare: !mark.instance, Origins: origins}
}

// literalOf is a plain value as CUE writes it, "" for anything else.
func literalOf(v cue.Value) string {
	if !v.Exists() || v.Err() != nil || v.IncompleteKind()&(cue.StructKind|cue.ListKind) != 0 || !v.IsConcrete() {
		return ""
	}
	return fmt.Sprint(v)
}

// writtenLiterals are the plain values that v is written as, one for each
// declaration that is a literal. A reference, an interpolation and any other
// expression give none, and neither does a file the kernel rendered, whose
// literals are the results of such expressions.
func writtenLiterals(v cue.Value, depth int) []string {
	if written(v.Source()) && !rendered(v.Pos().Filename()) {
		if lit := literalOf(v); lit != "" {
			return []string{lit}
		}
	}
	// Two declarations of one field are one expression of both.
	op, args := v.Expr()
	if op != cue.AndOp || len(args) < 2 || depth >= secretDepth {
		return nil
	}
	var out []string
	for _, a := range args {
		out = append(out, writtenLiterals(a, depth+1)...)
	}
	return out
}

// written reports whether node is a literal, or a field or a list element that
// is one.
func written(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.Field:
		return written(n.Value)
	case *ast.BasicLit:
		return true
	case *ast.UnaryExpr:
		return (n.Op == token.SUB || n.Op == token.ADD) && written(n.X)
	default:
		return false
	}
}

// rendered reports whether file is one the kernel writes from the values.
func rendered(file string) bool {
	return filepath.Base(file) == valuesFileName || strings.Contains(filepath.ToSlash(file), "/opm-synth-instance/")
}

// hiddenNames counts the names at the end of path from the first one that
// stands below a secret and is no field of the secret's schema.
func hiddenNames(config cue.Value, path []string) int {
	found := []cue.Value{config}
	secret := false
	for i, p := range path {
		var next []cue.Value
		for _, v := range found {
			secret = secret || isSecret(v, 0)
			next = append(next, branchChildren(v, diaghint.Unquote(p), 0)...)
		}
		if secret && len(next) == 0 {
			return len(path) - i
		}
		found = next
	}
	return 0
}

// configOf is the #config of the module an instance spec is built on.
func configOf(spec cue.Value) cue.Value {
	return spec.LookupPath(schema.Module).LookupPath(corepath.Config)
}

// lookupField is the value or schema at the path of names below v, the zero
// value when it cannot be told. A name below a list is an index; a name that a
// struct does not declare is looked up through its patterns.
func lookupField(v cue.Value, path []string) cue.Value {
	for _, p := range path {
		v = childOf(v, diaghint.Unquote(p))
		if !v.Exists() {
			break
		}
	}
	return v
}

func childOf(v cue.Value, name string) cue.Value {
	if !v.Exists() {
		return cue.Value{}
	}
	if v.IncompleteKind() == cue.ListKind {
		n, err := strconv.Atoi(name)
		if err != nil {
			return cue.Value{}
		}
		if elem := v.LookupPath(cue.MakePath(cue.Index(n))); elem.Exists() {
			return elem
		}
		return v.LookupPath(cue.MakePath(cue.AnyIndex))
	}
	if child := v.LookupPath(cue.MakePath(cue.Str(name))); child.Exists() {
		return child
	}
	return v.LookupPath(cue.MakePath(cue.Str(name).Optional()))
}

// schemaText is the schema at path as CUE writes it, every branch of a choice
// that declares the field included. It says which words of a message are the
// schema's own; it decides nothing about secrets.
func schemaText(config cue.Value, path []string) string {
	found := []cue.Value{config}
	for _, p := range path {
		var next []cue.Value
		for _, v := range found {
			next = append(next, branchChildren(v, diaghint.Unquote(p), 0)...)
		}
		found = next
	}
	texts := make([]string, 0, len(found))
	for _, v := range found {
		if v.Exists() {
			texts = append(texts, fmt.Sprint(v))
		}
	}
	return strings.Join(texts, " | ")
}

// branchChildren is the field name of v, or of each branch when v is a choice.
func branchChildren(v cue.Value, name string, depth int) []cue.Value {
	if child := childOf(v, name); child.Exists() {
		return []cue.Value{child}
	}
	op, args := v.Expr()
	if op != cue.OrOp && op != cue.AndOp {
		// A reference, such as core.#Secret.
		op, args = cue.Dereference(v).Expr()
	}
	if op != cue.OrOp && op != cue.AndOp || depth >= secretDepth {
		return nil
	}
	var out []cue.Value
	for _, a := range args {
		out = append(out, branchChildren(a, name, depth+1)...)
	}
	return out
}

// fieldNames names the fields the schema declares at path, in its order. It
// gives none when the path is not known, or when the field or anything above
// it is a secret.
func fieldNames(config cue.Value, path []string) []string {
	v := config
	for i := 0; ; i++ {
		if !v.Exists() || isSecret(v, 0) {
			return nil
		}
		if i == len(path) {
			break
		}
		v = childOf(v, diaghint.Unquote(path[i]))
	}
	iter, err := v.Fields(cue.Optional(true))
	if err != nil {
		return nil
	}
	var names []string
	for iter.Next() {
		if sel := iter.Selector(); sel.IsString() && !strings.HasPrefix(sel.Unquoted(), "$") {
			names = append(names, sel.Unquoted())
		}
	}
	return names
}

// underSecret reports whether the field at path, or something above it, is
// marked as a secret, as far as the schema can be followed.
func underSecret(config cue.Value, path []string) bool {
	v := config
	for i := 0; v.Exists(); i++ {
		if isSecret(v, 0) {
			return true
		}
		if i == len(path) {
			break
		}
		v = childOf(v, diaghint.Unquote(path[i]))
	}
	return false
}

// mayQuote reports whether a value of the field at path may be shown: every
// step is known in the schema and is no secret, and the field takes a plain
// value, so that nothing secret stands below it. Every doubt is a no.
func mayQuote(config cue.Value, path []string) bool {
	v := config
	for i := 0; ; i++ {
		if !v.Exists() || isSecret(v, 0) {
			return false
		}
		if i == len(path) {
			break
		}
		v = childOf(v, diaghint.Unquote(path[i]))
	}
	kind := v.IncompleteKind()
	return kind != cue.BottomKind && kind&(cue.StructKind|cue.ListKind) == 0
}

// isSecret reports whether v, or one part of the expression v is, carries the
// secret mark. A reference, such as core.#Secret, is followed.
func isSecret(v cue.Value, depth int) bool {
	if s, err := v.LookupPath(secretPath).String(); err == nil && s == "secret" {
		return true
	}
	if depth >= secretDepth {
		return true
	}
	op, args := v.Expr()
	if op != cue.OrOp && op != cue.AndOp {
		op, args = cue.Dereference(v).Expr()
	}
	if op != cue.OrOp && op != cue.AndOp {
		return false
	}
	return slices.ContainsFunc(args, func(a cue.Value) bool { return isSecret(a, depth+1) })
}
