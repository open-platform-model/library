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
		src := mustSource(t, k, "spec.values", v)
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
