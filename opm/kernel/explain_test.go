package kernel_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/module"
)

const explainBody = `#config: {
	image: {tag: string, repo: string | *"nginx"}
	replicas: int & >=0 & <=200 | *1
	name: =~"^[a-z]+$" | *"abc"
	mode: *"a" | "b" | "c"
	cms: int & >0 | *3
	message?: string
	req!: string
	password?: {$opm: "secret", value!: string} | {$opm: "secret", secretName!: string}
	s?: {value: string} | {secretName: string, key: string}
}
debugValues: {}
#components: foo: {metadata: name: "foo", _r: #config.replicas, _i: #config.image.tag}
`

// explained synthesizes an instance with values as the source "spec.values"
// and returns the lines of the explanation of the refusal.
func explained(t *testing.T, k *kernel.Kernel, mod *module.Module, name, values string) []string {
	t.Helper()
	src, err := k.LoadSourceFromBytes("spec.values", []byte(values))
	require.NoError(t, err)
	_, err = k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module: mod, Name: name, Namespace: "n", Values: []kernel.Source{src},
	})
	require.Error(t, err)
	var lines []string
	for _, f := range oerrors.Explain(err).Findings {
		lines = append(lines, f.String())
		for _, p := range f.Positions {
			assert.Equal(t, "spec.values", p.File, "%s", f.String())
			assert.Empty(t, p.Module)
		}
		for _, p := range f.ModulePositions {
			assert.NotEmpty(t, p.Module, "%s: %s", f.String(), p.File)
			assert.NotContains(t, p.String(), "opm-registry-module")
			assert.NotContains(t, p.String(), "/extract/")
		}
	}
	return lines
}

func TestExplain_ValuesRefusals(t *testing.T) {
	k, mod := publishSynthModule(t, "explain", "0.1.0", explainBody)
	const ok = `"image":{"tag":"a"},"req":"x"`
	long := strings.Repeat("y", 300)

	for name, tc := range map[string]struct {
		values string
		want   []string
	}{
		"unknown fields": {
			`{"mesage":"x","image":{"tag":"a","tga":1},"req":"x"}`,
			[]string{
				`values.mesage: the module has no field "mesage", did you mean "message"?`,
				`values.image.tga: the module has no field "tga", did you mean "tag"?`,
			},
		},
		"wrong type":        {`{"cms":"three",` + ok + `}`, []string{`values.cms: got string "three", want int`}},
		"over the bound":    {`{"replicas":1000,` + ok + `}`, []string{`values.replicas: 1000 is out of bounds, want <=200`}},
		"under the bound":   {`{"replicas":-1,` + ok + `}`, []string{`values.replicas: -1 is out of bounds, want >=0`}},
		"pattern":           {`{"name":"AB",` + ok + `}`, []string{`values.name: "AB" does not match the pattern "^[a-z]+$"`}},
		"one of":            {`{"mode":"z",` + ok + `}`, []string{`values.mode: got "z", want one of "a", "b", "c"`}},
		"plain type":        {`{"image":{"tag":5},"req":"x"}`, []string{`values.image.tag: got int 5, want string`}},
		"struct wanted":     {`{"image":"nginx","req":"x"}`, []string{`values.image: got string "nginx", want a struct`}},
		"missing":           {`{"image":{}}`, []string{`values.image.tag: missing value, want string`, `values.req: missing value: this field is required`, `values.s: missing value`}},
		"secret wrong type": {`{"password":"hunter2",` + ok + `}`, []string{`values.password: wrong value for a secret field (the value is not shown)`}},
		"secret inner":      {`{"password":{"value":12345},` + ok + `}`, []string{`values.password.value: wrong value for a secret field (the value is not shown)`}},
	} {
		t.Run(name, func(t *testing.T) {
			got := explained(t, k, mod, "x", tc.values)
			if name == "missing" { // s is optional: only the two set ones
				tc.want = tc.want[:2]
			}
			assert.ElementsMatch(t, tc.want, got)
		})
	}

	t.Run("long value is cut", func(t *testing.T) {
		got := explained(t, k, mod, "x", `{"cms":"`+long+`",`+ok+`}`)
		require.Len(t, got, 1)
		assert.Less(t, len(got[0]), 130)
		assert.Contains(t, got[0], "…")
	})

	t.Run("bad instance name", func(t *testing.T) {
		got := explained(t, k, mod, "dot.name", `{`+ok+`}`)
		assert.Equal(t, []string{`name: "dot.name" is not a valid name: use lowercase letters, digits and "-", and start and end with a letter or a digit`}, got)
	})

	t.Run("long instance name", func(t *testing.T) {
		got := explained(t, k, mod, strings.Repeat("a", 70), `{`+ok+`}`)
		require.Len(t, got, 1)
		assert.Contains(t, got[0], "is too long, at most 63 characters")
	})

	t.Run("too many findings", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("{" + ok)
		for i := range 30 {
			b.WriteString(`,"zz` + string(rune('a'+i%26)) + string(rune('a'+i/26)) + `":1`)
		}
		b.WriteString("}")
		src, err := k.LoadSourceFromBytes("v.cue", []byte(b.String()))
		require.NoError(t, err)
		_, err = k.SynthesizeInstance(context.Background(), kernel.InstanceInput{Module: mod, Name: "x", Namespace: "n", Values: []kernel.Source{src}})
		require.Error(t, err)
		got := oerrors.Explain(err)
		assert.Len(t, got.Findings, oerrors.MaxFindings)
		assert.Equal(t, 30-oerrors.MaxFindings, got.More)
		assert.Contains(t, got.String(), "and 10 more")
	})

	t.Run("two values files that differ", func(t *testing.T) {
		a, err := k.LoadSourceFromBytes("a.cue", []byte(`values: {replicas: 3, image: tag: "a", req: "x"}`))
		require.NoError(t, err)
		b, err := k.LoadSourceFromBytes("b.cue", []byte("values: replicas: 1"))
		require.NoError(t, err)
		_, err = k.SynthesizeInstance(context.Background(), kernel.InstanceInput{Module: mod, Name: "x", Namespace: "n", Values: []kernel.Source{a, b}})
		require.Error(t, err)
		got := oerrors.Explain(err).Findings
		require.Len(t, got, 1)
		assert.Equal(t, "values.replicas", got[0].Path)
		assert.Equal(t, oerrors.FindingConflict, got[0].Kind)
		assert.Equal(t, "two different values: 1 and 3 (one values file adds to another and cannot override it)", got[0].Message)
		assert.ElementsMatch(t, []string{"a.cue:1:20", "b.cue:1:19"}, []string{got[0].Positions[0].String(), got[0].Positions[1].String()})
	})
}

