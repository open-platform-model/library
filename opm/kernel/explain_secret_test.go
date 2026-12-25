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
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/kernel"
)

// secretsBody uses the real core.#Secret, at every place a secret can stand,
// and fields that take their value from a secret.
const secretsBody = `
#config: {
	password: core.#Secret & {$secretName: "app", $dataKey: "password"}
	optpw?: core.#Secret & {$secretName: "app", $dataKey: "optpw"}
	bare?: core.#Secret
	db?: {user: string, password: core.#Secret & {$secretName: "app", $dataKey: "p"}}
	strOrSec?: string | core.#Secret
	lit?: core.#SecretLiteral & {$secretName: "app", $dataKey: "lit"}
	users?: [...{name: string, pw: core.#Secret}]
	byname?: [string]: core.#Secret
	bypattern?: {[=~"pw$"]: core.#Secret}
	mixed?: {[=~"^x"]: core.#Secret, plain?: string}
	embedded?: {core.#Secret, extra?: int}
	inline?: {$opm: "secret", $secretName: "a", $dataKey: "b", value!: string & =~"^.{12,}$"}
	token?: string
	confirm?: token
	other?: != token
	copy?: password.value
	count?: int
	like?: =~token
}
debugValues: {}
#components: foo: {metadata: name: "foo"}
`

// marker stands in for a secret: no explanation may hold it.
const marker = "HUNTER2marker"

// secretValues are refused values that hold the marker.
var secretValues = []string{
	`password: "M"`, `password: 90210777`, `password: value: 90210777`, `password: ["M"]`,
	`password: {value: "M", secretName: "x", remoteKey: "k"}`, `password: {value: "M", secretName: 5}`,
	`password: {valu: "M"}`, `password: {$secretName: "M"}`, `password: {value: "M"}, password: {value: "M2"}`,
	`password: value: "M", optpw: "M"`, `password: value: "M", optpw: value: 90210777`, `bare: "M"`, `bare: value: 90210777`,
	`db: {user: "x", password: "M"}`, `db: {user: "x", password: value: 90210777}`, `db: ["M"]`, `db: "user:M"`,
	`strOrSec: 90210777`, `lit: "M"`, `lit: value: 90210777`, `users: [{name: "a", pw: "M"}]`, `users: {name: "a", pw: "M"}`,
	`users: [{name: "a", pw: value: 90210777}]`, `byname: a: "M"`, `byname: a: value: 90210777`, `byname: "M"`,
	`bypattern: apw: "M"`, `bypattern: apw: value: 90210777`, `bypattern: "M"`, `mixed: x1: "M"`, `mixed: x1: value: 90210777`, `mixed: "M"`,
	`embedded: "M"`, `embedded: value: 90210777`, `inline: value: "M"`, `inline: "M"`,
	`token: "M", confirm: "nope"`, `token: "nope", confirm: "M"`, `token: "M", other: "M"`,
	`password: value: "M", copy: "nope"`, `password: value: "nope", copy: "M"`, `token: "M", like: "x"`,
	`[{password: "M"}]`, `"M"`, `password: value: "M", nosuch: "M"`,
	// Text without its quotes, and other raw words where a value belongs.
	`password: value: M`, `password: value: "M`, `password: value: [M]`, `password: {M: "x"}`, `password: value: {M: 1}`,
	`password: value: "a-\(M)"`, `password: value: M.x`, `password: value: x.M`, `password: value: M()`,
	`password: value: strings.ToUpper(M)`, `password: value: len(M)`, `password: value: M M`, `password: value: #M`,
	`password: value: _M`, `bare: value: M + 1`,
	// A plain field that the user fills from the secret.
	`password: value: "M", count: password.value`, `password: value: "M", count: "\(password.value)"`,
	`password: value: "M", token: password.value & "x"`, `password: value: "M", let P = password.value, count: P`,
	`password: value: "M", count: password.value + ""`, `password: value: "M", count: [password.value][0]`, `password: M`, `db: {user: "x", password: {M: "x"}}`, `byname: a: {M: "x"}`,
}

// secretFiles are pairs of sources that differ in a secret.
var secretFiles = [][2]string{
	{`password: value: "M"`, `password: value: "M3"`},
	{`values: password: value: "M"`, `values: password: value: "M3"`},
	{`password: "M"`, `password: value: "x"`},
	{`password: value: "M", copy: "M"`, `copy: "M3"`},
}

