package errors

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/token"

	"github.com/open-platform-model/library/opm/internal/diaghint"
)

// cueEntry is one error of a CUE error list, read once.
type cueEntry struct {
	path     []string
	internal bool
	format   string
	args     []string
	msg      string
	known    []string
	user     []Position
	module   []Position
	// field is what the kernel knows about the path.
	field diaghint.Field
	// origins are the files of the values sources.
	origins []string
	// typed is set when the entry is about something the user wrote, where
	// any raw word of it can be a value: no name of it is repeated.
	typed bool
	// open is set for a module or catalog being built, whose code and schema
	// are its author's own: their constants are shown.
	open bool
	// unmet is set for a rule that says how many of its forms have to match,
	// when none does.
	unmet bool
	// rule is the place where that rule is written.
	rule Position
	// oneOf are the fields of which one has to be set to meet that rule.
	oneOf []string
}

// quote reports whether a value of the field may be shown.
func (c *cueEntry) quote() bool { return c.open || c.field.Quote }

// own reports whether value may be shown: the field may be, and the sources
// write that value at it.
func (c *cueEntry) own(value string) bool {
	return c.open || c.quote() && slices.Contains(c.field.Literals, value)
}

// shows reports whether a side of a message is a word of the schema: the name
// of a type, or a text that stands in the schema of the field.
func (c *cueEntry) shows(side string) bool {
	return c.open || isKind(side) || (c.field.Schema != "" && strings.Contains(c.field.Schema, side))
}

// showsBound reports whether a bound can be shown. A bound that holds a text
// can take it from another value of the user, so the text has to stand in the
// schema of the field, or in the schema of an instance name.
func (c *cueEntry) showsBound(bound string) bool {
	if c.open || !strings.Contains(bound, `"`) || bound == `!=""` {
		return true
	}
	// The patterns of an identity are the schema's.
	if path := strings.Join(c.path, "."); path == "name" || path == "namespace" || strings.HasPrefix(path, "metadata.") {
		return true
	}
	return !strings.HasPrefix(bound, "!=") && c.shows(strings.TrimLeft(bound, "=~!<>"))
}

const (
	disjunctionText = "errors in empty disjunction"
	requiredText    = "field is required but not present"
)

// cue adds the findings of the CUE errors under node. whole is the error the
// caller's branch started at, which may say in words what CUE says in paths.
func (x *explainer) cue(node, whole error, ctx explainContext) {
	var (
		entries []*cueEntry
		heads   []*cueEntry
		inside  bool
	)
	for _, ce := range cueerrors.Errors(node) {
		c := readEntry(ce, ctx)
		switch {
		case c.internal:
			inside = true
		case strings.Contains(c.format, disjunctionText):
			heads = append(heads, c)
		default:
			entries = append(entries, c)
		}
	}
	// An error in the kernel's own workings has words around it that name no
	// path of them.
	if inside {
		outer := strings.TrimSuffix(strings.TrimSuffix(whole.Error(), node.Error()), ": ")
		if outer == "" || outer == whole.Error() {
			outer = "the module does not build with these inputs"
		}
		x.add(Finding{Message: clean(outer)})
		return
	}
	entries = oneFieldOf(entries)
	if ctx.output {
		heads = nil
		entries = deepest(entries)
	}
	grouped := x.disjunctions(heads, entries)
	for _, c := range entries {
		if grouped[c] {
			continue
		}
		f := c.finding()
		if f.Path == "" && len(f.Positions)+len(f.ModulePositions) == 0 && len(entries) == 1 {
			// Only the text around the error says what it is about.
			if outer, found := strings.CutSuffix(whole.Error(), node.Error()); found && outer != "" {
				f.Message = clean(outer + f.Message)
			}
		}
		x.add(f)
	}
}

