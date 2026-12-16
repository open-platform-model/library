package errors_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
)

// TestModuleCoreMissingError_MessageNamesBothCorePackagesAndEndsWithTheCause
// pins the scenario "The missing-core message names both core packages and
// ends with the cause": the message holds the module, the core package of the
// kernel and the listed core, names the one action, and ends with the text of
// the load failure.
func TestModuleCoreMissingError_MessageNamesBothCorePackagesAndEndsWithTheCause(t *testing.T) {
	err := &oerrors.ModuleCoreMissingError{
		Module: "example.com/modules/app@v1",
		Core:   "opmodel.dev/core@v2",
		Listed: []string{"opmodel.dev/core@v1"},
		Err:    errors.New("load failed"),
	}

	msg := err.Error()

	for _, fact := range []string{
		"example.com/modules/app@v1",
		"opmodel.dev/core@v2",
		"opmodel.dev/core@v1",
	} {
		assert.Contains(t, msg, fact, "the message names %q", fact)
	}
	assert.Contains(t, msg, "pin a release of a catalog that is built on opmodel.dev/core@v2",
		"the message names the first action")
	assert.Contains(t, msg, "add opmodel.dev/core@v2 to the dependencies of the module",
		"the message names the second action")
	assert.True(t, len(msg) >= len("load failed") && msg[len(msg)-len("load failed"):] == "load failed",
		"the message ends with the load failure, got %q", msg)
}

// TestModuleCoreMissingError_NoListedCoreStillNamesTheFacts pins the message
// of an error whose dependency list holds no core: it still names the module
// and the core package of the kernel, and ends with the cause.
func TestModuleCoreMissingError_NoListedCoreStillNamesTheFacts(t *testing.T) {
	err := &oerrors.ModuleCoreMissingError{
		Module: "example.com/modules/app@v1",
		Core:   "opmodel.dev/core@v1",
		Err:    errors.New("load failed"),
	}

	msg := err.Error()

	assert.Contains(t, msg, "example.com/modules/app@v1")
	assert.Contains(t, msg, "opmodel.dev/core@v1")
	assert.Contains(t, msg, "pin a release of a catalog that is built on opmodel.dev/core@v1")
	assert.True(t, len(msg) >= len("load failed") && msg[len(msg)-len("load failed"):] == "load failed",
		"the message ends with the load failure, got %q", msg)
}

// TestModuleCoreMissingError_UnwrapReturnsTheCause pins that Unwrap returns
// Err, so errors.Is and errors.As reach the load failure.
func TestModuleCoreMissingError_UnwrapReturnsTheCause(t *testing.T) {
	cause := errors.New("load failed")
	err := &oerrors.ModuleCoreMissingError{
		Module: "example.com/modules/app@v1",
		Core:   "opmodel.dev/core@v2",
		Err:    cause,
	}

	require.Same(t, cause, err.Unwrap())
	assert.ErrorIs(t, err, cause)
}
