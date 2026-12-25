package errors_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/token"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
)

func lines(err error) []string {
	var out []string
	for _, f := range oerrors.Explain(err).Findings {
		out = append(out, f.String())
	}
	return out
}

func TestExplain_NilAndPlainErrors(t *testing.T) {
	assert.Empty(t, oerrors.Explain(nil).Findings)
	assert.Equal(t,
		[]string{"Name is required"},
		lines(fmt.Errorf("Kernel.SynthesizeInstance: %w", oerrors.ErrMissingName)))
}

// A render refusal reads as one finding for each demand and component, and a
// component that is unresolved is not listed a second time as unhandled.
func TestExplain_RenderRefusal(t *testing.T) {
	err := fmt.Errorf("render: %w", errors.Join(
		&oerrors.UnresolvedDemandsError{Demands: []oerrors.UnresolvedDemand{
			{Component: "web", Kind: "resource", FQN: "opmodel.dev/x/container@v1"},
			{Component: "db", Kind: "trait", FQN: "opmodel.dev/x/backup@v1", DefinedBy: "opmodel.dev/catalogs/opm@v4", Unprovided: true},
		}},
		&oerrors.UnmatchedComponentsError{Components: []oerrors.UnmatchedComponent{
			{Component: "web"},
			{Component: "job"},
			{Component: "api", Candidates: []oerrors.CandidateVerdict{{Transformer: "t/deploy@v1", MissingLabels: []string{"kind"}}}},
		}},
		&oerrors.SkewError{Path: "opmodel.dev/core@v1", ModuleVersion: "v1.3.0", PlatformVersion: "v1.2.0"},
	))
	assert.Equal(t, []string{
		`components.web: needs the resource "opmodel.dev/x/container@v1", which no enabled catalog of the platform defines`,
		`components.db: needs the trait "opmodel.dev/x/backup@v1" of the catalog "opmodel.dev/catalogs/opm@v4", and nothing on this platform provides it`,
		`components.job: nothing on this platform can render it`,
		`components.api: nothing on this platform can render it; "t/deploy@v1" would render it with the labels kind`,
		`the module needs "opmodel.dev/core@v1" v1.3.0 and the platform has v1.2.0`,
	}, lines(err))
}

func TestExplain_FetchFailures(t *testing.T) {
	for kind, want := range map[oerrors.FetchKind]string{
		oerrors.FetchNotFound:     "x.example/m@v1.0.0 is not in the registry, or access to it is refused",
		oerrors.FetchUnauthorized: "the registry refused access to x.example/m@v1.0.0",
		oerrors.FetchUnreachable:  "the registry did not answer for x.example/m@v1.0.0",
	} {
		err := fmt.Errorf("fetching module: %w", &oerrors.FetchError{Kind: kind, Coordinate: "x.example/m@v1.0.0", Err: errors.New("401")})
		assert.Equal(t, []string{want}, lines(err))
	}
}

// A text with a staging directory names the module instead.
func TestExplain_NoStagingPath(t *testing.T) {
	err := errors.New("instance synthesis: reading /opm-registry-module/x.example~m@v1@v1.0.0/a.cue: " +
		"open /tmp/c/mod/extract/opmodel.dev/core@v1.2.0/types.cue: denied")
	assert.Equal(t, []string{"reading x.example/m@v1.0.0 a.cue: open opmodel.dev/core@v1.2.0 types.cue: denied"}, lines(err))
}

// The output of a transformer is explained at its deepest field, under the
// component.
func TestExplain_TransformError(t *testing.T) {
	built := cuecontext.New().CompileString(`rendered: "web :: t": output: {metadata: namespace: "a" & "b"}`)
	cause := built.LookupPath(cue.MakePath(cue.Str("rendered"), cue.Str("web :: t"), cue.Str("output"))).Validate()
	require.Error(t, cause)
	err := fmt.Errorf("executing transforms: %w", errors.Join(&oerrors.TransformError{Component: "web", Transformer: "t", Cause: cause}))
	assert.Equal(t, []string{`components.web: "t" cannot render it: output.metadata.namespace: two different values of type string`}, lines(err))
}

