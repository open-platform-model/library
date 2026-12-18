package errors_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
)

// TestModuleCoreMissingError_MessageNamesBothCorePackagesAndEndsWithTheCause
// pins the message of a module that lists core at another major: it holds the
// module, the core package of the kernel and the listed core, names the one
// action for the instance owner and the module author, and ends with the text
// of the load failure.
func TestModuleCoreMissingError_MessageNamesBothCorePackagesAndEndsWithTheCause(t *testing.T) {
	// Scenario: The missing-core message names both core packages and ends with the cause
	// Fails when: the message keeps the two actions (pin a catalog, or add core to the dependencies of the module) in place of the one action, drops a core package or the module, or does not end with the cause.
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
	assert.Contains(t, msg,
		"use a release of the module that lists opmodel.dev/core@v2; its author adds opmodel.dev/core@v2 directly or through a catalog that is built on it",
		"the message names the one action for both readers")
	assert.NotContains(t, msg, "pin a release of a catalog", "the old first action is gone")
	assert.NotContains(t, msg, "to the dependencies of the module", "the old second action is gone")
	assert.True(t, strings.HasSuffix(msg, "load failed"),
		"the message ends with the load failure, got %q", msg)
}

// TestModuleCoreMissingError_NoListedCoreStillNamesTheFacts pins the message
// of an error whose dependency list holds no core: it still names the module,
// the core package of the kernel and the one action on that package, and ends
// with the cause.
func TestModuleCoreMissingError_NoListedCoreStillNamesTheFacts(t *testing.T) {
	// Scenario: The missing-core message names both core packages and ends with the cause
	// Fails when: a message with no listed core keeps the two actions in place of the one action on opmodel.dev/core@v1, or does not end with the cause.
	err := &oerrors.ModuleCoreMissingError{
		Module: "example.com/modules/app@v1",
		Core:   "opmodel.dev/core@v1",
		Err:    errors.New("load failed"),
	}

	msg := err.Error()

	assert.Contains(t, msg, "example.com/modules/app@v1")
	assert.Contains(t, msg, "opmodel.dev/core@v1")
	assert.Contains(t, msg,
		"use a release of the module that lists opmodel.dev/core@v1; its author adds opmodel.dev/core@v1 directly or through a catalog that is built on it",
		"the message names the one action on the core package of the kernel")
	assert.NotContains(t, msg, "pin a release of a catalog", "the old first action is gone")
	assert.True(t, strings.HasSuffix(msg, "load failed"),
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
