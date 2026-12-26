package kernel_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/internal/diaghint"
	"github.com/open-platform-model/library/opm/internal/registrytest"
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
		"one of":            {`{"mode":"z",` + ok + `}`, []string{`values.mode: got string "z", want one of "a", "b", "c"`}},
		"plain type":        {`{"image":{"tag":5},"req":"x"}`, []string{`values.image.tag: got int 5, want string`}},
		"group wanted":      {`{"image":"nginx","req":"x"}`, []string{`values.image: got a string, want a group of fields: tag, repo`}},
		"missing":           {`{"image":{}}`, []string{`values.image.tag: missing value, want string`, `values.req: missing value: this field is required`, `values.s: missing value`}},
		"secret wrong type": {`{"password":"hunter2",` + ok + `}`, []string{`values.password: got a string, want a group of fields`}},
		"secret inner":      {`{"password":{"value":12345},` + ok + `}`, []string{`values.password: matches none of the forms this field accepts; one form fails at value: got an int, want string`}},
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
	assert.Equal(t, "test.example/nothing@v0.1.0 is not in the registry, or access to it is refused", got[0].Message)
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
		`values.password: got a string, want a group of fields`,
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

// A sentence about sides or forms is given only when it is certain.
func TestExplain_NeverFalse(t *testing.T) {
	k, mod := publishSynthModule(t, "certain", "0.1.0", `
#config: {
	mode?: "auto" | {n: int}
	fixed: "auto" | *"auto"
	range?: (int & >=1 & <=10) | (int & >=100 & <=200)
	portOrAuto?: (int & >0) | "auto"
	port?: int | string
	nul?: null | string
	lit?: "a" | null
	list?: [...string]
	kind?: {type: "a", x: int} | {type: "b", y: string}
	img?: {tag: string} | {digest: string}
	deep?: {a: 1|2|{b: 1|2|{c: 1|2}}}
	mk?: {[=~"^[a-z]+$"]: int}
	opt?: {name: string}
	either?: {tag: string} | {digest: string, algo: string}
}
debugValues: {}
#components: foo: {metadata: name: "foo"}
`)
	for values, want := range map[string]string{
		`mode: {m: 1}`:                 `values.mode: matches none of the forms this field accepts; one form fails at m: the field "m" is not allowed here`,
		`fixed: {a: 1}`:                `values.fixed: got a group of fields, want "auto"`,
		`range: 50`:                    `values.range: 50 is out of bounds, want <=10 or >=100`,
		`portOrAuto: -1`:               `values.portOrAuto: -1 is not accepted, want "auto" or >0`,
		`port: {a: 1}`:                 `values.port: got a group of fields, want int or string`,
		`port: true`:                   `values.port: got bool true, want int or string`,
		`nul: 5`:                       `values.nul: got int 5, want null or string`,
		`lit: 5`:                       `values.lit: got int 5, want one of "a", null`,
		`list: {a: 1}`:                 `values.list: got a group of fields, want a list`,
		`kind: {type: "a", x: "s"}`:    `values.kind: matches none of the forms this field accepts`,
		`img: {tag: "a", digest: "b"}`: `values.img: matches none of the forms this field accepts`,
		`deep: a: b: c: 3`:             `values.deep.a: matches none of the forms this field accepts`,
		`mk: {A1: 1}`:                  `values.mk.A1: the field "A1" is not allowed here`,
		`opt: {nam: "x"}`:              `values.opt.nam: the module has no field "nam", did you mean "name"?`,
		`either: {digets: "x"}`:        `values.either.digets: the module has no field "digets", did you mean "digest"?`,
	} {
		t.Run(values, func(t *testing.T) {
			got := explained(t, k, mod, "x", "{"+values+"}")
			if strings.HasPrefix(values, "opt:") {
				assert.Contains(t, got, want)
				return
			}
			assert.Equal(t, []string{want}, got)
		})
	}
}

// A decoder's message stays when a values file cannot be read.
func TestExplain_BrokenValuesFileKeepsTheReason(t *testing.T) {
	k := newSynthKernel(t)
	path := filepath.Join(t.TempDir(), "a.yaml")
	require.NoError(t, os.WriteFile(path, []byte("a: [1\n"), 0o600))
	_, err := k.LoadSourceFromFile(path)
	require.Error(t, err)
	assert.Contains(t, oerrors.Explain(err).String(), "did not find expected ',' or ']'")
}