// disjunctions adds the finding of each outermost disjunction and returns the
// entries they took in. A nested one is part of the outer one.
func (x *explainer) disjunctions(heads, entries []*cueEntry) map[*cueEntry]bool {
	isHead := map[string]bool{}
	for _, h := range heads {
		isHead[strings.Join(h.path, "\x00")] = true
	}
	// outermost is the key of the shortest head at or above path.
	outermost := func(path []string) (string, bool) {
		for i := 0; i <= len(path); i++ {
			if key := strings.Join(path[:i], "\x00"); isHead[key] {
				return key, true
			}
		}
		return "", false
	}
	grouped := map[*cueEntry]bool{}
	groups := map[string][]*cueEntry{}
	for _, c := range entries {
		if key, ok := outermost(c.path); ok {
			groups[key] = append(groups[key], c)
			grouped[c] = true
		}
	}
	done := map[string]bool{}
	for _, h := range heads {
		if key, _ := outermost(h.path); key == strings.Join(h.path, "\x00") && !done[key] {
			done[key] = true
			x.disjunction(h, groups[key])
		}
	}
	return grouped
}

// oneFieldOf makes one entry of a rule that wants one of several fields set.
// CUE reports the rule and, apart from it, each field of its forms as
// required. A required field is one of them when it stands right below the
// rule and is reported at the rule's own place.
func oneFieldOf(entries []*cueEntry) []*cueEntry {
	taken := map[*cueEntry]bool{}
	for _, rule := range entries {
		if !rule.unmet {
			continue
		}
		var (
			names []string
			forms []*cueEntry
		)
		for _, c := range entries {
			if c.format == requiredText && len(c.path) == len(rule.path)+1 &&
				slices.Equal(c.path[:len(rule.path)], rule.path) && c.namesPlace(rule.rule) {
				forms = append(forms, c)
				names = append(names, diaghint.Unquote(c.path[len(rule.path)]))
			}
		}
		// One required field alone is not a choice.
		if len(forms) < 2 {
			continue
		}
		rule.oneOf = names
		for _, c := range forms {
			taken[c] = true
		}
	}
	return slices.DeleteFunc(entries, func(c *cueEntry) bool { return taken[c] })
}

// namesPlace reports whether p is one of the places of c: a field of a form is
// required at the place of its rule, a field required by itself is not.
func (c *cueEntry) namesPlace(p Position) bool {
	return p != (Position{}) && (slices.Contains(c.user, p) || slices.Contains(c.module, p))
}

// unmetRule reports whether ce is a rule that wants one of its forms to match
// and that none does.
func unmetRule(ce cueerrors.Error) bool {
	format, args := ce.Msg()
	if !strings.HasPrefix(format, "invalid value") || len(args) != 2 || fmt.Sprint(args[1]) != "matchN" {
		return false
	}
	cause, ok := cueerrors.Unwrap(ce).(cueerrors.Error) //nolint:errorlint // the direct cause says how many matched
	if !ok {
		return false
	}
	format, args = cause.Msg()
	if !strings.HasPrefix(format, "%d matched, expected") || len(args) != 2 || fmt.Sprint(args[0]) != "0" {
		return false
	}
	want := fmt.Sprint(args[1])
	return want == "1" || want == ">=1"
}

// deepest leaves out the entries whose path leads to another entry: they sum
// up what the deeper ones say.
func deepest(entries []*cueEntry) []*cueEntry {
	longer := map[string]bool{}
	for _, c := range entries {
		for i := range c.path {
			longer[strings.Join(c.path[:i], "\x00")] = true
		}
	}
	var out []*cueEntry
	for _, c := range entries {
		if !longer[strings.Join(c.path, "\x00")] {
			out = append(out, c)
		}
	}
	return out
}

const noForm = "matches none of the forms this field accepts"

