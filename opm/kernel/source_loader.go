package kernel

import (
	"fmt"
	"os"
	"path/filepath"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
	"cuelang.org/go/cue/parser"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/corepath"
	"github.com/open-platform-model/library/opm/internal/loader"
)

// LoadSourceFromBytes wraps b as a [Source] with Origin origin after checking
// that it parses as CUE (JSON parses as CUE; YAML does not, so a YAML file is
// read with [Kernel.LoadSourceFromFile]). Nothing is evaluated: the kernel compiles the source
// with [cue.Filename](origin) in the context of the operation that uses it,
// so any validation error positions carry origin via [token.Pos.Filename]. A
// caller holding a string passes []byte(s).
//
// Returns an error positioned at origin if b does not parse (the returned
// [Source] is the zero value in that case). A payload that parses but does
// not evaluate, or violates the schema it meets, fails in the operation that
// applies it, positioned at origin.
func (k *Kernel) LoadSourceFromBytes(origin string, b []byte) (Source, error) {
	if err := parseSource(origin, b); err != nil {
		return Source{}, err
	}
	return Source{Origin: origin, Data: b}, nil
}

// LoadSourceFromFile reads a values file from disk and returns a [Source]
// whose Origin is the file's absolute path and whose Data is the file's
// bytes. The extension selects the format: .cue is CUE; .json, .yaml and .yml
// (in any case) are data. A file with any other extension, or none, is
// refused unless it is empty.
//
// A CUE file is checked for syntax and nothing is evaluated here: the
// operation that uses the source loads it through
// [cuelang.org/go/cue/load.Instances] at the file's directory (so imports
// resolve as they do for any CUE file, through the kernel's [WithRegistry]
// mapping like every other kernel load, and never through a mutated process
// environment) and builds it in that operation's own context.
//
// A JSON or YAML file is data: it has no imports, references or constraints,
// a string that looks like CUE stays a string, and an int stays apart from a
// float. It is refused when it holds more than one YAML document, a top level
// that is not a map, a key twice in one map, or a field beside a top-level
// `values` field.
//
// In every format a top-level `values:` field that exists without error is
// unwrapped (OPM values files conventionally wrap their payload in one), so
// the value carried into validation is the inner object. An empty file is "no
// values supplied". Sources unify: a JSON or YAML file that states another
// value than an earlier source conflicts with it, and overrides nothing.
//
// Returns an error if the file cannot be read or is refused, naming the file
// and, where there is one, the line.
func (k *Kernel) LoadSourceFromFile(path string) (Source, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return Source{}, fmt.Errorf("resolving source path: %w", err)
	}
	if _, statErr := os.Stat(absPath); statErr != nil {
		if os.IsNotExist(statErr) {
			return Source{}, fmt.Errorf("values file %q not found", path)
		}
		return Source{}, fmt.Errorf("accessing values file %q: %w", path, statErr)
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		return Source{}, fmt.Errorf("reading values file %q: %w", path, err)
	}
	if err := checkFileSource(Source{Origin: absPath, Data: data}); err != nil {
		return Source{}, err
	}
	return Source{Origin: absPath, Data: data}, nil
}

// checkFileSource is the check [Kernel.LoadSourceFromFile] runs on what it
// read, by the format of the file.
func checkFileSource(s Source) error {
	if len(s.Data) == 0 {
		return nil
	}
	switch format := formatOf(s.Origin); format {
	case formatCUE:
		return parseSource(s.Origin, s.Data)
	case formatJSON, formatYAML:
		_, err := decodeData(cuecontext.New(), s, format)
		return err
	default:
		return unsupportedFormat(s.Origin)
	}
}

// SourceJSON returns the values payload of source as JSON, read the way every
// kernel operation reads it: by its format, with a top-level `values` field
// unwrapped. It is for a frontend that needs one file's values as data, such
// as a merge of its own over recorded values. A source with no values returns
// nil and no error. A payload that is not concrete is an error at the
// source's positions.
func (k *Kernel) SourceJSON(source Source) ([]byte, error) {
	v, err := compileSource(cuecontext.New(), source, k.loadOptions())
	if err != nil || !v.Exists() {
		return nil, err
	}
	out, err := v.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("values source %q: %w", source.Origin, err)
	}
	return out, nil
}

// IgnoredSourceFields returns the regular top-level fields of a CUE source
// that no operation applies: the ones beside a top-level `values` field that
// no other declaration of the file refers to, in file order and in CUE label
// form. Such a file is accepted, so a frontend warns with this list.
// Definitions, hidden fields and optional fields are never listed. A source
// without a `values` field, and a JSON or YAML file (which is refused when it
// holds such a field), returns none.
func (k *Kernel) IgnoredSourceFields(source Source) ([]string, error) {
	v, err := buildSource(cuecontext.New(), source, k.loadOptions())
	if err != nil || !v.Exists() {
		return nil, err
	}
	if values := v.LookupPath(corepath.Values); !values.Exists() || values.Err() != nil {
		return nil, nil
	}
	used, err := referencedFields(source)
	if err != nil {
		return nil, err
	}
	iter, err := v.Fields()
	if err != nil {
		return nil, err
	}
	var ignored []string
	for iter.Next() {
		sel := iter.Selector()
		if isValuesSelector(sel) || (sel.IsString() && used[sel.Unquoted()]) {
			continue
		}
		ignored = append(ignored, sel.String())
	}
	return ignored, nil
}