// A dependency that the registry lacks is named, with the line that asks for it.
func TestExplain_MissingDependencyIsNamed(t *testing.T) {
	k, _, modPath := publishSynthModuleAt(t, "explaindep", "0.1.0", explainBody)
	dir := writeImportedInstance(t, t.TempDir(), "authored.opmodel.dev/instance@v0", modPath, "0.9.0", "myrel", "default", "{}", nil)
	_, err := k.AcquireInstanceFromDir(context.Background(), dir)
	require.Error(t, err)
	got := oerrors.Explain(err).Findings
	require.Len(t, got, 1)
	assert.Equal(t, modPath+"@v0.9.0 is not in the registry, or access to it is refused", got[0].Message)
	require.NotEmpty(t, got[0].Positions)
	assert.Equal(t, filepath.Join(dir, "instance.cue"), got[0].Positions[0].File)
}

// An instance directory shows types and no value, at the user's own field, and
// the file the kernel renders beside it is no position.
func TestExplain_InstanceDirectoryWithValuesFiles(t *testing.T) {
	k, _, modPath := publishSynthModuleAt(t, "explaindirs", "0.1.0", explainBody)
	dir := writeImportedInstance(t, t.TempDir(), "authored.opmodel.dev/instance@v0", modPath, "0.1.0",
		"myrel", "default", `{image: tag: "a", req: "x"}`, nil)
	_, err := k.AcquireInstanceFromDir(context.Background(), dir, mustSource(t, k, "/values/bad.cue", `cms: "three"`))
	require.Error(t, err)
	got := oerrors.Explain(err).Findings
	require.Len(t, got, 1, "%v", err)
	assert.Equal(t, "values.cms", got[0].Path)
	assert.Equal(t, `got string "three", want int`, got[0].Message)
	require.NotEmpty(t, got[0].Positions)
	assert.Equal(t, "/values/bad.cue", got[0].Positions[0].File)
	for _, p := range got[0].Positions {
		assert.NotContains(t, p.File, "opm-values.cue")
		assert.NotContains(t, p.File, "opm-synth-instance")
	}
	assert.NotEmpty(t, got[0].ModulePositions)
}

// The schema of a module that does not build is the author's: its path stays,
// and no value is shown.
func TestExplain_ModuleDirectoryKeepsTheSchemaPath(t *testing.T) {
	k := newSynthKernel(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "cue.mod", "module.cue"), "module: \"example.com/e@v0\"\nlanguage: version: \"v0.17.0\"\n")
	writeFile(t, filepath.Join(dir, "module.cue"), "package e\n#config: a: int & \"secretive\"\nkind: \"Module\"\n")
	_, err := k.AcquireModuleFromDir(context.Background(), dir)
	require.Error(t, err)
	assert.Equal(t, `#config.a: two different values: int and "secretive"`, oerrors.Explain(err).String())
}

// A component that lacks a value is named as the component, not as a value.
func TestExplain_ComponentPathIsNoValue(t *testing.T) {
	k, mod, modPath := publishSynthModuleAt(t, "explainloose", "0.1.0", `
#config: {}
debugValues: {}
#components: web: {metadata: name: "web", metadata: annotations: loose: string}
`)
	_, synthErr := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module: mod, Name: "x", Namespace: "n", Values: []kernel.Source{mustSource(t, k, "v.cue", "{}")},
	})
	dir := writeImportedInstance(t, t.TempDir(), "authored.opmodel.dev/instance@v0", modPath, "0.1.0", "myrel", "default", "{}", nil)
	_, dirErr := k.AcquireInstanceFromDir(context.Background(), dir)
	for _, err := range []error{synthErr, dirErr} {
		require.Error(t, err)
		// The whole-instance check carries its own mark.
		var mark *diaghint.Values
		require.ErrorAs(t, err, &mark)
		assert.False(t, mark.Bare)
		got := oerrors.Explain(err).Findings
		require.NotEmpty(t, got)
		for _, f := range got {
			assert.True(t, strings.HasPrefix(f.Path, "components.web."), "%s", f)
		}
	}
}