type emptyMulti struct{}

func (*emptyMulti) Error() string   { return "" }
func (*emptyMulti) Unwrap() []error { return nil }

// Every error gives a finding that says something, whatever it is made of.
func TestExplain_NeverEmpty(t *testing.T) {
	var nilFetch *oerrors.FetchError
	var nilTransform *oerrors.TransformError
	for name, err := range map[string]error{
		"typed nil fetch":     nilFetch,
		"typed nil transform": nilTransform,
		"no cause":            &oerrors.ConfigValidationError{},
		"empty text":          errors.New(""),
		"empty join":          &emptyMulti{},
		"wrapped empty join":  fmt.Errorf("doing: %w", &emptyMulti{}),
		"transform no cause":  &oerrors.TransformError{Component: "web", Transformer: "t"},
		"no demands":          &oerrors.UnresolvedDemandsError{},
		"fetch no cause":      &oerrors.FetchError{Coordinate: "a/b@v1"},
		"context":             fmt.Errorf("Kernel.Render: %w", context.Canceled),
	} {
		got := oerrors.Explain(err).Findings
		require.NotEmpty(t, got, name)
		for _, f := range got {
			assert.NotEmpty(t, f.Message, name)
		}
	}
}

// Texts that only a builder of the kernel would understand are worded anew.
func TestExplain_PlainSentences(t *testing.T) {
	for text, want := range map[string]string{
		`validating module package in /p: expected kind "Module", got "ModuleInstance": wrong OPM artifact kind`: `expected a Module, but this is a ModuleInstance`,
		`validating module package in /p: expected kind "Module", found no kind field: wrong OPM artifact kind`:  `expected a Module, but this does not say what it is (no "kind" field)`,
		`RenderInput.RuntimeName must be non-empty`:                                                              `the program that renders passed no usable RuntimeName (a fault of the program, not of your files)`,
		`import failed: import failed: x.cue:3:8: cannot find package "a.example/m@v1": no such thing`:           `cannot find the package "a.example/m@v1": check the import path, and that its module is in cue.mod/module.cue`,
		`expected label or ':', found 'STRING' extra`:                                                            `syntax error: expected a field name or ':', found a string`,
		`component "web": trait "t" states no optional posture (its optional field is open)`:                     `component "web": the trait "t" does not say whether it is optional: its catalog has to set "optional"`,
		`values file "/p/a.yaml": unknown anchor 'hunter2' referenced`:                                           `values file "/p/a.yaml": unknown anchor (not shown) referenced`,
	} {
		assert.Equal(t, []string{want}, lines(errors.New(text)), text)
	}
	assert.Equal(t,
		[]string{`the platform is built on an opmodel.dev/core that is too old: use v1.2.0 or later in the cue.mod/module.cue of the platform`},
		lines(&oerrors.PlatformCoreTooOldError{Field: "providedBy", Since: "1.2.0"}))
	assert.Equal(t,
		[]string{`the registry failed to serve a/b@v1.0.0 (status 503): try again later`},
		lines(&oerrors.FetchError{Kind: oerrors.FetchUnreachable, Status: 503, Coordinate: "a/b@v1.0.0"}))
	assert.Less(t, len([]rune(lines(errors.New(strings.Repeat("x", 100000)))[0])), 420)
}

// A refused demand names the transformer that refused it, or the catalog.
func TestExplain_DemandMessages(t *testing.T) {
	err := &oerrors.UnresolvedDemandsError{Demands: []oerrors.UnresolvedDemand{
		{Component: "a", Kind: "resource", FQN: "f", Disqualified: []oerrors.UnifyRefusal{{Transformer: "t", Conflicts: []string{"p"}}}},
		{Component: "b", Kind: "resource", FQN: "f", DefinedBy: "c"},
	}}
	assert.Equal(t, []string{
		`components.a: needs the resource "f", and "t" does not accept it: they differ at p`,
		`components.b: needs the resource "f" of the catalog "c", and nothing on this platform renders it`,
	}, lines(err))
}