// disjunction adds one finding for a field that none of its accepted forms
// takes, however many forms there are. It says more than that only when the
// errors of the branches leave no doubt.
func (x *explainer) disjunction(head *cueEntry, group []*cueEntry) {
	all := Finding{Kind: FindingWrongType, Path: strings.Join(head.path, "."), Message: noForm}
	var (
		constraints, conflicts, here []*cueEntry
		deeper                       []*cueEntry
		paths                        = map[string]bool{}
	)
	for _, c := range group {
		all.Positions = appendPositions(all.Positions, maxPositions, c.user...)
		all.ModulePositions = appendPositions(all.ModulePositions, maxModulePositions, c.module...)
		if len(c.path) > len(head.path) {
			deeper = append(deeper, c)
			paths[strings.Join(c.path, ".")] = true
			continue
		}
		here = append(here, c)
		switch {
		case strings.HasPrefix(c.format, "invalid value") && len(c.args) == 2:
			constraints = append(constraints, c)
		case strings.HasPrefix(c.format, "conflicting values") && len(c.args) >= 2:
			conflicts = append(conflicts, c)
		}
	}
	all.Positions = valueFirst(all.Positions, head.field, head.origins)
	for _, c := range conflicts {
		// The schema is known and the user's values give no one value, and the
		// conflict has no place in a module: the user's own values differ.
		if head.field.Schema != "" && head.field.Kind == "" && len(c.module) == 0 && len(c.user) > 1 {
			x.add(c.finding())
			return
		}
	}
	switch {
	case len(deeper) > 0:
		// With one failing field, what it says about its form is certain.
		if len(paths) == 1 {
			if msg, ok := refusedByAll(deeper); ok {
				all.Message = fmt.Sprintf("%s; one form fails at %s: %s",
					noForm, strings.Join(deeper[0].path[len(head.path):], "."), msg)
				break
			}
			// What one form does not have, another form may: name no
			// field of the module.
			one := *deeper[0]
			one.known = nil
			f := one.finding()
			all.Message = fmt.Sprintf("%s; one form fails at %s: %s",
				noForm, strings.Join(deeper[0].path[len(head.path):], "."), f.Message)
		}
	case len(here) > 0 && len(constraints)+len(conflicts) == len(here):
		if kind, msg, ok := choiceMessage(head, constraints, conflicts); ok {
			all.Kind, all.Message = kind, named(msg, head.field)
		} else if arms := componentArms(head, constraints, conflicts); len(arms) > 0 {
			all.Message = fmt.Sprintf("%s, want one of %s", noForm, list(arms, ", "))
		}
	case len(here) == 1:
		f := here[0].finding()
		all.Kind, all.Message = f.Kind, f.Message
	case len(here) > 0 && !slices.ContainsFunc(here, func(c *cueEntry) bool { return !strings.HasPrefix(c.format, "incomplete value") }):
		all.Kind, all.Message = FindingMissing, "missing value"
	}
	x.add(all)
}

// commonSide is the one plain value that every branch of a choice conflicts
// with, the zero Field when that leaves a doubt. It is for a module's own code,
// where no kernel says what was written.
func commonSide(conflicts []*cueEntry) diaghint.Field {
	if len(conflicts) < 2 {
		return diaghint.Field{}
	}
	var common []string
	for _, side := range conflicts[0].args[:2] {
		if isScalar(side) && !slices.ContainsFunc(conflicts, func(c *cueEntry) bool { return c.args[0] != side && c.args[1] != side }) {
			common = append(common, side)
		}
	}
	if len(common) != 1 {
		return diaghint.Field{}
	}
	return diaghint.Field{Kind: scalarKind(common[0]), Literal: common[0], Literals: common}
}

// componentArms are the constants of a choice in a component that refuses one
// plain value, for an error that carries nothing of the kernel's knowledge.
// Every branch conflicts with that value, which is not returned; the other
// sides are the choices of the module or its catalog. It is nil when that
// leaves a doubt.
func componentArms(head *cueEntry, constraints, conflicts []*cueEntry) []string {
	if len(constraints) > 0 || head.field.Kind != "" || head.field.Secret ||
		len(head.path) == 0 || strings.TrimPrefix(head.path[0], "#") != "components" {
		return nil
	}
	common := commonSide(conflicts).Literal
	if common == "" {
		return nil
	}
	var arms []string
	for _, c := range conflicts {
		for _, side := range c.args[:2] {
			if side == common {
				continue
			}
			if !isScalar(side) {
				return nil
			}
			if !slices.Contains(arms, side) {
				arms = append(arms, side)
			}
		}
	}
	return arms
}

// refusedByAll words one field that several forms of a choice refuse, such as
// the field that tells the forms apart: it names what the forms want.
func refusedByAll(conflicts []*cueEntry) (string, bool) {
	if len(conflicts) < 2 || slices.ContainsFunc(conflicts, func(c *cueEntry) bool {
		return !strings.HasPrefix(c.format, "conflicting values") || len(c.args) < 2
	}) {
		return "", false
	}
	_, msg, ok := choiceMessage(conflicts[0], nil, conflicts)
	return msg, ok
}

