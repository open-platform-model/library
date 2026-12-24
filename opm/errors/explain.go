package errors

import (
	"errors"
	"fmt"
	"strings"

	cueerrors "cuelang.org/go/cue/errors"

	"github.com/open-platform-model/library/opm/internal/diaghint"
)

// MaxFindings is the most findings one [Explanation] lists.
const MaxFindings = 20

// FindingKind says what sort of problem a [Finding] reports.
type FindingKind string

const (
	// FindingOther is a problem of no other kind.
	FindingOther FindingKind = "other"

	// FindingUnknownField is a field the module's configuration does not have.
	FindingUnknownField FindingKind = "unknown-field"

	// FindingWrongType is a value of another type than the field takes, or a
	// value that is none of the ones the field takes.
	FindingWrongType FindingKind = "wrong-type"

	// FindingOutOfBounds is a value outside a bound.
	FindingOutOfBounds FindingKind = "out-of-bounds"

	// FindingPattern is a string that fails a pattern, or a name that is not
	// valid.
	FindingPattern FindingKind = "pattern"

	// FindingConflict is two different values for one field.
	FindingConflict FindingKind = "conflict"

	// FindingMissing is a required value that nothing sets.
	FindingMissing FindingKind = "missing"

	// FindingRegistry is a failed registry request.
	FindingRegistry FindingKind = "registry"

	// FindingPlatform is a problem between the module and the platform: a
	// component the platform cannot render, or a platform that is not usable.
	FindingPlatform FindingKind = "platform"
)

// Position is a place in a file.
type Position struct {
	// Module is "module path@version" for a file of a published module, and
	// empty for a file of the caller's own.
	Module string

	// File is the file: relative to the module's root when Module is set,
	// otherwise as CUE knows it, which is the Origin of a values source or
	// the path of a file on disk.
	File string

	// Line and Column count from 1. Line is zero when only the file is known.
	Line, Column int
}

// String is "file:line:column", behind the module for a module file.
func (p Position) String() string {
	s := p.File
	if p.Line > 0 {
		s = fmt.Sprintf("%s:%d:%d", s, p.Line, p.Column)
	}
	if p.Module != "" {
		s = p.Module + " " + s
	}
	return s
}

// Finding is one problem in plain data.
type Finding struct {
	// Kind says what sort of problem it is.
	Kind FindingKind

	// Path is the field in the user's terms, for example "values.image.tag",
	// "name" for the instance name or "components.web". It is empty when the
	// problem is about no field.
	Path string

	// Message says what is wrong, in one sentence, without the path and
	// without positions.
	Message string

	// Positions are places in the caller's own files and values sources.
	Positions []Position

	// ModulePositions are places inside published modules.
	ModulePositions []Position
}

// String is "path: message", or the message alone.
func (f Finding) String() string {
	if f.Path == "" {
		return f.Message
	}
	return f.Path + ": " + f.Message
}

// Explanation is what [Explain] makes of an error.
type Explanation struct {
	// Findings are the problems, at most [MaxFindings] of them, no two alike.
	Findings []Finding

	// More is the number of problems left out of Findings.
	More int
}

// String is one line for each finding, without positions, and a last line
// that counts the findings left out.
func (e Explanation) String() string {
	lines := make([]string, 0, len(e.Findings)+1)
	for _, f := range e.Findings {
		lines = append(lines, f.String())
	}
	if e.More > 0 {
		lines = append(lines, fmt.Sprintf("and %d more", e.More))
	}
	return strings.Join(lines, "\n")
}

// Explain turns an error of the kernel into findings a user can act on: each
// says which field, what is wrong in simple words, and where. It reads the
// typed errors of this package and the CUE errors in err's chain, through any
// number of wraps and joins, and never names a Go function or a staging
// directory. An error it knows nothing about gives one finding with its text.
// A nil err gives no finding. No value of a field that the module's schema
// marks as secret is quoted. err itself is not changed.
func Explain(err error) Explanation {
	x := &explainer{seen: map[string]int{}}
	x.walk(err, explainContext{})
	x.dropRepeatedUnmatched()
	out := Explanation{Findings: x.findings}
	if n := len(out.Findings) - MaxFindings; n > 0 {
		out.Findings, out.More = out.Findings[:MaxFindings], n
	}
	return out
}