// The same problem stated twice is one finding, and a path into the kernel's
// own workings is replaced by the words around it.
func TestExplain_RepeatsAndInternalPaths(t *testing.T) {
	bad := func(src string) error { return cuecontext.New().CompileString(src).Validate() }
	one := bad(`a: 1 & 2`)
	assert.Len(t, lines(errors.Join(one, one)), 1)
	assert.Equal(t, []string{"the render failed"}, lines(fmt.Errorf("the render failed: %w", bad(`match: web: 1 & 2`))))
	assert.Equal(t, []string{`components.web: two different values of type int`}, lines(bad(`#components: web: _x: 1 & 2`)))
}

// The output of a transformer is a choice of shapes that the user did not
// make, so only its deepest field is named.
func TestExplain_TransformOutputChoice(t *testing.T) {
	built := cuecontext.New().CompileString("#O: {n: \"a\", ...} | [..._]\noutput: #O & {n: \"b\"}")
	err := &oerrors.TransformError{Component: "web", Transformer: "t", Cause: built.LookupPath(cue.ParsePath("output")).Validate()}
	got := lines(err)
	require.Len(t, got, 1)
	assert.Contains(t, got[0], "output.n: two different values")
}

// A file the kernel renders into a directory is none the user can open.
func TestExplain_GeneratedFilesAreNoPositions(t *testing.T) {
	for _, file := range []string{"/u/mod/opm-synth-instance/values.cue", "/u/inst/opm-values.cue", "/opm-render/instance/a.cue"} {
		err := cuecontext.New().CompileString("a: 1 & 2", cue.Filename(file)).Validate()
		got := oerrors.Explain(err).Findings
		require.Len(t, got, 1, file)
		assert.Empty(t, got[0].Positions, file)
		assert.Empty(t, got[0].ModulePositions, file)
	}
}

// An argument of a CUE text that can be a value is left out, and a verb that
// expected a number still reads well.
func TestExplain_ArgumentsOfCueTexts(t *testing.T) {
	err := cueerrors.Newf(token.NoPos, "cannot use value %s as %s after %d tries", `"hunter2"`, "int", 90210)
	assert.Equal(t, []string{"cannot use value (not shown) as int after (not shown) tries"}, lines(err))
}

// A name of a package or a file is no value.
func TestExplain_NamesStayInBuiltTexts(t *testing.T) {
	for text, want := range map[string]string{
		`cannot find package "x.example/a": cannot find module providing package x.example/a`: `cannot find the package "x.example/a": check the import path, and that its module is in cue.mod/module.cue`,
		`invalid JSON for file "/p/a.json": unexpected end`:                                   `not valid JSON`,
	} {
		assert.Equal(t, []string{want}, lines(cueerrors.Newf(token.NoPos, "%s", text)), text)
	}
}

// Without the kernel's word on what the user wrote, no side is the user's.
func TestExplain_NoSideIsGuessed(t *testing.T) {
	err := cuecontext.New().CompileString(`a: 5 & "x"`).Validate()
	got := oerrors.Explain(err).Findings
	require.Len(t, got, 1)
	assert.Equal(t, oerrors.FindingConflict, got[0].Kind)
	assert.NotContains(t, got[0].Message, "got ")
	assert.NotContains(t, got[0].Message, "want ")
}

