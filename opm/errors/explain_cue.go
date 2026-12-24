package errors

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	cueerrors "cuelang.org/go/cue/errors"
)

// cueEntry is one error of a CUE error list, read once.
type cueEntry struct {
	path   []string
	format string
	args   []string
	msg    string
	known  []string
	user   []Position
	module []Position
	secret bool
}

func (c *cueEntry) under(prefix []string) bool {
	return len(c.path) >= len(prefix) && slices.Equal(c.path[:len(prefix)], prefix)
}

const disjunctionText = "errors in empty disjunction"

// cue adds the findings of the CUE errors under node. whole is the error the
// caller's branch started at, for a problem that has no field and no place.
func (x *explainer) cue(node, whole error, ctx explainContext) {
	var (
		entries []*cueEntry
		heads   [][]string
	)
	for _, ce := range cueerrors.Errors(node) {
		c := readEntry(ce, ctx)
		if strings.Contains(c.format, disjunctionText) {
			heads = append(heads, c.path)
			continue
		}
		entries = append(entries, c)
	}
	if ctx.output {
		heads = nil
		entries = deepest(entries)
	}
	// Outer disjunctions first, so a nested one joins the outer group.
	slices.SortStableFunc(heads, func(a, b []string) int { return len(a) - len(b) })

	grouped := map[*cueEntry]bool{}
	for _, head := range heads {
		var group []*cueEntry
		for _, c := range entries {
			if !grouped[c] && c.under(head) {
				group = append(group, c)
				grouped[c] = true
			}
		}
		if len(group) > 0 {
			x.disjunction(head, group)
		}
	}
	for _, c := range entries {
		if grouped[c] {
			continue
		}
		f := c.finding()
		if f.Path == "" && len(f.Positions)+len(f.ModulePositions) == 0 && len(entries) == 1 {
			// Only the text around the error says what it is about.
			f.Message = clean(whole.Error())
		}
		x.add(f)
	}
}

// deepest leaves out the entries whose path leads to another entry: they sum
// up what the deeper ones say.
func deepest(entries []*cueEntry) []*cueEntry {
	var out []*cueEntry
	for _, c := range entries {
		if !slices.ContainsFunc(entries, func(o *cueEntry) bool { return len(o.path) > len(c.path) && o.under(c.path) }) {
			out = append(out, c)
		}
	}
	return out
}

// disjunction adds one finding for a field that none of its accepted forms
// takes, however many forms there are.
func (x *explainer) disjunction(head []string, group []*cueEntry) {
	var constraints, conflicts []*cueEntry
	var deeper *cueEntry
	all := Finding{Path: strings.Join(head, ".")}
	secret := false
	for _, c := range group {
		secret = secret || c.secret
		all.Positions = appendPositions(all.Positions, maxPositions, c.user...)
		all.ModulePositions = appendPositions(all.ModulePositions, maxModulePositions, c.module...)
		switch {
		case len(c.path) > len(head):
			if deeper == nil {
				deeper = c
			}
		case strings.HasPrefix(c.format, "invalid value"):
			constraints = append(constraints, c)
		case strings.HasPrefix(c.format, "conflicting values") && len(c.args) >= 2:
			conflicts = append(conflicts, c)
		}
	}
	switch {
	case secret:
		all.Kind, all.Message = FindingWrongType, secretMessage
		if deeper != nil && !slices.ContainsFunc(group, func(c *cueEntry) bool { return len(c.path) == len(head) }) {
			all.Path = strings.Join(deeper.path, ".")
		}
		x.add(all)
	case len(constraints) > 0:
		// The other branches are the defaults the value also differs from.
		for _, c := range constraints {
			x.add(c.finding())
		}
	case len(conflicts) > 0 && deeper == nil:
		all.Kind, all.Message = choiceMessage(conflicts)
		x.add(all)
	case deeper != nil:
		f := deeper.finding()
		all.Kind = FindingWrongType
		all.Message = fmt.Sprintf("matches none of the forms this field accepts (%s: %s)",
			strings.Join(deeper.path[len(head):], "."), f.Message)
		x.add(all)
	default:
		for _, c := range group {
			x.add(c.finding())
		}
	}
}

