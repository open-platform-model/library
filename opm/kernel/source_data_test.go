package kernel_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/kernel"
)

// writeSource writes body to name in a fresh directory and returns the path.
func writeSource(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func loadSource(t *testing.T, k *kernel.Kernel, name, body string) kernel.Source {
	t.Helper()
	src, err := k.LoadSourceFromFile(writeSource(t, name, body))
	require.NoError(t, err)
	return src
}

// errorLine reports whether some position of err names file at line.
func errorLine(err error, file string, line int) bool {
	var cerr cueerrors.Error
	if !errors.As(err, &cerr) {
		return false
	}
	for _, e := range cueerrors.Errors(cerr) {
		for _, p := range cueerrors.Positions(e) {
			if p.Filename() == file && p.Line() == line {
				return true
			}
		}
	}
	return false
}

func TestKernel_DataSources_AreApplied(t *testing.T) {
	k := newRenderKernel(t)
	cases := map[string]string{
		"p.json":         `{"values": {"replicas": 5}}`,
		"bare.json":      `{"replicas": 5}`,
		"p.yaml":         "values:\n  replicas: 5\n",
		"bare.yml":       "# prod\nreplicas: 5\n",
		"UPPER.YAML":     "replicas: 5\n",
		"UPPER.JSON":     `{"replicas": 5}`,
		"separator.yaml": "---\nreplicas: 5\n",
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			dir := copyRenderInstance(t, "instance_partial")
			inst, err := k.AcquireInstanceFromDir(context.Background(), dir, loadSource(t, k, name, body))
			require.NoError(t, err)
			n, err := inst.Package.LookupPath(cue.ParsePath("values.replicas")).Int64()
			require.NoError(t, err)
			assert.Equal(t, int64(5), n)
		})
	}
}

func TestKernel_DataSources_SynthesizeAndValidate(t *testing.T) {
	k, mod := publishSynthModule(t, "demo", "0.1.0",
		"#components: {}\n#config: {image: string, replicas: int | *1, ratio?: float, note?: string, labels?: [string]: string}\ndebugValues: {}\n")

	yaml := loadSource(t, k, "a.yaml", "image: nginx\nratio: 1.0\nnote: \"string | *\\\\(x)\"\nlabels:\n  app.kubernetes.io/name: a\n  if: b\n  try: c\n  \"#x\": d\n  _y: e\n")
	cueSrc := loadSource(t, k, "b.cue", "replicas: 3\n")
	inst, err := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
		Module: mod, Name: "myrel", Namespace: "default",
		Values: []kernel.Source{yaml, cueSrc},
	})
	require.NoError(t, err)
	out, err := inst.Package.LookupPath(cue.ParsePath("values")).MarshalJSON()
	require.NoError(t, err)
	assert.JSONEq(t, `{"image":"nginx","replicas":3,"ratio":1.0,"note":"string | *\\(x)",
		"labels":{"app.kubernetes.io/name":"a","if":"b","try":"c","#x":"d","_y":"e"}}`, string(out))

	require.NoError(t, k.ValidateConfigDetailed(mod.ConfigSchema(), []kernel.Source{yaml, cueSrc}))

	t.Run("an int stays an int and a float stays a float", func(t *testing.T) {
		bad := loadSource(t, k, "f.json", "{\n \"image\": \"n\",\n \"replicas\": 3.0\n}")
		err := k.ValidateConfigDetailed(mod.ConfigSchema(), []kernel.Source{bad})
		require.Error(t, err)
		assert.True(t, errorLine(err, bad.Origin, 3), "%s", cueerrors.Details(err, nil))
	})
}

func TestKernel_DataSources_ErrorsNameFileAndLine(t *testing.T) {
	k := newRenderKernel(t)
	ctx := context.Background()
	bodies := map[string]string{
		"bad.json": "{\n \"values\": {\n  \"replicas\": \"abc\"\n }\n}\n",
		"bad.yaml": "values:\n  # note\n  replicas: abc\n",
	}
	for name, body := range bodies {
		t.Run("schema violation "+name, func(t *testing.T) {
			dir := copyRenderInstance(t, "instance_partial")
			src := loadSource(t, k, name, body)
			_, err := k.AcquireInstanceFromDir(ctx, dir, src)
			require.Error(t, err)
			assert.True(t, errorLine(err, src.Origin, 3), "%s", cueerrors.Details(err, nil))
		})
	}

	t.Run("unknown key", func(t *testing.T) {
		dir := copyRenderInstance(t, "instance_partial")
		src := loadSource(t, k, "typo.yaml", "replicas: 2\nreplcas: 5\n")
		_, err := k.AcquireInstanceFromDir(ctx, dir, src)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "field not allowed")
		assert.True(t, errorLine(err, src.Origin, 2), "%s", cueerrors.Details(err, nil))
	})

	t.Run("two files conflict, neither overrides", func(t *testing.T) {
		dir := copyRenderInstance(t, "instance_partial")
		a := loadSource(t, k, "a.yaml", "replicas: 3\n")
		b := loadSource(t, k, "b.cue", "\nreplicas: 4\n")
		_, err := k.AcquireInstanceFromDir(ctx, dir, a, b)
		require.Error(t, err)
		assert.True(t, errorLine(err, a.Origin, 1), "%s", cueerrors.Details(err, nil))
		assert.True(t, errorLine(err, b.Origin, 2), "%s", cueerrors.Details(err, nil))
	})

	t.Run("conflict with the package's own values", func(t *testing.T) {
		dir := copyRenderInstance(t, "instance_partial")
		src := loadSource(t, k, "img.json", `{"image": "other"}`)
		_, err := k.AcquireInstanceFromDir(ctx, dir, src)
		require.Error(t, err)
		assert.True(t, errorLine(err, src.Origin, 1), "%s", cueerrors.Details(err, nil))
	})
}