// The words a choice of forms accepts for the field that tells them apart are
// the schema's, and shown.
func TestExplain_ChoiceNamesTheAcceptedWords(t *testing.T) {
	k, mod := publishSynthModule(t, "explainkind", "0.1.0", `
#config: kind?: {type: "a", x: int} | {type: "b", y: string}
debugValues: {}
#components: {}
`)
	assert.Equal(t,
		[]string{`values.kind: matches none of the forms this field accepts; one form fails at type: got a string, want one of "a", "b"`},
		explained(t, k, mod, "x", `{kind: type: "c"}`))
}

// Validation refuses a stray field below an optional field, as synthesis does.
func TestExplain_StrayFieldBelowAnOptionalField(t *testing.T) {
	k, mod := publishSynthModule(t, "explainopt", "0.1.0", "#config: opt?: {x?: int}\ndebugValues: {}\n#components: {}\n")
	src := mustSource(t, k, "v.cue", `opt: y: 5`)
	err := k.ValidateConfigDetailed(mod.Package.LookupPath(cue.ParsePath("#config")), []kernel.Source{src})
	require.Error(t, err)
	assert.Equal(t, `values.opt.y: the module has no field "y"`, oerrors.Explain(err).String())
}

// A group of fields is named by up to four of the schema's fields, and by none
// at or below a secret.
func TestExplain_GroupOfFields(t *testing.T) {
	k, mod := publishSynthModule(t, "explaingroup", "0.1.0", `
#config: {
	five?: {a?: int, b?: int, c?: int, d?: int, e?: int}
	name?: string
	sec?: {$opm: "secret", $secretName: "a", $dataKey: "b", inner: {x: int}}
}
debugValues: {}
#components: {}
`)
	for values, want := range map[string]string{
		`five: 1`:       `values.five: got an int, want a group of fields: a, b, c, d and more`,
		`name: {a: 1}`:  `values.name: got a group of fields, want string`,
		`sec: "x"`:      `values.sec: got a string, want a group of fields`,
		`sec: inner: 5`: `values.sec.inner: got an int, want a group of fields`,
	} {
		assert.Equal(t, []string{want}, explained(t, k, mod, "x", "{"+values+"}"), values)
	}
}

// Two values files that differ show both values for a plain field of the
// module's #config, and the types for anything else.
func TestExplain_TwoFilesShowPlainValues(t *testing.T) {
	k, mod, modPath := publishSynthModuleAt(t, "explaintwo", "0.1.0", `
#config: {
	port: int | *8080
	password?: core.#Secret & {$secretName: "app", $dataKey: "p"}
	loose?: _
}
debugValues: {}
#components: {}
`)
	ctx := context.Background()
	config := mod.Package.LookupPath(cue.ParsePath("#config"))
	dir := writeImportedInstance(t, t.TempDir(), "authored.opmodel.dev/instance@v0", modPath, "0.1.0", "myrel", "default", "{}", nil)

	for _, tc := range []struct{ a, b, want string }{
		{`port: 80`, `port: 81`, `values.port: two different values: 81 and 80 (one values file adds to another and cannot override it)`},
		{`password: value: "hunter2"`, `password: value: "hunter3"`, `values.password.value: two different values of type string (one values file adds to another and cannot override it)`},
		{`loose: "x"`, `loose: "y"`, `values.loose: two different values of type string (one values file adds to another and cannot override it)`},
	} {
		a := mustSource(t, k, "/values/a.cue", tc.a)
		b := mustSource(t, k, "/values/b.cue", tc.b)
		sources := []kernel.Source{a, b}
		_, synthErr := k.SynthesizeInstance(ctx, kernel.InstanceInput{Module: mod, Name: "x", Namespace: "n", Values: sources})
		_, dirErr := k.AcquireInstanceFromDir(ctx, dir, sources...)
		for verb, err := range map[string]error{
			"synthesize": synthErr, "validate": k.ValidateConfigDetailed(config, sources), "directory": dirErr,
		} {
			require.Error(t, err, verb)
			got := oerrors.Explain(err).String()
			want := tc.want
			// The values may come in either order.
			swapped := strings.NewReplacer("81 and 80", "80 and 81").Replace(want)
			assert.Contains(t, []string{want, swapped}, got, "%s: %s", verb, err)
		}
	}
}