// explainContext is what the wraps around a node of the chain say about it.
type explainContext struct {
	// secrets are the secret fields below `values`.
	secrets [][]string
	// authored is set below the build of a module or catalog, where a
	// #config path is the author's schema and not the user's values.
	authored bool
	// output is set for the output of a transformer, whose struct-or-list
	// disjunction is not a choice the user made.
	output bool
}

type explainer struct {
	findings []Finding
	// seen maps a finding's line to its index, so that no line stands twice.
	seen map[string]int
}

func (x *explainer) add(f Finding) {
	if f.Kind == "" {
		f.Kind = FindingOther
	}
	key := f.String()
	if i, ok := x.seen[key]; ok {
		have := &x.findings[i]
		have.Positions = appendPositions(have.Positions, maxPositions, f.Positions...)
		have.ModulePositions = appendPositions(have.ModulePositions, maxModulePositions, f.ModulePositions...)
		return
	}
	x.seen[key] = len(x.findings)
	x.findings = append(x.findings, f)
}

// walk visits the chain of err, outermost first, and adds the findings of the
// first node on each branch that it can read.
func (x *explainer) walk(err error, ctx explainContext) {
	for node := err; node != nil; {
		switch e := node.(type) { //nolint:errorlint // the walk looks at each node itself
		case *diaghint.Secret:
			ctx.secrets = append(ctx.secrets, e.Paths...)
		case interface{ ArtifactLabel() string }:
			if label := e.ArtifactLabel(); label == "module" || label == "catalog" {
				ctx.authored = true
			}
		}
		if x.typed(node, ctx) {
			return
		}
		if _, ok := node.(cueerrors.Error); ok { //nolint:errorlint // as above
			x.cue(node, err, ctx)
			return
		}
		switch w := node.(type) { //nolint:errorlint // as above
		case interface{ Unwrap() []error }:
			for _, inner := range w.Unwrap() {
				x.walk(inner, ctx)
			}
			return
		case interface{ Unwrap() error }:
			if inner := w.Unwrap(); inner != nil {
				node = inner
				continue
			}
		}
		break
	}
	// Nothing on the chain is readable as data: the outermost text says the
	// most.
	if err != nil {
		x.add(Finding{Message: clean(err.Error())})
	}
}

// dropRepeatedUnmatched leaves out "nothing can render it" for a component
// whose unresolved demand already says why.
func (x *explainer) dropRepeatedUnmatched() {
	demanded := map[string]bool{}
	for _, f := range x.findings {
		if f.Kind == FindingPlatform && strings.HasPrefix(f.Message, "needs the ") {
			demanded[f.Path] = true
		}
	}
	kept := x.findings[:0]
	for _, f := range x.findings {
		if f.Kind == FindingPlatform && f.Message == unmatchedMessage && demanded[f.Path] {
			continue
		}
		kept = append(kept, f)
	}
	x.findings = kept
}

// componentPath is the Path of a finding about one component.
func componentPath(name string) string { return "components." + name }

const unmatchedMessage = "nothing on this platform can render it"