func assertNoMarker(t *testing.T, label string, err error) {
	t.Helper()
	if err == nil {
		return
	}
	x := oerrors.Explain(err)
	require.NotEmpty(t, x.Findings, "%s: %v", label, err)
	for _, f := range x.Findings {
		assert.NotEmpty(t, f.Message, "%s: %v", label, err)
	}
	all := fmt.Sprintf("%s %+v", x.String(), x)
	assert.NotContains(t, all, marker, "%s: %v", label, err)
	assert.NotContains(t, all, "90210777", "%s: %v", label, err)
}

func TestExplain_NoSecretInAnyVerb(t *testing.T) {
	k, mod, modPath := publishSynthModuleAt(t, "secrets", "0.1.0", secretsBody)
	ctx := context.Background()
	config := mod.Package.LookupPath(cue.ParsePath("#config"))
	fill := strings.NewReplacer("M2", marker+"two", "M3", marker+"three", "M", marker)

	synth := func(sources ...kernel.Source) error {
		_, err := k.SynthesizeInstance(ctx, kernel.InstanceInput{Module: mod, Name: "x", Namespace: "n", Values: sources})
		return err
	}
	directory := func(values string, sources ...kernel.Source) error {
		dir := writeImportedInstance(t, t.TempDir(), "authored.opmodel.dev/instance@v0", modPath, "0.1.0", "myrel", "default", values, nil)
		_, err := k.AcquireInstanceFromDir(ctx, dir, sources...)
		return err
	}
	for _, raw := range secretValues {
		v := fill.Replace(raw)
		if !strings.HasPrefix(v, "[") && !strings.HasPrefix(v, `"`) {
			v = "{" + v + "}"
		}
		// A text that does not parse is refused by the loader.
		src, loadErr := k.LoadSourceFromBytes("spec.values", []byte(v))
		if loadErr != nil {
			assertNoMarker(t, "load "+raw, loadErr)
			continue
		}
		assertNoMarker(t, "synthesize "+raw, synth(src))
		assertNoMarker(t, "validate "+raw, k.ValidateConfigDetailed(config, []kernel.Source{src}))
		assertNoMarker(t, "directory source "+raw, directory("{}", src))
		if strings.HasPrefix(v, "{") {
			assertNoMarker(t, "directory values "+raw, directory(v))
		}
	}
	for _, pair := range secretFiles {
		a := mustSource(t, k, "/values/a.cue", fill.Replace(pair[0]))
		b := mustSource(t, k, "/values/b.cue", fill.Replace(pair[1]))
		label := pair[0] + " + " + pair[1]
		assertNoMarker(t, "synthesize "+label, synth(a, b))
		assertNoMarker(t, "validate "+label, k.ValidateConfigDetailed(config, []kernel.Source{a, b}))
		assertNoMarker(t, "directory "+label, directory("{}", a, b))
		assertNoMarker(t, "directory and file "+label, directory("{"+strings.TrimPrefix(fill.Replace(pair[0]), "values: ")+"}", b))
	}
}

// Text without quotes is refused without being repeated, in the instance's
// values.cue, in the debugValues of a module and in a YAML or JSON file.
func TestExplain_NoSecretTypedWithoutQuotes(t *testing.T) {
	k, _, modPath := publishSynthModuleAt(t, "typed", "0.1.0", secretsBody)
	ctx := context.Background()
	for _, raw := range []string{
		`password: value: M`, `password: value: "M`, `password: value: [M]`, `password: {M: "x"}`,
		`password: value: "a-\(M)"`, `password: value: strings.ToUpper(M)`, `password: value: M M`,
	} {
		v := strings.ReplaceAll(raw, "M", marker)
		dir := writeImportedInstance(t, t.TempDir(), "authored.opmodel.dev/instance@v0", modPath, "0.1.0", "myrel", "default", "_", nil)
		writeFile(t, filepath.Join(dir, "values.cue"), "package instance\n\nvalues: {\n\t"+v+"\n}\n")
		_, err := k.AcquireInstanceFromDir(ctx, dir)
		require.Error(t, err, raw)
		assertNoMarker(t, "values.cue "+raw, err)

		_, err = k.AcquireModuleFromDir(ctx, secretModuleDir(t, v))
		assertNoMarker(t, "debugValues "+raw, err)
	}
	for name, content := range map[string]string{
		"bare.json":  `{"password": {"value": M}}`,
		"quote.json": `{"password": {"value": "M}}`,
		"quote.yaml": "password:\n  value: \"M\n",
		"alias.yaml": "password:\n  value: *M\n",
		"key.yaml":   "password:\n  M: x\n",
	} {
		path := filepath.Join(t.TempDir(), name)
		require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(content, "M", marker)), 0o600))
		src, err := k.LoadSourceFromFile(path)
		if err == nil {
			mod := acquireSynthModule(t, k, modPath, "0.1.0")
			_, err = k.SynthesizeInstance(ctx, kernel.InstanceInput{Module: mod, Name: "x", Namespace: "n", Values: []kernel.Source{src}})
		}
		require.Error(t, err, name)
		assertNoMarker(t, name, err)
	}
}

