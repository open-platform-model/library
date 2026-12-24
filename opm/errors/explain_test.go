package errors_test

import (
	"errors"
	"fmt"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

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
		oerrors.FetchNotFound:     "x.example/m@v1.0.0 is not in the registry",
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
	assert.Equal(t, []string{`components.web: "t" cannot render it: output.metadata.namespace: two different values: "b" and "a"`}, lines(err))
}