// choiceMessage words branches that each refuse the one value at head. ok is
// false when it cannot be told which side of a conflict is the user's.
func choiceMessage(head *cueEntry, constraints, conflicts []*cueEntry) (FindingKind, string, bool) {
	var wants []string
	want := func(w string) {
		if !slices.Contains(wants, w) {
			wants = append(wants, w)
		}
	}
	got := head.field
	if head.open && got.Kind == "" {
		got = commonSide(conflicts)
	}
	// CUE does not report every form. A form that takes a value of this
	// kind, and has no error here, would be missing from the sentence.
	takes := got.Kind == "struct" && strings.Contains(got.Schema, "{") || got.Kind == "list" && strings.Contains(got.Schema, "[")
	for _, c := range conflicts {
		i, ok := userSide(c, got)
		if !ok {
			return "", "", false
		}
		other := c.args[1-i]
		switch {
		case len(c.args) == 4 && (isCompound(other) || other == "null"):
			other = withArticle(c.args[3-i])
		case !c.shows(other):
			return "", "", false
		}
		want(other)
	}
	for _, c := range constraints {
		if !c.showsBound(c.args[1]) {
			return "", "", false
		}
		want(boundText(c.args[1]))
	}
	// A constant that a type or a bound of the list takes is a default.
	wants = slices.DeleteFunc(wants, func(w string) bool {
		if !isScalar(w) || w == "null" {
			return false
		}
		return slices.ContainsFunc(wants, func(o string) bool {
			return o == scalarKind(w) || o == withArticle(scalarKind(w)) || satisfies(w, o)
		})
	})
	if len(wants) == 0 || takes && !slices.Contains(wants, withArticle(got.Kind)) {
		return "", "", false
	}
	// The bound of one branch says it best when nothing else is left.
	if len(constraints) > 0 && len(wants) == 1 && wants[0] == boundText(constraints[0].args[1]) {
		f := constraints[0].finding()
		return f.Kind, f.Message, true
	}
	if len(constraints) > 0 {
		subject := "the value"
		if value := constraints[0].args[0]; head.quote() && slices.Contains(head.field.Literals, value) {
			subject = cut(value)
		}
		outside := "is not accepted"
		if !slices.ContainsFunc(wants, func(w string) bool { return !strings.HasPrefix(w, "<") && !strings.HasPrefix(w, ">") }) {
			outside = "is out of bounds"
		}
		return FindingOutOfBounds, fmt.Sprintf("%s %s, want %s", subject, outside, orList(wants)), true
	}
	if got.Kind == "" {
		return "", "", false
	}
	subject := describe(got, head.quote())
	if len(wants) > 1 && !slices.ContainsFunc(wants, func(w string) bool { return !isScalar(w) }) {
		return FindingWrongType, fmt.Sprintf("got %s, want one of %s", subject, list(wants, ", ")), true
	}
	return FindingWrongType, fmt.Sprintf("got %s, want %s", subject, orList(wants)), true
}

// userSide tells which of the two values of a conflict is the user's, by its
// kind and then by its text.
func userSide(c *cueEntry, got diaghint.Field) (int, bool) {
	if got.Kind == "" {
		return 0, false
	}
	if len(c.args) == 4 && c.args[2] != c.args[3] {
		switch got.Kind {
		case c.args[2]:
			return 0, true
		case c.args[3]:
			return 1, true
		}
		return 0, false
	}
	switch {
	case got.Literal == "" || c.args[0] == c.args[1]:
		return 0, false
	case c.args[0] == got.Literal:
		return 0, true
	case c.args[1] == got.Literal:
		return 1, true
	}
	return 0, false
}

// describe is the user's value in words: the kind, and the value when it may
// be shown.
func describe(f diaghint.Field, quote bool) string {
	quote = quote && slices.Contains(f.Literals, f.Literal)
	switch {
	case f.Kind == "null":
		return "null"
	case quote && f.Literal != "":
		return f.Kind + " " + cut(f.Literal)
	default:
		return withArticle(f.Kind)
	}
}