// choiceMessage words the branches of a disjunction that each conflict with
// the value: the side every branch names is the user's.
func choiceMessage(conflicts []*cueEntry) (FindingKind, string) {
	got := ""
	for _, side := range conflicts[0].args[:2] {
		if isScalar(side) && !slices.ContainsFunc(conflicts, func(c *cueEntry) bool { return c.args[0] != side && c.args[1] != side }) {
			got = side
		}
	}
	if got == "" {
		f := conflicts[0].finding()
		return f.Kind, f.Message
	}
	var wants []string
	gotKind := ""
	for _, c := range conflicts {
		i := 0
		if c.args[0] == got {
			i = 1
		}
		want := c.args[i]
		if len(c.args) == 4 {
			gotKind = c.args[3-i]
			if isCompound(want) {
				want = article(c.args[2+i])
			}
		}
		if !slices.Contains(wants, want) {
			wants = append(wants, want)
		}
	}
	// A type beside one of its values is a default: the type says it all.
	wants = slices.DeleteFunc(wants, func(w string) bool {
		return isScalar(w) && slices.Contains(wants, scalarKind(w))
	})
	subject := cut(got)
	if gotKind != "" {
		subject = gotKind + " " + subject
	}
	if len(wants) > 1 && !slices.ContainsFunc(wants, func(w string) bool { return !isScalar(w) }) {
		return FindingWrongType, fmt.Sprintf("got %s, want one of %s", subject, list(wants, ", "))
	}
	return FindingWrongType, fmt.Sprintf("got %s, want %s", subject, list(wants, " or "))
}

const secretMessage = "wrong value for a secret field (the value is not shown)"

// finding words one CUE error.
func (c *cueEntry) finding() Finding {
	f := Finding{Path: strings.Join(c.path, "."), Positions: c.user, ModulePositions: c.module}
	quotes := len(c.args) > 0
	switch {
	case c.format == "field not allowed" && len(c.path) > 0:
		name := unquoteLabel(c.path[len(c.path)-1])
		f.Kind, f.Message = FindingUnknownField, fmt.Sprintf("the module has no field %q", name)
		if near := nearest(name, c.known); near != "" {
			f.Message += fmt.Sprintf(", did you mean %q?", near)
		}
	case c.format == "field is required but not present":
		f.Kind, f.Message = FindingMissing, "missing value: this field is required"
	case strings.HasPrefix(c.format, "incomplete value") && len(c.args) == 1:
		f.Kind, f.Message = FindingMissing, "missing value"
		switch a := c.args[0]; {
		case f.Path == valuesRoot:
			f.Message = "no values were given"
		case isKind(a) && a != "_":
			f.Message = "missing value, want " + a
		}
	case c.secret && quotes:
		f.Kind, f.Message = FindingWrongType, secretMessage
	case strings.HasPrefix(c.format, "conflicting values") && len(c.args) >= 2:
		f.Kind, f.Message = conflictMessage(c)
	case strings.HasPrefix(c.format, "invalid value") && len(c.args) == 2:
		f.Kind, f.Message = constraintMessage(f.Path, c.args[0], c.args[1])
	default:
		f.Message = c.msg
	}
	return f
}

func conflictMessage(c *cueEntry) (FindingKind, string) {
	a, b := c.args[0], c.args[1]
	mismatched := len(c.args) == 4
	// got is the side that is data when the other side is a type or a
	// constraint of the schema.
	got := -1
	switch {
	case isScalar(a) && !isScalar(b):
		got = 0
	case isScalar(b) && !isScalar(a):
		got = 1
	case isCompound(a) && !isCompound(b):
		got = 0
	case isCompound(b) && !isCompound(a):
		got = 1
	}
	if mismatched && got >= 0 {
		have, want := c.args[got], c.args[1-got]
		subject := c.args[2+got]
		if isScalar(have) {
			subject += " " + cut(have)
		}
		if isCompound(want) {
			want = article(c.args[3-got])
		}
		return FindingWrongType, fmt.Sprintf("got %s, want %s", subject, cut(want))
	}
	msg := fmt.Sprintf("two different values: %s and %s", cut(a), cut(b))
	files := map[string]bool{}
	for _, p := range c.user {
		files[p.File] = true
	}
	if len(files) > 1 {
		msg += " (one values file adds to another and cannot override it)"
	}
	return FindingConflict, msg
}