// secretModuleDir writes a module directory with a secret and debugValues.
func secretModuleDir(t *testing.T, debug string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "cue.mod", "module.cue"), "module: \"example.com/modules/loc@v0\"\nlanguage: version: \"v0.17.0\"\ndeps: \"opmodel.dev/core@v1\": v: \""+registrytest.DefaultCoreVersion+"\"\n")
	writeFile(t, filepath.Join(dir, "module.cue"), `package loc

import core "opmodel.dev/core@v1"

core.#Module
metadata: {
	name:       "loc"
	modulePath: "example.com/modules/loc@v0"
	version:    "0.1.0"
}
#config: password: core.#Secret & {$secretName: "a", $dataKey: "b"}
debugValues: {
	`+debug+`
}
`)
	return dir
}

// Values files that no parser can read quote none of their words.
func TestExplain_NoSecretFromABrokenFile(t *testing.T) {
	k := newSynthKernel(t)
	dir := t.TempDir()
	for name, content := range map[string]string{
		"anchor.yaml": "password: *" + marker + "\n",
		"tag.yaml":    "password: !!int " + marker + "\n",
		"open.yaml":   "password: [" + marker + "\n",
		"two.cue":     "password: \"a\" " + marker + "\n",
		"str.cue":     "password: {value \"" + marker + "\"}\n",
		"bad.json":    "{\"password\": " + marker + "}",
	} {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		_, err := k.LoadSourceFromFile(path)
		assertNoMarker(t, name, err)
	}
}

// A choice in a component can take its arms from a value of the user, a secret
// one too, and no finding of it may hold one.
func TestExplain_NoValueAsAnArmOfAChoice(t *testing.T) {
	for i, component := range []string{
		`metadata: annotations: k: "c" & (#config.password.value | "b")`,
		`metadata: annotations: k: #config.other & (#config.password.value | "b")`,
		`metadata: annotations: k: "c" & (#config.other | "b")`,
		`let held = #config.password.value
		metadata: annotations: k: "c" & (held | "b")`,
		`metadata: annotations: k: #config.other & ("k-\\(#config.password.value)" | "b")`,
		`metadata: annotations: k: "c" & or([#config.password.value, #config.other])`,
	} {
		body := `
#config: {password: core.#Secret & {$secretName: "app", $dataKey: "p"}, other: string}
debugValues: {}
#components: web: {metadata: name: "web", ` + component + `}
`
		k, mod, modPath := publishSynthModuleAt(t, fmt.Sprintf("arms%d", i), "0.1.0", body)
		vals := `{password: value: "HUNTER2", other: "OTHERVAL"}`
		_, synthErr := k.SynthesizeInstance(context.Background(), kernel.InstanceInput{
			Module: mod, Name: "x", Namespace: "n", Values: []kernel.Source{mustSource(t, k, "v.cue", vals)},
		})
		dir := writeImportedInstance(t, t.TempDir(), "authored.opmodel.dev/instance@v0", modPath, "0.1.0", "myrel", "default", vals, nil)
		_, dirErr := k.AcquireInstanceFromDir(context.Background(), dir)
		for _, err := range []error{synthErr, dirErr} {
			require.Error(t, err, component)
			for _, f := range oerrors.Explain(err).Findings {
				assert.NotContains(t, f.String(), "HUNTER2", component)
				assert.NotContains(t, f.String(), "OTHERVAL", component)
			}
		}
	}
}