// finding words one CUE error that stands alone.
func (c *cueEntry) finding() Finding {
	f := Finding{Path: strings.Join(c.path, "."), Positions: valueFirst(c.user, c.field, c.origins), ModulePositions: c.module}
	switch {
	case len(c.oneOf) > 0:
		f.Kind, f.Message = FindingMissing, "missing value: set one of "+list(c.oneOf, ", ")
	case strings.HasPrefix(c.format, "parse error") && slices.ContainsFunc(c.args, func(a string) bool {
		return strings.HasPrefix(a, "illegal number start")
	}):
		f.Message = "this number cannot be read: it may be too large"
	// The merge of a YAML or JSON file knows no schema, so a key that stands
	// below a secret cannot be told from another one.
	case strings.Contains(c.format, "duplicate key"):
		f.Message = "the same key is written twice here"
	case c.typed && !safeFormat(c.format):
		switch {
		case strings.HasPrefix(c.format, "reference "):
			f.Message = notAValue
		case strings.HasPrefix(c.format, "unreferenced "):
			f.Message = "nothing uses this name: remove it, or use it"
		default:
			f.Message = "this expression gives no value"
		}
	case c.format == "field not allowed" && c.field.Hidden > 0:
		f.Kind, f.Message = FindingUnknownField, "holds a field that is not allowed here"
	case c.format == "field not allowed" && len(c.path) > 0:
		name := diaghint.Unquote(c.path[len(c.path)-1])
		f.Kind, f.Message = FindingUnknownField, fmt.Sprintf("the field %q is not allowed here", name)
		if len(c.known) > 0 && c.path[0] == diaghint.ValuesRoot {
			f.Message = fmt.Sprintf("the module has no field %q", name)
			if near := nearest(name, c.known); near != "" {
				f.Message += fmt.Sprintf(", did you mean %q?", near)
			}
		}
	case c.format == requiredText:
		f.Kind, f.Message = FindingMissing, "missing value: this field is required"
	case strings.HasPrefix(c.format, "incomplete value") && len(c.args) == 1:
		f.Kind, f.Message = FindingMissing, missingMessage(f.Path, c.args[0])
	case strings.HasPrefix(c.format, "incompatible list lengths"):
		f.Kind, f.Message = FindingWrongType, "the list has the wrong number of items"
	case strings.HasPrefix(c.format, "conflicting values") && len(c.args) >= 2:
		f.Kind, f.Message = c.conflictMessage()
	case strings.HasPrefix(c.format, "invalid value") && len(c.args) == 2:
		f.Kind, f.Message = c.constraintMessage()
	default:
		f.Message = c.msg
	}
	f.Message = named(f.Message, c.field)
	return f
}

var formKey = regexp.MustCompile(`(?:^|[{,]\s*)([A-Za-z][\w-]*)[!]?:`)

// missingMessage words a value that nothing sets. For a choice of groups it
// names the fields of each form, which are words of the schema.
func missingMessage(path, want string) string {
	switch {
	case path == diaghint.ValuesRoot:
		return "no values were given"
	case want == "struct":
		return "missing value, want " + group
	case isKind(want) && want != "_":
		return "missing value, want " + want
	}
	var forms []string
	for _, form := range strings.Split(want, " | ") {
		var keys []string
		for _, m := range formKey.FindAllStringSubmatch(form, -1) {
			keys = append(keys, m[1])
		}
		if len(keys) > 0 {
			forms = append(forms, strings.Join(keys, " and "))
		}
	}
	if len(forms) > 1 {
		return "missing value: set " + strings.Join(forms, ", or ")
	}
	return "missing value"
}

