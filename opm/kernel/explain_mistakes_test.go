package kernel_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/kernel"
)

// mistakesBody is a module whose component reads its values, as a real one
// does.
const mistakesBody = `
#config: {
	image: {repository: string | *"nginx", tag: string | *"1.27", pullPolicy: *"IfNotPresent" | "Always" | "Never"}
	replicas: int & >=1 & <=10 | *1
	port: int & >0 & <65536 | *8080
	host!: string
	mode: *"dev" | "prod"
	plain: int
	storage?: {size: string}
	password?: core.#Secret & {$secretName: "app", $dataKey: "p"}
}
debugValues: {}
#components: web: {
	metadata: name: "web"
	_x: {
		image: "\(#config.image.repository):\(#config.image.tag)"
		replicas: #config.replicas
		port: #config.port
		host: #config.host
		mode: #config.mode
		plain: #config.plain
	}
}
`

// The everyday mistakes of an instance package, made in its values.cue, in a
// second CUE file and in a YAML file: each names the field, the user's own
// file and line, and what is wrong.
func TestExplain_EverydayMistakes(t *testing.T) {
	k, _, modPath := publishSynthModuleAt(t, "mistakes", "0.1.0", mistakesBody)
	const host, plain = `host: "a.b"`, `plain: 1`

	for _, tc := range []struct {
		name string
		// cue and yaml are the mistake, one line each.
		cue, yaml string
		path      string
		want      string
	}{
		{"wrong type, with default", `replicas: "three"`, `replicas: "three"`, "values.replicas", `got string "three", want int`},
		{"wrong type, plain field", `plain: "x"`, `plain: "x"`, "values.plain", `got string "x", want int`},
		{"misspelt field", `replcas: 3`, `replcas: 3`, "values.replcas", `the module has no field "replcas", did you mean "replicas"?`},
		{"out of bounds", `replicas: 50`, `replicas: 50`, "values.replicas", `50 is out of bounds, want <=10`},
		{"not one of", `mode: "live"`, `mode: live`, "values.mode", `got string "live", want one of "dev", "prod"`},
		{"image as a string", `image: "nginx:1.28"`, `image: "nginx:1.28"`, "values.image", `got a string, want a group of fields: repository, tag, pullPolicy`},
		{"tag as a number", `image: tag: 1.28`, `image: {tag: 1.28}`, "values.image.tag", `got float 1.28, want string`},
		{"group as a string", `storage: "10Gi"`, `storage: 10Gi`, "values.storage", `got a string, want a group of fields: size`},
		{"secret as a string", `password: "HUNTER2"`, `password: HUNTER2`, "values.password", `got a string, want a group of fields`},
	} {
		base := []string{host}
		if tc.path != "values.plain" {
			base = append(base, plain)
		}
		for form, file := range map[string]string{"values.cue": "values.cue", "second CUE file": "prod.cue", "YAML file": "prod.yaml"} {
			t.Run(tc.name+" in "+form, func(t *testing.T) {
				own := base
				var sources []kernel.Source
				// The mistake stands on the last line of its file.
				var line int
				if file == "values.cue" {
					own = append(append([]string{}, base...), tc.cue)
					line = len(own)
				}
				dir := mistakeInstance(t, modPath, own)
				path := filepath.Join(dir, "values.cue")
				if file != "values.cue" {
					content := "values: {\n\t" + tc.cue + "\n}\n"
					line = 2
					if file == "prod.yaml" {
						content, line = "# production\n"+tc.yaml+"\n", 2
					}
					path = filepath.Join(t.TempDir(), file)
					require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
					src, err := k.LoadSourceFromFile(path)
					require.NoError(t, err)
					sources = append(sources, src)
				}
				assertMistake(t, k, dir, sources, tc.path, tc.want, path, line)
			})
		}
	}

	t.Run("a value set twice in values.cue", func(t *testing.T) {
		dir := mistakeInstance(t, modPath, []string{host, plain, `port: 80`, `port: 81`})
		assertMistake(t, k, dir, nil, "values.port", "two different values: 81 and 80", filepath.Join(dir, "values.cue"), 0)
	})
	t.Run("a value set in values.cue and in a second file", func(t *testing.T) {
		dir := mistakeInstance(t, modPath, []string{host, plain, `port: 80`})
		path := filepath.Join(t.TempDir(), "prod.cue")
		require.NoError(t, os.WriteFile(path, []byte("values: port: 81\n"), 0o600))
		src, err := k.LoadSourceFromFile(path)
		require.NoError(t, err)
		assertMistake(t, k, dir, []kernel.Source{src}, "values.port",
			"two different values: 81 and 80 (one values file adds to another and cannot override it)", "", 0)
	})
	t.Run("three mistakes in one YAML file", func(t *testing.T) {
		dir := mistakeInstance(t, modPath, []string{host, plain})
		path := filepath.Join(t.TempDir(), "prod.yaml")
		require.NoError(t, os.WriteFile(path, []byte("image:\n  tag: 1.28\nreplicas: three\nreplcas: 2\n"), 0o600))
		src, err := k.LoadSourceFromFile(path)
		require.NoError(t, err)
		_, err = k.AcquireInstanceFromDir(context.Background(), dir, src)
		require.Error(t, err)
		lines := map[string]int{}
		for _, f := range oerrors.Explain(err).Findings {
			require.NotEmpty(t, f.Positions, "%s", f)
			assert.Equal(t, path, f.Positions[0].File, "%s", f)
			lines[f.String()] = f.Positions[0].Line
		}
		assert.Equal(t, map[string]int{
			`values.image.tag: got float 1.28, want string`:                               2,
			`values.replicas: got string "three", want int`:                               3,
			`values.replcas: the module has no field "replcas", did you mean "replicas"?`: 4,
		}, lines)
	})
	t.Run("a required value missing", func(t *testing.T) {
		dir := mistakeInstance(t, modPath, []string{plain})
		_, err := k.AcquireInstanceFromDir(context.Background(), dir)
		require.Error(t, err)
		assert.Contains(t, strings.Split(oerrors.Explain(err).String(), "\n"), "values.host: missing value: this field is required")
	})
}

// mistakeInstance writes an instance package whose values.cue holds lines.
func mistakeInstance(t *testing.T, modPath string, lines []string) string {
	t.Helper()
	dir := writeImportedInstance(t, t.TempDir(), "instance.local/web@v0", modPath, "0.1.0", "web", "demo", "_", nil)
	writeFile(t, filepath.Join(dir, "values.cue"), "package instance\n\nvalues: {\n\t"+strings.Join(lines, "\n\t")+"\n}\n")
	return dir
}

// assertMistake checks the one finding of a refused instance. A line of 0
// checks no place.
func assertMistake(t *testing.T, k *kernel.Kernel, dir string, sources []kernel.Source, path, want, file string, line int) {
	t.Helper()
	_, err := k.AcquireInstanceFromDir(context.Background(), dir, sources...)
	require.Error(t, err)
	got := oerrors.Explain(err).Findings
	require.Len(t, got, 1, "%v", err)
	assert.Equal(t, path+": "+want, got[0].String(), "%v", err)
	require.NotEmpty(t, got[0].Positions)
	if line > 0 {
		// values.cue has three lines ahead of its fields.
		if filepath.Base(file) == "values.cue" {
			line += 3
		}
		assert.Equal(t, file, got[0].Positions[0].File)
		assert.Equal(t, line, got[0].Positions[0].Line)
	}
}