// A mistake in a module's own code shows the module's constants, and a module
// with a wrong identity is told the form that is wanted.
func TestExplain_ModuleAuthorsMistakes(t *testing.T) {
	k := newSynthKernel(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "cue.mod", "module.cue"), "module: \"example.com/e@v0\"\nlanguage: version: \"v0.17.0\"\n")
	writeFile(t, filepath.Join(dir, "module.cue"), "package e\nkind: \"Module\"\n#Policy: *\"Always\" | \"OnFailure\" | \"Never\"\ncomponents: web: restartPolicy: #Policy & \"Sometimes\"\n")
	_, err := k.AcquireModuleFromDir(context.Background(), dir)
	require.Error(t, err)
	assert.Equal(t, `components.web.restartPolicy: got string "Sometimes", want one of "Always", "Never", "OnFailure"`, oerrors.Explain(err).String())
}

// Two declarations of #config that differ are the author's, in the check of
// values as in the build.
func TestExplain_SchemaConflictKeepsTheSchemaPath(t *testing.T) {
	k := newSynthKernel(t)
	schema := cuecontext.New().CompileString(`#config: x: "a"
#config: x: "b"`)
	err := k.ValidateConfigDetailed(schema.LookupPath(cue.ParsePath("#config")), []kernel.Source{mustSource(t, k, "v.cue", `{}`)})
	require.Error(t, err)
	got := oerrors.Explain(err).Findings
	require.Len(t, got, 1, "%v", err)
	assert.Equal(t, "#config.x", got[0].Path, "%v", err)

	// A value of the user takes part: the field is one of the values.
	err = k.ValidateConfigDetailed(cuecontext.New().CompileString(`#config: x: "a"`).LookupPath(cue.ParsePath("#config")),
		[]kernel.Source{mustSource(t, k, "v.cue", `x: "c"`)})
	require.Error(t, err)
	assert.Equal(t, "values.x", oerrors.Explain(err).Findings[0].Path)
}

// A wrong version or module path of a module's identity is told the form that
// is wanted.
func TestExplain_IdentityForms(t *testing.T) {
	k := newSynthKernel(t)
	for identity, want := range map[string]string{
		"Version: \"v1.0.0\"\nModulePath: \"example.com/modules/loc@v0\"": `metadata.version: "v1.0.0" is not a valid version: want the form 1.2.3, without a leading v`,
		"Version: \"1.0.0\"\nModulePath: \"example.com/modules/loc\"":     `metadata.modulePath: "example.com/modules/loc" is not a valid module path: want the form example.com/modules/name@v0`,
	} {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "cue.mod", "module.cue"), "module: \"example.com/modules/loc@v0\"\nlanguage: version: \"v0.17.0\"\ndeps: \"opmodel.dev/core@v1\": v: \""+registrytest.DefaultCoreVersion+"\"\n")
		writeFile(t, filepath.Join(dir, "identity", "identity.cue"), "package identity\nimport core \"opmodel.dev/core@v1\"\ncore.#IdentityPackage\n"+identity+"\n")
		writeFile(t, filepath.Join(dir, "module.cue"), "package loc\n\nimport (\n\tcore \"opmodel.dev/core@v1\"\n\tid \"example.com/modules/loc/identity\"\n)\n\ncore.#Module\nmetadata: {\n\tname:       \"loc\"\n\tmodulePath: id.ModulePath\n\tversion:    id.Version\n}\n#config: {}\ndebugValues: {}\n")
		_, err := k.AcquireModuleFromDir(context.Background(), dir)
		require.Error(t, err)
		assert.Equal(t, want, oerrors.Explain(err).String(), "%v", err)
	}
}