// conflictMessage words two values that do not fit together. It names the
// user's side only when the kernel said what the user wrote.
func (c *cueEntry) conflictMessage() (FindingKind, string) {
	a, b := c.args[0], c.args[1]
	if i, ok := userSide(c, c.field); ok {
		want := c.args[1-i]
		if len(c.args) == 4 && isCompound(want) {
			want = withArticle(c.args[3-i])
		} else if !c.shows(want) {
			want = ""
		}
		if want != "" {
			return FindingWrongType, fmt.Sprintf("got %s, want %s", describe(c.field, c.quote()), cut(want))
		}
	}
	var msg string
	switch {
	case (c.own(a) || c.quote() && c.shows(a)) && (c.own(b) || c.quote() && c.shows(b)):
		msg = fmt.Sprintf("two different values: %s and %s", cut(a), cut(b))
	case len(c.args) == 4 && c.args[2] != c.args[3]:
		msg = fmt.Sprintf("two different values: %s and %s", withArticle(c.args[2]), withArticle(c.args[3]))
	case scalarKind(a) != "" && scalarKind(a) == scalarKind(b):
		msg = "two different values of type " + scalarKind(a)
	default:
		msg = "two different values"
	}
	// Two values sources, or a source and the instance's own file when the
	// kernel knows that the user's values give no one value.
	own := c.field.Schema != "" && c.field.Kind == ""
	files, sources := map[string]bool{}, 0
	for _, p := range c.user {
		isSource := slices.Contains(c.origins, p.File)
		if (isSource || own) && !files[p.File] {
			files[p.File] = true
			if isSource {
				sources++
			}
		}
	}
	if len(files) > 1 && sources > 0 {
		msg += " (one values file adds to another and cannot override it)"
	}
	return FindingConflict, msg
}

func (c *cueEntry) constraintMessage() (FindingKind, string) {
	value, bound := c.args[0], c.args[1]
	path := strings.Join(c.path, ".")
	identity := path == "name" || path == "namespace"
	subject := "the value"
	if c.own(value) || identity {
		subject = cut(value)
	}
	if !c.showsBound(bound) {
		return FindingOutOfBounds, "the value is not allowed"
	}
	if identity && strings.HasPrefix(bound, `=~"^[a-z0-9]`) {
		return FindingPattern, subject + ` is not a valid name: use lowercase letters, digits and "-", and start and end with a letter or a digit`
	}
	if n, ok := argOf(bound, "strings.MaxRunes"); ok {
		return FindingOutOfBounds, fmt.Sprintf("%s is too long, at most %s characters", subject, n)
	}
	if n, ok := argOf(bound, "strings.MinRunes"); ok {
		return FindingOutOfBounds, fmt.Sprintf("%s is too short, at least %s characters", subject, n)
	}
	switch {
	case bound == "matchN" || strings.HasPrefix(bound, "matchN("):
		return FindingOutOfBounds, subject + " does not meet the rules of this field"
	case strings.HasPrefix(bound, "=~"):
		return FindingPattern, patternMessage(subject, bound[2:])
	case strings.HasPrefix(bound, "!~"):
		return FindingPattern, fmt.Sprintf("%s must not match the pattern %s", subject, bound[2:])
	case bound == `!=""`:
		return FindingOutOfBounds, "must not be empty"
	default:
		return FindingOutOfBounds, fmt.Sprintf("%s is out of bounds, want %s", subject, cut(bound))
	}
}

// patternMessage words a failed pattern. The patterns of a module's identity
// are said as the form they want.
func patternMessage(subject, pattern string) string {
	switch {
	case strings.HasPrefix(pattern, `"^\\d+\\.\\d+\\.\\d+`):
		return subject + " is not a valid version: want the form 1.2.3, without a leading v"
	case strings.HasSuffix(pattern, `@v[0-9]+$"`):
		return subject + " is not a valid module path: want the form example.com/modules/name@v0"
	}
	return subject + " does not match the pattern " + pattern
}

// boundText is a bound as one of the accepted forms of a choice.
func boundText(bound string) string {
	if strings.HasPrefix(bound, "=~") {
		return "a match of " + bound[2:]
	}
	return bound
}

// satisfies reports whether the number constant is inside the bound.
func satisfies(constant, bound string) bool {
	if pattern, ok := strings.CutPrefix(bound, "a match of "); ok {
		re, err1 := strconv.Unquote(pattern)
		s, err2 := strconv.Unquote(constant)
		if err1 != nil || err2 != nil {
			return false
		}
		matched, err := regexp.MatchString(re, s)
		return err == nil && matched
	}
	for _, op := range []string{"<=", ">=", "<", ">"} {
		rest, ok := strings.CutPrefix(bound, op)
		if !ok {
			continue
		}
		limit, err1 := strconv.ParseFloat(rest, 64)
		n, err2 := strconv.ParseFloat(constant, 64)
		if err1 != nil || err2 != nil {
			return false
		}
		switch op {
		case "<=":
			return n <= limit
		case ">=":
			return n >= limit
		case "<":
			return n < limit
		default:
			return n > limit
		}
	}
	return false
}

