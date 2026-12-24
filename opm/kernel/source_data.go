package kernel

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/token"
	"cuelang.org/go/encoding/json"
	"cuelang.org/go/encoding/yaml"

	"github.com/open-platform-model/library/opm/internal/corepath"
)

// sourceFormat is how a file-backed source's Data is read, decided by the
// extension of its Origin.
type sourceFormat int

const (
	formatCUE sourceFormat = iota
	formatJSON
	formatYAML
	formatUnsupported
)

// formatOf returns the format of the values file at path. The .json, .yaml
// and .yml extensions match in any case; .cue matches as written, which is
// the only spelling cue/load accepts.
func formatOf(path string) sourceFormat {
	ext := filepath.Ext(path)
	switch {
	case ext == ".cue":
		return formatCUE
	case strings.EqualFold(ext, ".json"):
		return formatJSON
	case strings.EqualFold(ext, ".yaml"), strings.EqualFold(ext, ".yml"):
		return formatYAML
	default:
		return formatUnsupported
	}
}

// unsupportedFormat refuses a values file the kernel cannot read. Loading it
// would apply none of its content.
func unsupportedFormat(path string) error {
	ext := filepath.Ext(path)
	if ext == "" {
		return fmt.Errorf("values file %q: no file extension; a values file is .cue, .json, .yaml or .yml", path)
	}
	return fmt.Errorf("values file %q: unsupported file extension %q; a values file is .cue, .json, .yaml or .yml", path, ext)
}

// decodeData builds the JSON or YAML document of s in ctx, as data: every
// string stays a string and nothing is resolved. Every position names
// s.Origin. A document with no content is the zero value ("no values
// supplied"). The top level must be a map, and a map that holds a `values`
// field holds nothing else.
func decodeData(ctx *cue.Context, s Source, format sourceFormat) (cue.Value, error) {
	v, err := buildData(ctx, s, format)
	if err != nil {
		return cue.Value{}, fmt.Errorf("values file %q: %w", s.Origin, err)
	}
	return v, nil
}

func buildData(ctx *cue.Context, s Source, format sourceFormat) (cue.Value, error) {
	if len(bytes.TrimSpace(s.Data)) == 0 {
		return cue.Value{}, nil
	}

	var (
		v    cue.Value
		root ast.Node
	)
	if format == formatJSON {
		expr, err := json.Extract(s.Origin, s.Data)
		if err != nil {
			return cue.Value{}, jsonSyntaxError(err)
		}
		root, v = expr, ctx.BuildExpr(expr)
	} else {
		file, err := yaml.Extract(s.Origin, s.Data)
		if err != nil {
			return cue.Value{}, yamlSyntaxError(s, err)
		}
		if isDocumentStream(file) {
			return cue.Value{}, cueerrors.Newf(token.NoPos, "more than one YAML document; a values file holds one")
		}
		root, v = file, ctx.BuildFile(file)
	}

	if err := duplicateKey(root); err != nil {
		return cue.Value{}, err
	}
	if err := v.Err(); err != nil {
		return cue.Value{}, err
	}
	switch kind := v.IncompleteKind(); kind {
	case cue.TopKind:
		// A YAML file of comments only.
		return cue.Value{}, nil
	case cue.StructKind:
	default:
		return cue.Value{}, positioned(v.Pos(), "the top level is %s, not a map", kind)
	}
	if err := besideValues(v); err != nil {
		return cue.Value{}, err
	}
	return v, nil
}

// positioned builds an error at pos whose text names the line.
func positioned(pos token.Pos, format string, args ...any) error {
	if pos.IsValid() {
		format = "line %d: " + format
		args = append([]any{pos.Line()}, args...)
	}
	return cueerrors.Newf(pos, format, args...)
}

// jsonSyntaxError adds the line, which the text of CUE's error leaves out.
func jsonSyntaxError(err error) error {
	if pos := cueerrors.Positions(err); len(pos) > 0 && pos[0].IsValid() {
		return fmt.Errorf("line %d: %w", pos[0].Line(), err)
	}
	return err
}

var yamlErrorLine = regexp.MustCompile(`:(\d+):`)

// yamlSyntaxError gives CUE's YAML error, which carries the line only in its
// text, a position.
func yamlSyntaxError(s Source, err error) error {
	text := err.Error()
	m := yamlErrorLine.FindStringSubmatch(strings.TrimPrefix(text, s.Origin))
	if m == nil {
		return err
	}
	line, convErr := strconv.Atoi(m[1])
	file := token.NewFile(s.Origin, -1, len(s.Data))
	file.SetLinesForContent(s.Data)
	lines := file.Lines()
	if convErr != nil || line < 1 || line > len(lines) {
		return err
	}
	return cueerrors.Newf(file.Pos(lines[line-1], token.NoRelPos), "%s", text)
}

// isDocumentStream reports whether file is CUE's reading of more than one
// YAML document: a list that no bracket or dash in the source opens.
func isDocumentStream(file *ast.File) bool {
	if len(file.Decls) != 1 {
		return false
	}
	embed, ok := file.Decls[0].(*ast.EmbedDecl)
	if !ok {
		return false
	}
	list, ok := embed.Expr.(*ast.ListLit)
	return ok && !list.Lbrack.IsValid()
}

// duplicateKey refuses a map that states one key twice. CUE's decoders keep
// both, and unification reports them only when their values differ.
func duplicateKey(root ast.Node) error {
	var found error
	check := func(decls []ast.Decl) {
		seen := map[string]bool{}
		for _, d := range decls {
			field, ok := d.(*ast.Field)
			if !ok {
				continue
			}
			name, _, err := ast.LabelName(field.Label)
			if err != nil {
				continue
			}
			if seen[name] && found == nil {
				found = positioned(field.Pos(), "duplicate key %q", name)
			}
			seen[name] = true
		}
	}
	ast.Walk(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.File:
			check(x.Decls)
		case *ast.StructLit:
			check(x.Elts)
		}
		return found == nil
	}, nil)
	return found
}

// besideValues refuses fields beside a top-level `values` field: the values
// are what is under `values`, so the other fields would be dropped.
func besideValues(v cue.Value) error {
	if !v.LookupPath(corepath.Values).Exists() {
		return nil
	}
	iter, err := v.Fields()
	if err != nil {
		return err
	}
	var (
		names []string
		pos   token.Pos
	)
	for iter.Next() {
		if isValuesSelector(iter.Selector()) {
			continue
		}
		if len(names) == 0 {
			pos = iter.Value().Pos()
		}
		names = append(names, strconv.Quote(iter.Selector().Unquoted()))
	}
	if len(names) == 0 {
		return nil
	}
	return positioned(pos, `%s beside "values" would be ignored; move it under "values" or remove it`, strings.Join(names, ", "))
}

func isValuesSelector(sel cue.Selector) bool {
	return sel.IsString() && sel.Unquoted() == "values"
}