// Each sentence about an expression that gives no value, and a JSON file with a
// syntax error. None repeats what was typed.
func TestExplain_TypedWords(t *testing.T) {
	k, mod := publishSynthModule(t, "explaintyped", "0.1.0", "#config: {port: int, size?: string}\ndebugValues: {}\n#components: {}\n")
	const noValue = "this is no value and no known name: put text in quotes, or check the name"
	for values, want := range map[string]string{
		`port: ture`:                          "values.port: " + noValue,
		`let prod = {tga: 1}, port: prod.tag`: "values.port: this expression gives no value",
		`size: strings.ToLower("A")`:          "values.size: " + noValue,
		`port: 1 / 0`:                         "values.port: this expression gives no value",
		`port: 1, let p = "x"`:                "nothing uses this name: remove it, or use it",
	} {
		src, err := k.LoadSourceFromBytes("spec.values", []byte(values))
		require.NoError(t, err, values)
		_, err = k.SynthesizeInstance(context.Background(), kernel.InstanceInput{Module: mod, Name: "x", Namespace: "n", Values: []kernel.Source{src}})
		require.Error(t, err, values)
		assert.Contains(t, strings.Split(oerrors.Explain(err).String(), "\n"), want, "%s: %v", values, err)
	}

	path := filepath.Join(t.TempDir(), "a.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"port": 1,}`), 0o600))
	_, err := k.LoadSourceFromFile(path)
	require.Error(t, err)
	assert.Equal(t, "not valid JSON: invalid character '}' looking for beginning of object key string", oerrors.Explain(err).String())
}

// A mistake that stands in the schema keeps its name.
func TestExplain_SchemaNamesAreKept(t *testing.T) {
	k := newSynthKernel(t)
	for _, tc := range []struct{ src, values, want string }{
		{`#config: replicas: itn & >=1`, `replicas: 1`, `reference "itn" not found`},
		{"res: {}\n#config: a: res.#Imag", `a: 1`, `#Imag`},
		{"m: {}\n#config: password?: m.#Secrt", `password: 1`, `#Secrt`},
	} {
		dir := secretModuleDir(t, "")
		writeFile(t, filepath.Join(dir, "module.cue"), "package loc\n\nkind: \"Module\"\nmetadata: {name: \"loc\", modulePath: \"example.com/modules/loc@v0\", version: \"0.1.0\"}\n"+tc.src+"\n")
		// The build of the module refuses some; the others are met when a
		// value is checked against the #config.
		mod, err := k.AcquireModuleFromDir(context.Background(), dir)
		if err == nil {
			err = k.ValidateConfigDetailed(mod.Package.LookupPath(cue.ParsePath("#config")), []kernel.Source{mustSource(t, k, "v.cue", tc.values)})
		}
		require.Error(t, err, tc.src)
		assert.Contains(t, oerrors.Explain(err).String(), tc.want, "%s: %v", tc.src, err)
	}
}

// A name written below a secret field is not shown; a wrong key at the top of
// the values is.
func TestExplain_NamesBelowASecret(t *testing.T) {
	k, mod := publishSynthModule(t, "explainbelow", "0.1.0", secretsBody)
	config := mod.Package.LookupPath(cue.ParsePath("#config"))
	for name, content := range map[string]string{
		"a.cue":     `password: "HUNTER2": 1`,
		"two.cue":   "password: HUNTER2: 1\npassword: HUNTER2: 2",
		"a.yaml":    "password:\n  HUNTER2: 1\n",
		"dup.yaml":  "password:\n  HUNTER2: 1\n  HUNTER2: 2\n",
		"a.json":    `{"password": {"HUNTER2": 1}}`,
		"dup.json":  `{"password": {"HUNTER2": 1, "HUNTER2": 2}}`,
		"deep.yaml": "password:\n  HUNTER2:\n    x: 1\n",
	} {
		path := filepath.Join(t.TempDir(), name)
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		src, err := k.LoadSourceFromFile(path)
		errs := []error{err}
		if err == nil {
			_, synthErr := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{Module: mod, Name: "x", Namespace: "n", Values: []kernel.Source{src}})
			errs = []error{synthErr, k.ValidateConfigDetailed(config, []kernel.Source{src})}
		}
		for _, err := range errs {
			require.Error(t, err, name)
			assert.NotContains(t, oerrors.Explain(err).String(), "HUNTER2", "%s: %v", name, err)
		}
	}
	got := explained(t, k, mod, "x", `{"password": {"value": "a"}, "hunter": 1}`)
	assert.Contains(t, got, `values.hunter: the module has no field "hunter"`)
}

// A value that fails a bound gives no finding about the schema beside it, and
// a rule made with matchN is not said as a bound.
func TestExplain_BoundAndRuleFindings(t *testing.T) {
	k, mod := publishSynthModule(t, "explainrules", "0.1.0", "#config: {port?: int, one?: matchN(1, [string, int])}\ndebugValues: {}\n#components: {}\n")
	assert.Equal(t, []string{"values.port: the value is out of bounds, want >6"}, explained(t, k, mod, "x", `{port: 5 & >6}`))
	for _, line := range explained(t, k, mod, "x", `{one: true}`) {
		assert.NotContains(t, line, "matchN")
	}
}