func argOf(call, name string) (string, bool) {
	rest, ok := strings.CutPrefix(call, name+"(")
	if !ok {
		return "", false
	}
	return strings.CutSuffix(rest, ")")
}

// valueFirst orders the places in the user's files: the user's value, then
// the places in values sources, then the others, and among those a place at
// the start of a line, which is a whole declaration, comes last.
func valueFirst(positions []Position, f diaghint.Field, origins []string) []Position {
	rank := func(p Position) int {
		switch {
		case p.File == f.File && p.Line == f.Line && p.Column == f.Column:
			return 0
		case slices.Contains(origins, p.File):
			return 1
		case p.Column > 1:
			return 2
		default:
			return 3
		}
	}
	out := slices.Clone(positions)
	if at, ok := userPosition(f.File, f.Line, f.Column); f.File != "" && ok && at.Module == "" && !slices.Contains(out, at) {
		out = append(out, at)
	}
	slices.SortStableFunc(out, func(a, b Position) int { return rank(a) - rank(b) })
	if len(out) > maxPositions {
		out = out[:maxPositions]
	}
	return out
}

const notAValue = "this is no value and no known name: put text in quotes, or check the name"

// safeFormat reports whether a CUE message of this format repeats no word of
// what was typed, once entryText has sorted its arguments: the formats this
// package words itself, a parser's, and the ones that name a package or a key.
func safeFormat(format string) bool {
	if format == "%s" || format == "%v" || !strings.Contains(format, "%") {
		return true
	}
	return slices.ContainsFunc([]string{
		"incomplete value", "incompatible list lengths", "conflicting values", "invalid value",
		"expected", "missing", "string literal", "illegal", "package", "import", "duplicate key",
		"beside \"values\"", "the top level", "line %d", "invalid JSON",
	}, func(s string) bool { return strings.Contains(format, s) })
}

func readEntry(ce cueerrors.Error, ctx explainContext) *cueEntry {
	format, args := ce.Msg()
	c := &cueEntry{format: format, origins: ctx.origins, unmet: unmetRule(ce)}
	c.path, c.internal = diaghint.Path(ce.Path(), ctx.sources, ctx.authored)
	field, known := ctx.fields[diaghint.Key(c.path)]
	// Two declarations of the module's #config that differ are no value of
	// the user: the path stays the author's.
	root := ""
	if p := ce.Path(); len(p) > 0 {
		root = p[0]
	}
	if known && !field.Set && strings.HasPrefix(format, "conflicting values") &&
		(root == "#config" || root == "#module") && !inSources(ce, ctx.origins) {
		c.path = append([]string{"#config"}, c.path[1:]...)
	}
	c.field = field
	// A name the user wrote below a secret is not part of the path.
	if field.Hidden > 0 && field.Hidden < len(c.path) {
		c.path = c.path[:len(c.path)-field.Hidden]
	}
	for _, a := range args {
		c.args = append(c.args, fmt.Sprint(a))
	}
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
	if at := ce.Position(); c.unmet && at.IsValid() {
		c.rule, _ = userPosition(at.Filename(), at.Line(), at.Column())
	}
	first := ""
	if len(c.path) > 0 {
		first = c.path[0]
	}
	c.open = ctx.authored && !ctx.output && first != "" && first != "debugValues"
	c.typed = !ctx.output && (first == diaghint.ValuesRoot || first == "debugValues" ||
		!ctx.authored && len(c.user) > 0)
	// A mistake that stands in a schema is the author's, and keeps its names.
	if first != "debugValues" && inSchema(ce, root, ctx.origins) {
		c.typed = false
	}
	c.msg = entryText(ce, c.quote() || (len(c.path) == 0 && !strings.Contains(format, "value")))
	// A line a message names is the line its position shows.
	if len(c.user) > 0 {
		c.msg = lineLead.ReplaceAllString(c.msg, "")
	}
	return c
}

