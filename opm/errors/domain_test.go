package errors_test

import (
	stderrors "errors"
	"fmt"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
)

// pairOutput builds a pair's output the way a render does: under
// `rendered`, keyed by the pair, in core's struct-or-list disjunction.
func pairOutput(t *testing.T, output string) cue.Value {
	t.Helper()
	v := cuecontext.New().CompileString(fmt.Sprintf(`
#Transformer: output: {...} | [...{...}]
_strategy: *null | {...}
rendered: "web :: tx": #Transformer & {output: %s}
`, output))
	out := v.LookupPath(cue.MakePath(cue.Str("rendered"), cue.Str("web :: tx"), cue.Str("output")))
	require.Error(t, out.Err())
	return out
}

// CUE's own text for the output's error is the summary of the disjunction
// around the output. The message names each field that failed instead.
func TestTransformError_NamesTheFailedFields(t *testing.T) {
	const prefix = `component "web", transformer "tx": `
	for name, tc := range map[string]struct {
		output string
		want   string
	}{
		"refused value": {
			output: `{spec: strategy: type: "OnDelete" & "Recreate"}`,
			want:   `output.spec.strategy.type: conflicting values "Recreate" and "OnDelete"`,
		},
		"refused by a choice of values": {
			output: `{spec: strategy: type: ("RollingUpdate" | "OnDelete") & "Recreate"}`,
			want: `output.spec.strategy.type: conflicting values "OnDelete" and "Recreate"; ` +
				`output.spec.strategy.type: conflicting values "RollingUpdate" and "Recreate"`,
		},
		"field that is not allowed": {
			output: `{spec: strategy: close({maxUnavailable?: int}) & {maxSurge: 1}}`,
			want:   `output.spec.strategy.maxSurge: field not allowed`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			cause := pairOutput(t, tc.output).Err()
			err := &oerrors.TransformError{Component: "web", Transformer: "tx", Cause: cause}
			assert.Equal(t, prefix+tc.want, err.Error())
			assert.Equal(t, cause, stderrors.Unwrap(err), "the cause stays CUE's own error")
		})
	}
}

// A cause that the kernel words itself prints as it is.
func TestTransformError_KeepsTheKernelsText(t *testing.T) {
	cue := cuecontext.New().CompileString(`{a: 1 & 2, b: 3 & 4}`).Err()
	for _, cause := range []error{
		stderrors.New("rendered output missing"),
		fmt.Errorf("output is not concrete: %w", cue),
	} {
		err := &oerrors.TransformError{Component: "web", Transformer: "tx", Cause: cause}
		assert.Equal(t, `component "web", transformer "tx": `+cause.Error(), err.Error())
	}
}