func constraintMessage(path, value, bound string) (FindingKind, string) {
	if (path == "name" || path == "namespace") && strings.HasPrefix(bound, `=~"^[a-z0-9]`) {
		return FindingPattern, cut(value) + ` is not a valid name: use lowercase letters, digits and "-", and start and end with a letter or a digit`
	}
	if n, ok := argOf(bound, "strings.MaxRunes"); ok {
		return FindingOutOfBounds, fmt.Sprintf("%s is too long, at most %s characters", cut(value), n)
	}
	if n, ok := argOf(bound, "strings.MinRunes"); ok {
		return FindingOutOfBounds, fmt.Sprintf("%s is too short, at least %s characters", cut(value), n)
	}
	switch {
	case strings.HasPrefix(bound, "=~"):
		return FindingPattern, fmt.Sprintf("%s does not match the pattern %s", cut(value), bound[2:])
	case strings.HasPrefix(bound, "!~"):
		return FindingPattern, fmt.Sprintf("%s must not match the pattern %s", cut(value), bound[2:])
	case bound == `!=""`:
		return FindingOutOfBounds, "must not be empty"
	default:
		return FindingOutOfBounds, fmt.Sprintf("%s is out of bounds, want %s", cut(value), cut(bound))
	}
}

func argOf(call, name string) (string, bool) {
	rest, ok := strings.CutPrefix(call, name+"(")
	if !ok {
		return "", false
	}
	return strings.CutSuffix(rest, ")")
}

func readEntry(ce cueerrors.Error, ctx explainContext) *cueEntry {
	format, args := ce.Msg()
	c := &cueEntry{format: format, path: userPath(ce.Path(), ctx.authored)}
	for _, a := range args {
		c.args = append(c.args, fmt.Sprint(a))
	}
	c.msg = entryText(ce)
	if k, ok := ce.(interface{ KnownFields() []string }); ok {
		c.known = k.KnownFields()
	}
	for _, p := range cueerrors.Positions(ce) {
		if !p.IsValid() {
			continue
		}
		pos, ok := userPosition(p.Filename(), p.Line(), p.Column())
		switch {
		case !ok:
		case pos.Module != "":
			c.module = appendPositions(c.module, maxModulePositions, pos)
		default:
			c.user = appendPositions(c.user, maxPositions, pos)
		}
	}
	// A line a message names is the line its position shows.
	if len(c.user) > 0 {
		c.msg = lineLead.ReplaceAllString(c.msg, "")
	}
	c.secret = isSecretPath(c.path, ctx.secrets) || slices.ContainsFunc(c.args, func(a string) bool { return strings.Contains(a, "$opm") })
	if c.secret && len(args) > 0 {
		c.msg = secretMessage
	}
	return c
}

// entryText is the message of ce with the messages of the errors it wraps,
// cleaned and cut.
func entryText(ce cueerrors.Error) string {
	format, args := ce.Msg()
	short := make([]any, len(args))
	for i, a := range args {
		short[i] = a
		if s := fmt.Sprint(a); len([]rune(s)) > maxValue {
			short[i] = cut(s)
		}
	}
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, short...)
	}
	if cause := cueerrors.Unwrap(ce); cause != nil && !strings.Contains(msg, cause.Error()) {
		if msg != "" {
			msg += ": "
		}
		msg += cause.Error()
	}
	return clean(msg)
}

const valuesRoot = "values"

// userPath names a CUE path as the user knows the field.
func userPath(path []string, authored bool) []string {
	// The output of one matched pair stands at rendered.<pair>, and the
	// finding names the pair in other words.
	if len(path) > 2 && path[0] == "rendered" {
		path = path[2:]
	}
	if !authored {
		switch {
		case len(path) >= 2 && path[0] == "#module" && path[1] == "#config":
			return append([]string{valuesRoot}, path[2:]...)
		case len(path) >= 1 && path[0] == "#config":
			return append([]string{valuesRoot}, path[1:]...)
		case len(path) == 2 && path[0] == "metadata" && (path[1] == "name" || path[1] == "namespace"):
			return path[1:]
		case len(path) > 1 && path[0] == "#module":
			path = path[1:]
		}
	}
	if len(path) > 0 && path[0] == "#components" {
		return append([]string{"components"}, path[1:]...)
	}
	return path
}

func isSecretPath(path []string, secrets [][]string) bool {
	if len(path) == 0 || path[0] != valuesRoot {
		return false
	}
	return slices.ContainsFunc(secrets, func(s []string) bool {
		if len(path)-1 < len(s) {
			return false
		}
		for i, want := range s {
			if want != "*" && want != unquoteLabel(path[i+1]) {
				return false
			}
		}
		return true
	})
}

func unquoteLabel(s string) string {
	if u, err := strconv.Unquote(s); err == nil {
		return u
	}
	return s
}