// inSources reports whether a position of ce is in a values source.
func inSources(ce cueerrors.Error, origins []string) bool {
	return slices.ContainsFunc(cueerrors.Positions(ce), func(p token.Pos) bool {
		return p.IsValid() && slices.Contains(origins, p.Filename())
	})
}

// inSchema reports whether the first place of ce is in a module's schema: a
// file of a published module, or a definition outside the values sources.
func inSchema(ce cueerrors.Error, root string, origins []string) bool {
	p := ce.Position()
	if !p.IsValid() {
		all := cueerrors.Positions(ce)
		if len(all) == 0 {
			return false
		}
		p = all[0]
	}
	if at, ok := userPosition(p.Filename(), p.Line(), p.Column()); ok && at.Module != "" {
		return true
	}
	return (strings.HasPrefix(root, "#") || root == "unifiedModule") && !slices.Contains(origins, p.Filename())
}

// namingFormats hold names of files, packages and fields, never a value.
var namingFormats = []string{"package", "import", "duplicate key", "beside \"values\"", "reference", "undefined field"}

// verbs matches a formatting verb, "%%" excluded.
var verbs = regexp.MustCompile(`%[-+# 0-9.*]*[a-zA-Z]`)

// namesThings reports whether a text built elsewhere quotes the name of a
// package or a file.
func namesThings(msg string) bool {
	return strings.Contains(msg, "cannot find package") || strings.Contains(msg, "cannot find module") || strings.Contains(msg, " for file ")
}

// ruleWord reports whether the argument at i of a CUE message is a word of the
// rule and no value of the user: the name of a function, a count, or a bound
// that holds no text.
func ruleWord(format string, i int, s string) bool {
	switch {
	case strings.HasPrefix(format, "error in call to"):
		return i == 0
	case strings.Contains(format, disjunctionText):
		return true
	case strings.HasPrefix(format, "invalid value"):
		return i == 1 && !strings.Contains(s, `"`)
	}
	return false
}

// entryText is the message of ce with the messages of the errors it wraps,
// cleaned and cut. An argument that can be a value of the user is left out
// unless quote is set.
func entryText(ce cueerrors.Error, quote bool) string {
	format, args := ce.Msg()
	named := slices.ContainsFunc(namingFormats, func(s string) bool { return strings.Contains(format, s) })
	shown := make([]any, len(args))
	for i, a := range args {
		shown[i] = a
		s := fmt.Sprint(a)
		switch {
		// The whole message as one argument: a decoder's own text.
		case format == "%s" || format == "%v":
		case !quote && !named && !isKind(s) && !ruleWord(format, i, s):
			shown[i] = "(not shown)"
		case len([]rune(s)) > maxValue && isValueText(s):
			shown[i] = cut(s)
		}
	}
	original := format
	msg := format
	if len(args) > 0 {
		// An argument that was replaced is a string, whatever verb CUE wrote.
		for i := range args {
			if s, replaced := shown[i].(string); replaced && s != fmt.Sprint(args[i]) {
				format = verbs.ReplaceAllString(format, "%v")
				break
			}
		}
		msg = fmt.Sprintf(format, shown...)
	}
	// A text about no field is a parser's or a decoder's, which can quote a
	// word of the file.
	// An error of the evaluation, which has a path, keeps the words of its
	// format: they are the rule, as of an error() in a schema, and every value
	// is an argument. A format that is one argument says nothing of its parts.
	ruled := len(ce.Path()) > 0 && original != "%s" && original != "%v"
	if !named && !namesThings(msg) && (!quote && !ruled || len(ce.Path()) == 0) {
		msg = quoted.ReplaceAllStringFunc(msg, keepToken)
	}
	if cause := cueerrors.Unwrap(ce); cause != nil && !strings.Contains(msg, cause.Error()) {
		text := cause.Error()
		if inner, ok := cause.(cueerrors.Error); ok { //nolint:errorlint // As would drop the text of a plain wrapper
			text = entryText(inner, quote)
		}
		if msg != "" {
			msg += ": "
		}
		msg += text
	}
	return clean(msg)
}