// A syntax error in a module directory names the user's file and line.
func TestExplain_SyntaxErrorNamesTheFile(t *testing.T) {
	k := newSynthKernel(t)
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "cue.mod"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "cue.mod", "module.cue"), []byte("module: \"example.com/e@v0\"\nlanguage: version: \"v0.17.0\"\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "module.cue"), []byte("package e\n\na: {\n"), 0o600))

	_, err := k.AcquireModuleFromDir(context.Background(), dir)
	require.Error(t, err)
	got := oerrors.Explain(err).Findings
	require.NotEmpty(t, got)
	assert.Contains(t, got[0].Message, "expected '}'")
	require.NotEmpty(t, got[0].Positions)
	assert.Equal(t, filepath.Join(dir, "module.cue"), got[0].Positions[0].File)
	assert.Positive(t, got[0].Positions[0].Line)
}

func TestExplain_RegistryMissIsOneSentence(t *testing.T) {
	k, _ := publishSynthModule(t, "explainmiss", "0.1.0", explainBody)
	_, err := k.AcquireModuleFromRegistry(context.Background(), "test.example/nothing@v0", "v0.1.0")
	require.Error(t, err)
	got := oerrors.Explain(err).Findings
	require.Len(t, got, 1)
	assert.Equal(t, oerrors.FindingRegistry, got[0].Kind)
	assert.Equal(t, "test.example/nothing@v0.1.0 is not in the registry", got[0].Message)
}

// Validation against a #config names the fields below `values`, and hides a
// secret as the instance verbs do.
func TestExplain_ValidateConfigDetailed(t *testing.T) {
	k, mod := publishSynthModule(t, "explainvet", "0.1.0", explainBody)
	src, err := k.LoadSourceFromBytes("v.cue", []byte(`{cms: "three", password: "hunter2", image: tag: "a", req: "x"}`))
	require.NoError(t, err)
	err = k.ValidateConfigDetailed(mod.Package.LookupPath(cue.ParsePath("#config")), []kernel.Source{src})
	require.Error(t, err)

	var invalid *oerrors.ConfigValidationError
	require.ErrorAs(t, err, &invalid)
	got := oerrors.Explain(fmt.Errorf("values do not satisfy #config: %w", err))
	assert.ElementsMatch(t, []string{
		`values.cms: got string "three", want int`,
		`values.password: wrong value for a secret field (the value is not shown)`,
	}, strings.Split(got.String(), "\n"))
}

// An authored instance directory is explained at the user's own file.
func TestExplain_InstanceDirectory(t *testing.T) {
	k, _, modPath := publishSynthModuleAt(t, "explaindir", "0.1.0", explainBody)
	dir := writeImportedInstance(t, t.TempDir(), "authored.opmodel.dev/instance@v0", modPath, "0.1.0",
		"myrel", "default", `{mesage: "x", image: tag: "a", req: "x"}`, nil)
	_, err := k.AcquireInstanceFromDir(context.Background(), dir)
	require.Error(t, err)
	got := oerrors.Explain(err).Findings
	require.Len(t, got, 1, "%v", err)
	assert.Equal(t, `values.mesage: the module has no field "mesage", did you mean "message"?`, got[0].String())
	require.Len(t, got[0].Positions, 1)
	assert.Equal(t, filepath.Join(dir, "instance.cue"), got[0].Positions[0].File)
}