// typed adds the findings of one typed error of this package and reports
// whether node is one.
func (x *explainer) typed(node error, ctx explainContext) bool {
	platform := func(path, format string, args ...any) {
		x.add(Finding{Kind: FindingPlatform, Path: path, Message: fmt.Sprintf(format, args...)})
	}
	var target *FetchError
	switch e := node.(type) { //nolint:errorlint // the walk looks at each node itself
	case *FetchError:
		x.fetch(e)
	case *UnresolvedDemandsError:
		for _, d := range e.Demands {
			platform(componentPath(d.Component), "%s", demandMessage(d))
		}
	case *UnmatchedComponentsError:
		for _, c := range e.Components {
			msg := unmatchedMessage
			for _, v := range c.Candidates {
				if !v.Matched && len(v.MissingLabels) > 0 {
					msg += fmt.Sprintf("; %q would render it with the labels %s", v.Transformer, strings.Join(v.MissingLabels, ", "))
				}
			}
			platform(componentPath(c.Component), "%s", msg)
		}
	case *OverSubscribedContractsError:
		for _, c := range e.Contracts {
			platform("", "%q has more than one provider on the platform (%s): enable only one", c.Key, strings.Join(c.Catalogs, ", "))
		}
	case *ContractCollisionsError:
		for _, c := range e.Contracts {
			platform("", "%q is defined by more than one enabled catalog (%s): enable only one", c.Key, strings.Join(c.Catalogs, ", "))
		}
	case *NotRoutableError:
		platform("", "the platform cannot route its contracts and reports no reason")
	case *SkewError:
		platform("", "the module needs %q %s and the platform has %s", e.Path, e.ModuleVersion, e.PlatformVersion)
	case *CoreMajorMismatchError:
		head := *e
		head.Cause = nil
		platform("", "%s", clean(head.Error()))
	case *PlatformCoreTooOldError:
		platform("", "%s", e.Error())
	case *ModuleCoreMissingError:
		listed := ""
		if len(e.Listed) > 0 {
			listed = " (it lists " + strings.Join(e.Listed, ", ") + ")"
		}
		x.add(Finding{Message: fmt.Sprintf("the module %s does not depend on %s%s: use a release of the module that does", e.Module, e.Core, listed)})
	case *TransformError:
		x.transform(e, ctx)
	case *ResolutionError:
		// Its CUE error says which import; keep it, but keep looking for a
		// registry answer under it.
		if errors.As(e.Err, &target) {
			x.fetch(target)
			return true
		}
		return false
	default:
		return false
	}
	return true
}

func (x *explainer) fetch(e *FetchError) {
	what := e.Coordinate
	if what == "" {
		what = "a module"
	}
	var msg string
	switch e.Kind {
	case FetchNotFound:
		msg = what + " is not in the registry"
	case FetchUnauthorized:
		msg = "the registry refused access to " + what
	case FetchUnreachable:
		msg = "the registry did not answer for " + what
	default:
		msg = clean(e.Error())
	}
	x.add(Finding{Kind: FindingRegistry, Message: msg})
}

func demandMessage(d UnresolvedDemand) string {
	msg := fmt.Sprintf("needs the %s %q", d.Kind, d.FQN)
	switch {
	case len(d.Alternatives) > 0:
		return msg + ", and the platform has it only as " + strings.Join(d.Alternatives, ", ")
	case d.DefinedBy != "" && d.Unprovided:
		return msg + fmt.Sprintf(" of the catalog %q, and nothing on this platform provides it", d.DefinedBy)
	case d.DefinedBy != "":
		return msg + fmt.Sprintf(" of the catalog %q, and nothing on this platform renders it", d.DefinedBy)
	case len(d.Colliding) > 0:
		return msg + ", which more than one enabled catalog defines (" + strings.Join(d.Colliding, ", ") + ")"
	default:
		return msg + ", which no enabled catalog of the platform defines"
	}
}

// transform adds one finding for each problem of a transformer's output.
func (x *explainer) transform(e *TransformError, ctx explainContext) {
	inner := &explainer{seen: map[string]int{}}
	inner.walk(e.Cause, explainContext{secrets: ctx.secrets, authored: true, output: true})
	for _, f := range inner.findings {
		path := f.Path
		if path != "" {
			path += ": "
		}
		x.add(Finding{
			Kind: f.Kind, Path: componentPath(e.Component),
			Message:         fmt.Sprintf("%q cannot render it: %s%s", e.Transformer, path, f.Message),
			Positions:       f.Positions,
			ModulePositions: f.ModulePositions,
		})
	}
}
