package kernel_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/kernel"
	"github.com/open-platform-model/library/opm/module"
)

// replaceOnce replaces old, which must be present, in the file at path.
func replaceOnce(t *testing.T, path, old, replacement string) {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), old)
	require.NoError(t, os.WriteFile(path, []byte(strings.Replace(string(data), old, replacement, 1)), 0o644))
}

// embeddingRegistry copies the render registry fixtures and makes the web_app
// module take its ConfigMap data from an embedded JSON file and from a glob of
// embedded YAML files. It returns the registry tree and the module directory.
func embeddingRegistry(t *testing.T) (reg, modDir string) {
	t.Helper()
	reg = t.TempDir()
	copyTree(t, renderFixtureDir(t, "registry"), reg)
	modDir = filepath.Join(reg, "testing.opmodel.dev_library-render_web_app_v0.1.0")
	file := filepath.Join(modDir, "module.cue")
	replaceOnce(t, file, "package web_app\n", "@extern(embed)\n\npackage web_app\n")
	replaceOnce(t, file, `data: MODE: "prod"`, `data: {MODE: _app.mode, PART: _parts["parts/a.yaml"].v}`)
	replaceOnce(t, file, "#config: {", "_app: _ @embed(file=\"data/app.json\")\n\n_parts: _ @embed(glob=\"parts/*.yaml\")\n\n#config: {")
	writeFiles(t, modDir, map[string]string{
		"data/app.json": `{"mode":"embedded"}`,
		"parts/a.yaml":  "v: one\n",
		"unnamed.bin":   "x",
	})
	return reg, modDir
}

// assertRendersEmbedded renders inst and checks that the ConfigMap carries
// what the module embeds.
func assertRendersEmbedded(t *testing.T, k *kernel.Kernel, inst *module.Instance) {
	t.Helper()
	res, err := k.Render(context.Background(), kernel.RenderInput{
		Instance: inst, Platform: acquireRenderPlatform(t, k, "platform"), RuntimeName: "render-test",
	})
	require.NoError(t, err)
	var configMaps []string
	for _, c := range res.Compiled {
		if strings.Contains(string(c.JSON), `"ConfigMap"`) {
			configMaps = append(configMaps, string(c.JSON))
		}
	}
	require.Len(t, configMaps, 1)
	assert.Contains(t, configMaps[0], `"MODE":"embedded"`)
	assert.Contains(t, configMaps[0], `"PART":"one"`)
}

// artifact-types spec, "A module that embeds a file renders".
func TestRender_ModuleThatEmbedsFiles(t *testing.T) {
	reg, modDir := embeddingRegistry(t)
	k := kernel.New(kernel.WithRegistry(registrytest.NewRegistryFromDir(t, reg, renderPrefix)))
	ctx := context.Background()

	synthesize := func(t *testing.T, mod *module.Module) *module.Instance {
		t.Helper()
		inst, err := k.SynthesizeInstance(ctx, kernel.InstanceInput{
			Module: mod, Name: "web-demo", Namespace: "default",
			Values: []kernel.Source{mustSource(t, k, "values.cue", `{replicas: 3}`)},
		})
		require.NoError(t, err)
		return inst
	}

	t.Run("module from a directory", func(t *testing.T) {
		mod, err := k.AcquireModuleFromDir(ctx, modDir)
		require.NoError(t, err)
		assertRendersEmbedded(t, k, synthesize(t, mod))
	})
	t.Run("module from the registry", func(t *testing.T) {
		mod, err := k.AcquireModuleFromRegistry(ctx, renderModPath+"@v0", "v0.1.0")
		require.NoError(t, err)
		assertRendersEmbedded(t, k, synthesize(t, mod))
	})
	t.Run("instance package that imports the module", func(t *testing.T) {
		assertRendersEmbedded(t, k, acquireRenderInstance(t, k, "instance"))
	})
}

// An instance package that embeds its own file renders, with and without a
// values source.
func TestRender_InstanceThatEmbedsAFile(t *testing.T) {
	k := newRenderKernel(t)
	dir := t.TempDir()
	copyTree(t, renderFixtureDir(t, "instance"), dir)
	file := filepath.Join(dir, "instance.cue")
	replaceOnce(t, file, "package instance\n", "@extern(embed)\n\npackage instance\n")
	replaceOnce(t, file, `image:    "nginx:1.27"`, `image:    _embedded.image`)
	replaceOnce(t, file, "values: {", "_embedded: _ @embed(file=\"embedded.json\")\n\nvalues: {")
	writeFiles(t, dir, map[string]string{"embedded.json": `{"image":"nginx:embedded"}`})

	for name, sources := range map[string][]kernel.Source{
		"without a values source": nil,
		"with a values source":    {mustSource(t, k, "values.cue", `{replicas: 2}`)},
	} {
		t.Run(name, func(t *testing.T) {
			inst, err := k.AcquireInstanceFromDir(context.Background(), dir, sources...)
			require.NoError(t, err)
			res, err := k.Render(context.Background(), kernel.RenderInput{
				Instance: inst, Platform: acquireRenderPlatform(t, k, "platform"), RuntimeName: "render-test",
			})
			require.NoError(t, err)
			var images int
			for _, c := range res.Compiled {
				images += strings.Count(string(c.JSON), `"nginx:embedded"`)
			}
			assert.Equal(t, 1, images, "the Deployment carries the embedded image")
		})
	}
}

// artifact-types spec, "A missing embedded file is a build error".
func TestKernel_AcquireModuleFromDir_MissingEmbeddedFile(t *testing.T) {
	root := writeTempModuleRoot(t, "", "@extern(embed)\n\n"+acquireModuleFixture+"\ndata: _ @embed(file=\"absent.json\")\n")

	mod, err := kernel.New().AcquireModuleFromDir(context.Background(), root)
	require.Error(t, err)
	assert.Nil(t, mod)
	assert.ErrorContains(t, err, "building module package from "+root)
	assert.ErrorContains(t, err, "absent.json")
}