// referencedFields names the top-level fields of a CUE source that the source
// itself refers to.
func referencedFields(s Source) (map[string]bool, error) {
	file, err := parser.ParseFile(s.Origin, s.Data)
	if err != nil {
		return nil, fmt.Errorf("parsing source %q: %w", s.Origin, err)
	}
	targets := map[ast.Node]bool{}
	ast.Walk(file, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && ident.Node != nil {
			targets[ident.Node] = true
		}
		return true
	}, nil)
	used := map[string]bool{}
	for _, d := range file.Decls {
		if field, ok := d.(*ast.Field); ok && targets[field.Value] {
			if name, _, err := ast.LabelName(field.Label); err == nil {
				used[name] = true
			}
		}
	}
	return used, nil
}

// parseSource checks that data parses as CUE, reporting a syntax error
// positioned at origin. It builds no value.
func parseSource(origin string, data []byte) error {
	if _, err := parser.ParseFile(origin, data); err != nil {
		return fmt.Errorf("parsing source %q: %w", origin, err)
	}
	return nil
}

// compileSource compiles s in ctx ([buildSource]) and unwraps a top-level
// `values:` field that exists without error: OPM values files conventionally
// wrap their payload in one, and the value carried into validation must be
// the inner object so it unifies against the module's #config directly.
func compileSource(ctx *cue.Context, s Source, opts loader.Options) (cue.Value, error) {
	v, err := buildSource(ctx, s, opts)
	if err != nil || !v.Exists() {
		return v, err
	}
	if values := v.LookupPath(corepath.Values); values.Exists() && values.Err() == nil {
		v = values
	}
	return v, nil
}

// buildSource builds the whole document of s in ctx so that every position
// the value carries names s.Origin. A file-backed source (an absolute Origin
// naming an existing file) is read by the format its extension selects
// ([formatOf]): JSON and YAML as data ([decodeData]), and CUE through
// cue/load at the file's directory with Data overlaid at Origin, so its
// imports resolve exactly as they would for the file on disk, through opts:
// the operation's load settings as [Kernel.loadOptions] builds them (the
// kernel's [WithRegistry] mapping and its shared registry client), the zero
// value to read the process environment and let cue/load build its own
// registry. This is the same mapping and client every other load of the
// operation uses, so a values file importing a registry module resolves it
// the way directory acquisition would; the process environment is never
// mutated. A file of any other extension is refused. A source that is not
// file-backed is compiled from Data as CUE with [cue.Filename](Origin),
// whatever its Origin is called, and carries no imports, so opts are unused
// for it.
//
// An empty Data is "no values supplied" and builds to the zero value, which
// every consumer treats as absent. A compile failure is returned as the raw
// CUE error tree, positioned at Origin.
func buildSource(ctx *cue.Context, s Source, opts loader.Options) (cue.Value, error) {
	if len(s.Data) == 0 {
		return cue.Value{}, nil
	}
	var v cue.Value
	if isFileBacked(s.Origin) {
		switch format := formatOf(s.Origin); format {
		case formatCUE:
		case formatJSON, formatYAML:
			return decodeData(ctx, s, format)
		default:
			return cue.Value{}, unsupportedFormat(s.Origin)
		}
		cfg := &load.Config{
			Dir:     filepath.Dir(s.Origin),
			Overlay: map[string]load.Source{s.Origin: load.FromBytes(s.Data)},
			Env:     opts.Env,
			// The caller's registry, else one built from Env.
			Registry: opts.LoadRegistry(),
		}
		instances := load.Instances([]string{filepath.Base(s.Origin)}, cfg)
		if len(instances) == 0 {
			return cue.Value{}, fmt.Errorf("no CUE instances found for %s", s.Origin)
		}
		if instances[0].Err != nil {
			// A values file may import a registry module, so its load
			// error may be a fetch failure; the build error below never is.
			return cue.Value{}, oerrors.Classify(instances[0].Err)
		}
		v = ctx.BuildInstance(instances[0])
	} else {
		v = ctx.CompileBytes(s.Data, cue.Filename(s.Origin))
	}
	if err := v.Err(); err != nil {
		return cue.Value{}, err
	}
	return v, nil
}

// compileSources compiles every source in ctx, in stack order, each
// file-backed one through opts (see [compileSource]).
func compileSources(ctx *cue.Context, sources []Source, opts loader.Options) ([]cue.Value, error) {
	values := make([]cue.Value, 0, len(sources))
	for _, s := range sources {
		v, err := compileSource(ctx, s, opts)
		if err != nil {
			return nil, err
		}
		values = append(values, v)
	}
	return values, nil
}

// unifyValues unifies values in stack order and returns the merged value. A
// zero value contributes nothing, so a stack of absent values merges to the
// zero value — the "no values supplied" path.
func unifyValues(values []cue.Value) cue.Value {
	var merged cue.Value
	for _, v := range values {
		merged = merged.Unify(v)
	}
	return merged
}

// isFileBacked reports whether origin is an absolute path naming an existing
// file, which is what marks a source as loadable at its directory.
func isFileBacked(origin string) bool {
	if !filepath.IsAbs(origin) {
		return false
	}
	info, err := os.Stat(origin)
	return err == nil && !info.IsDir()
}