func TestExplain_PlatformContracts(t *testing.T) {
	err := errors.Join(
		&oerrors.OverSubscribedContractsError{Contracts: []oerrors.OverSubscribedContract{{Key: "k", Catalogs: []string{"a", "b"}}}},
		&oerrors.ContractCollisionsError{Contracts: []oerrors.ContractCollision{{Key: "d", Catalogs: []string{"a", "b"}}}},
		&oerrors.UnresolvedDemandsError{Demands: []oerrors.UnresolvedDemand{{Component: "w", Kind: "trait", FQN: "f", DefinedBy: "c", Unprovided: true}}},
	)
	assert.Equal(t, []string{
		`"k" has more than one provider on the platform (a, b): enable only one`,
		`"d" is defined by more than one enabled catalog (a, b): enable only one`,
		`components.w: needs the trait "f" of the catalog "c", and nothing on this platform provides it`,
	}, lines(err))
}

// A host name that does not resolve is said to be that, and nothing of the
// request, which can hold a credential, is quoted.
func TestExplain_UnknownHost(t *testing.T) {
	err := &oerrors.FetchError{Kind: oerrors.FetchUnreachable, Coordinate: "a/b@v1.0.0", Err: errors.New(
		`cannot do HTTP request: Get "https://user:hunter2@nohost.invalid/v2/": dial tcp: lookup nohost.invalid on 127.0.0.53:53: no such host`)}
	assert.Equal(t, []string{"the host name of the registry cannot be resolved, so a/b@v1.0.0 could not be fetched (no such host)"}, lines(err))
}

// A request that got no answer says what stopped it, and nothing of its
// address.
func TestExplain_UnreachableCause(t *testing.T) {
	const request = `cannot do HTTP request: Get "https://user:hunter2@r.example/v2/a/b/manifests/v1.0.0": `
	for cause, end := range map[string]string{
		"dial tcp 10.0.0.1:443: connect: connection refused":      " (connection refused)",
		"net/http: timeout awaiting response headers":             " (timed out)",
		"context deadline exceeded":                               " (timed out)",
		"EOF":                                                     " (the connection was closed)",
		"remote error: tls: handshake failure":                    " (tls: handshake failure)",
		"dial udp 127.0.0.53:53: server misbehaving":              " (server misbehaving)",
		"proxyconnect tcp: dial https://user:hunter2@p.example/x": "",
	} {
		err := &oerrors.FetchError{Kind: oerrors.FetchUnreachable, Coordinate: "a/b@v1.0.0", Err: errors.New(request + cause)}
		assert.Equal(t, []string{"the registry did not answer for a/b@v1.0.0" + end}, lines(err), cause)
	}
}

// A failure without a coordinate is named by what its cause or its wraps hold.
func TestExplain_FetchSubjectFromTheChain(t *testing.T) {
	refused := &oerrors.FetchError{Kind: oerrors.FetchUnauthorized, Err: errors.New("401 Unauthorized")}
	for wrap, want := range map[string]string{
		"resolving dependency a.example/dep@v1.2.0":     "a.example/dep@v1.2.0",
		`schema OCILoader: loading "a.example/core@v1"`: "a.example/core@v1",
		"reading https://u:pw.x@r.example@v9 then":      "a module that the build depends on",
	} {
		assert.Equal(t, []string{"the registry refused access to " + want}, lines(fmt.Errorf("%s: %w", wrap, refused)), wrap)
	}
}

// A path is kept whole, in a message and in an argument of it.
func TestExplain_PathsAreNeverCut(t *testing.T) {
	long := "/srv/releases/" + strings.Repeat("team-a/", 80) + "instance.cue"
	assert.Equal(t, []string{"cannot read " + long}, lines(errors.New("cannot read "+long)))
	err := cueerrors.Newf(token.NoPos, "no such file %s", long)
	assert.Equal(t, []string{"no such file " + long}, lines(err))
}

