package kernel_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/platformmodule"
	"github.com/open-platform-model/library/opm/internal/registrytest"
	"github.com/open-platform-model/library/opm/kernel"
)

func TestRender_MissingValueOnTheKernelsCoreMajorStaysTransformError(t *testing.T) {
	// Scenario: A missing value on the kernel's core major stays a transform error
	// Fails when: a pair on a platform whose module and one enabled catalog are on the kernel's core, and whose output never becomes concrete, gives no *RenderError, no *TransformError of that pair, or an error that holds a *CoreMajorMismatchError.
	// Guard: the render of today gives the transform error, and the change must keep it.
	mapping := registrytest.NewRegistryFromDir(t, renderFixtureDir(t, "registry"), renderPrefix)
	plat, _, _, err := acquireCoreMajorPlatform(t, mapping, "core-major-render",
		platformmodule.Entry{Path: coreMajorCatKey, Version: coreMajorOnCore1, Enable: true})
	require.NoError(t, err, "a platform on the kernel's core is acquired")
	k := kernel.New(kernel.WithRegistry(mapping))
	inst := acquireRenderInstance(t, k, "scenarios", "incomplete")

	_, err = k.Render(context.Background(), kernel.RenderInput{Instance: inst, Platform: plat, RuntimeName: "rt"})

	require.Error(t, err)
	var rerr *kernel.RenderError
	require.ErrorAs(t, err, &rerr, "the failed render is a RenderError")
	var terr *oerrors.TransformError
	require.ErrorAs(t, err, &terr, "the cause holds the transform error of the pair")
	assert.Equal(t, "hole", terr.Component)
	assert.Equal(t, coreMajorCatPath+"/transformers/incomplete-transformer@"+coreMajorOnCore1, terr.Transformer)
	var mm *oerrors.CoreMajorMismatchError
	assert.False(t, errors.As(err, &mm), "the render holds no core major error")
}