func TestKernel_LoadSourceFromFile_DataRefusals(t *testing.T) {
	k := kernel.New()
	cases := []struct {
		name, file, body, want string
		line                   int
	}{
		{"two documents", "a.yaml", "replicas: 1\n---\nreplicas: 2\n", "more than one YAML document", 0},
		{"trailing second document", "a.yaml", "replicas: 1\n---\n", "more than one YAML document", 0},
		{"yaml list", "a.yaml", "- 1\n", "not a map", 1},
		{"json list", "a.json", "[1]", "not a map", 1},
		{"yaml scalar", "a.yaml", "hello\n", "not a map", 1},
		{"json null", "a.json", "null", "not a map", 1},
		{"yaml duplicate key", "a.yaml", "a: 1\nb: 2\na: 1\n", `duplicate key "a"`, 3},
		{"json duplicate nested key", "a.json", "{\"x\": {\"a\": 1,\n\"a\": 2}}", `duplicate key "a"`, 2},
		{"json syntax", "a.json", "{\n \"a\": }", "invalid JSON", 2},
		{"cue is not json", "a.json", "{a: 1}", "invalid JSON", 1},
		{"yaml syntax", "a.yaml", "a: [", "a.yaml", 0},
		{"field beside values in yaml", "a.yaml", "values: {}\nreplicas: 7\n", `"replicas"`, 2},
		{"field beside values in json", "a.json", "{\"values\": {},\n\"replicas\": 7}", `"replicas"`, 2},
		{"unknown extension", "a.toml", "replicas = 7\n", ".cue, .json, .yaml or .yml", 0},
		{"text file that was ignored", "a.txt", "replicas: 7\n", ".cue, .json, .yaml or .yml", 0},
		{"no extension", "values", "replicas: 7\n", ".cue, .json, .yaml or .yml", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeSource(t, tc.file, tc.body)
			src, err := k.LoadSourceFromFile(path)
			require.Error(t, err)
			assert.Equal(t, kernel.Source{}, src)
			assert.Contains(t, err.Error(), path)
			assert.Contains(t, err.Error(), tc.want)
			if tc.line > 0 {
				assert.True(t, errorLine(err, path, tc.line), "%s", cueerrors.Details(err, nil))
			}
			// A hand-built source meets the same refusal where it is used.
			used := k.ValidateConfigDetailed(cuecontext.New().CompileString("{...}"),
				[]kernel.Source{{Origin: path, Data: []byte(tc.body)}})
			require.Error(t, used)
			assert.Contains(t, used.Error(), tc.want)
		})
	}
}

func TestKernel_DataSources_EmptyIsNoValues(t *testing.T) {
	k := newRenderKernel(t)
	for name, body := range map[string]string{
		"e.json": "", "blank.json": " \n", "e.yaml": "", "comments.yaml": "# nothing yet\n", "empty.toml": "",
	} {
		t.Run(name, func(t *testing.T) {
			src := loadSource(t, k, name, body)
			got, err := k.SourceJSON(src)
			require.NoError(t, err)
			assert.Nil(t, got)
			_, err = k.AcquireInstanceFromDir(context.Background(), copyRenderInstance(t, "instance_partial"), src)
			require.NoError(t, err)
		})
	}
}

// An origin that names no file is CUE source whatever it is called, as before.
func TestKernel_LoadSourceFromBytes_ExtensionWithoutFileStaysCUE(t *testing.T) {
	k := kernel.New()
	src, err := k.LoadSourceFromBytes("cm/values.yaml", []byte(`replicas: int | *3`))
	require.NoError(t, err)
	got, err := k.SourceJSON(src)
	require.NoError(t, err)
	assert.JSONEq(t, `{"replicas":3}`, string(got))
}

func TestKernel_SourceJSON(t *testing.T) {
	k := kernel.New()
	for name, body := range map[string]string{
		"a.cue":  "values: {replicas: 3, ratio: 1.0}\n",
		"a.yaml": "values:\n  replicas: 3\n  ratio: 1.0\n",
		"a.json": `{"replicas": 3, "ratio": 1.0}`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := k.SourceJSON(loadSource(t, k, name, body))
			require.NoError(t, err)
			assert.Equal(t, `{"replicas":3,"ratio":1.0}`, string(got))
		})
	}
	t.Run("not concrete", func(t *testing.T) {
		src := loadSource(t, k, "a.cue", "replicas: int\n")
		_, err := k.SourceJSON(src)
		require.Error(t, err)
		assert.True(t, errorLine(err, src.Origin, 1), "%s", cueerrors.Details(err, nil))
	})
}

func TestKernel_IgnoredSourceFields(t *testing.T) {
	k := kernel.New()
	cases := []struct {
		name, body string
		want       []string
	}{
		{"extra field", "values: {}\nreplicas: 7\n\"a b\": 1\n", []string{"replicas", `"a b"`}},
		{"used helper", "base: 3\nvalues: {replicas: base}\n", nil},
		{"definitions, hidden and let", "#D: int\n_h: 1\nlet l = 2\nopt?: int\nvalues: {replicas: l}\n", nil},
		{"no values field", "replicas: 7\n", nil},
		{"values only", "package p\n\nvalues: {replicas: 7}\n", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := k.IgnoredSourceFields(loadSource(t, k, "a.cue", tc.body))
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
	t.Run("data sources have none", func(t *testing.T) {
		got, err := k.IgnoredSourceFields(loadSource(t, k, "a.yaml", "replicas: 7\n"))
		require.NoError(t, err)
		assert.Nil(t, got)
	})
}