// A name in a cause is no cause, and a fault of this computer is not blamed on
// the registry.
func TestExplain_CauseIsNotReadFromNames(t *testing.T) {
	err := &oerrors.FetchError{Kind: oerrors.FetchUnreachable, Coordinate: "x.example/timeout@v1.0.0", Err: errors.New(
		`module x.example/timeout@v1.0.0: cannot do HTTP request: Get "http://timeout.example/v2/": dial tcp timeout.example:80: something odd happened`)}
	assert.Equal(t, []string{"the registry did not answer for x.example/timeout@v1.0.0 (something odd happened)"}, lines(err))

	full := &oerrors.FetchError{Coordinate: "a/b@v1.0.0", Err: errors.New("cannot fetch a/b@v1.0.0: write /c/x: no space left on device")}
	assert.Equal(t, []string{"a/b@v1.0.0 could not be fetched and stored on this computer (no space left on device)"}, lines(full))
}

// rendered is the explanation of the output of a transformer built from src,
// where a finding shows no value of the user.
func rendered(src string) []string {
	v := cuecontext.New().CompileString(src, cue.Filename("/u/mod/components.cue"))
	err := v.LookupPath(cue.ParsePath("output")).Validate(cue.Concrete(true), cue.All())
	if err == nil {
		return nil
	}
	return lines(&oerrors.TransformError{Component: "web", Transformer: "t", Cause: err})
}

// The words a schema writes in its error() are the rule and stay; what it puts
// into them is a value and does not.
func TestExplain_RuleWordsStayAndValuesDoNot(t *testing.T) {
	got := rendered(`
x: "hunter2"
output: {
	if x != "Always" {
		restartPolicy: error("a stateless workload takes only \"Always\" or 'Never', not \"\(x)\"")
	}
}`)
	assert.Equal(t, []string{`components.web: "t" cannot render it: output.restartPolicy: a stateless workload takes only "Always" or 'Never', not "(not shown)"`}, got)

	// A text built before error() gets it says nothing of its parts: every
	// quoted word of it can be a value.
	got = rendered(`
x: "hunter2"
output: {
	let m = "not \"\(x)\""
	restartPolicy: error(m)
}`)
	require.NotEmpty(t, got)
	assert.NotContains(t, strings.Join(got, "\n"), "hunter2")
}

// The name of a function is the rule, and so is a bound that stands alone.
func TestExplain_FunctionNamesAndBoundsStay(t *testing.T) {
	got := strings.Join(rendered(`
import "strings"
x: -31337
output: out: strings.Repeat("a", x)`), "\n")
	assert.NotContains(t, got, "31337")
	assert.Contains(t, got, "strings.Repeat")

	got = strings.Join(rendered(`
x: 31337
output: replicas: x & <=100`), "\n")
	assert.Contains(t, got, "<=100")
	assert.NotContains(t, got, "31337")
}

// A rule that wants one of several fields gives one finding that names them,
// not one for the rule and one for each field.
func TestExplain_OneOfSeveralFields(t *testing.T) {
	got := rendered(`
#source: {
	emptyDir?: {}
	claim?: {}
	secret?: {}
	matchN(1, [{emptyDir!: _}, {claim!: _}, {secret!: _}])
}
output: mount: {#source, mountPath: "/data"}`)
	assert.Equal(t, []string{`components.web: "t" cannot render it: output.mount: missing value: set one of emptyDir, claim, secret`}, got)

	// A required field that is no form of a rule stays a finding of its own.
	got = rendered(`output: mount: {a!: string, b!: string}`)
	assert.Equal(t, []string{
		`components.web: "t" cannot render it: output.mount.a: missing value: this field is required`,
		`components.web: "t" cannot render it: output.mount.b: missing value: this field is required`,
	}, got)

	// Two forms that match are not a missing value.
	got = rendered(`output: mount: {matchN(1, [{a!: _}, {b!: _}]), a: 1, b: 2}`)
	assert.NotContains(t, strings.Join(got, "\n"), "set one of")
}

// The constants of a choice are not listed on an error that carries no
// knowledge of the kernel: an arm can be a value that a reference gave, a
// secret one too. A bound inside a function error can be one as well.
func TestExplain_NoArmAndNoBoundOfAValue(t *testing.T) {
	for _, src := range []string{
		`x: "hunter2"
components: web: k: "c" & (x | "b")`,
		`x: "hunter2"
components: web: k: ("c" | "d") & (x | "b" | "\(x)-b")`,
		`x: 31337
components: web: k: 4 & (x | 1 | 2)`,
		`x: "hunter2"
components: web: k: "c" & ("k-" + x | "b")`,
	} {
		v := cuecontext.New().CompileString(src, cue.Filename("/u/mod/components.cue"))
		got := strings.Join(lines(v.Validate(cue.Concrete(true), cue.All())), "\n")
		assert.Contains(t, got, "matches none of the forms", src)
		assert.NotContains(t, got, "hunter2", src)
		assert.NotContains(t, got, "31337", src)
	}

	got := strings.Join(rendered(`
import "encoding/json"
x: 31337
output: f: json.Validate("5", >=x)`), "\n")
	assert.NotContains(t, got, "31337")
}

func TestExplain_ANumberThatCannotBeRead(t *testing.T) {
	err := cueerrors.Newf(token.NoPos, "parse error: %v", errors.New(`illegal number start "number & 18446744073709551616"`))
	assert.Equal(t, []string{"this number cannot be read: it may be too large"}, lines(err))
}

// The reason of a broken JSON file is kept when the character it quotes can be
// no part of a value.
func TestExplain_JSONReason(t *testing.T) {
	for reason, want := range map[string]string{
		`invalid character '}' looking for beginning of object key string`: `not valid JSON: invalid character '}' looking for beginning of object key string`,
		`invalid character '\n' in string literal`:                         `not valid JSON: invalid character '\n' in string literal`,
		`unexpected end of JSON input`:                                     `not valid JSON: unexpected end of JSON input`,
		`invalid character 'h' looking for beginning of value`:             `not valid JSON`,
		`invalid character '7' after object key`:                           `not valid JSON`,
	} {
		err := cueerrors.Newf(token.NoPos, "%s", `invalid JSON for file "/p/a.json": `+reason)
		assert.Equal(t, []string{want}, lines(err), reason)
	}
}

// An answer that was cut or is no registry answer is a failed request, also
// when CUE words it as a package it cannot find.
func TestClassify_CutAndForeignAnswers(t *testing.T) {
	const graph = `module.cue:3:8: cannot find package "x.example/a@v0": cannot expand module graph: x.example/b@v0.0.1: `
	for text, want := range map[string]struct {
		kind      oerrors.FetchKind
		transient bool
	}{
		graph + `unexpected EOF`: {oerrors.FetchUnreachable, true},
		graph + `read tcp 127.0.0.1:1->127.0.0.1:2: read: connection reset by peer`:                           {oerrors.FetchUnreachable, true},
		`module x.example/b@v0.0.1: failed to read body to determine digest: unexpected EOF`:                  {oerrors.FetchUnreachable, true},
		graph + `digest mismatch when reading blob`:                                                           {oerrors.FetchOther, false},
		`module x.example/b@v0.0.1: expected JSON media type but "text/html" does not look like JSON`:         {oerrors.FetchOther, false},
		graph + `module x.example/b@v0.0.1: cannot decode application/json content as manifest: invalid char`: {oerrors.FetchOther, false},
	} {
		var fe *oerrors.FetchError
		require.ErrorAs(t, oerrors.Classify(errors.New(text)), &fe, text)
		assert.Equal(t, want.kind, fe.Kind, text)
		assert.Equal(t, want.transient, fe.Transient(), text)
	}

	// A module file that does not parse stays the author's defect, and a text
	// that ends the same way outside a fetch is not classified.
	for _, text := range []string{
		graph + `cannot parse module file: unexpected EOF`,
		`values.cue:1:2: unexpected EOF`,
	} {
		var fe *oerrors.FetchError
		assert.NotErrorAs(t, oerrors.Classify(errors.New(text)), &fe, text)
	}
}
