package errors_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
)

// The worked example of the message, from the interface sheet of the change:
// the platform module opmodel.dev/platforms/p@v0, the kernel core
// opmodel.dev/core@v1 and the catalog opmodel.dev/catalogs/opm@v4 at 4.8.0 on
// opmodel.dev/core@v2.
const coreMajorExample = "catalog module opmodel.dev/catalogs/opm@v4 4.8.0 is built on opmodel.dev/core@v2, " +
	"and the kernel is built on opmodel.dev/core@v1: a core major is a breaking change, " +
	"so the platform opmodel.dev/platforms/p@v0 is refused; " +
	"use a release of opmodel.dev/catalogs/opm@v4 that is built on opmodel.dev/core@v1"

// exampleCoreMajorError returns the error of the worked example, with cause.
func exampleCoreMajorError(cause error) *oerrors.CoreMajorMismatchError {
	return &oerrors.CoreMajorMismatchError{
		Platform:   "opmodel.dev/platforms/p@v0",
		KernelCore: "opmodel.dev/core@v1",
		Modules: []oerrors.CoreMajorModule{
			{Module: "opmodel.dev/catalogs/opm@v4", Version: "4.8.0", Cores: []string{"opmodel.dev/core@v2"}},
		},
		Cause: cause,
	}
}

func TestCoreMajorMismatchError_CauseIsReachableThroughTheError(t *testing.T) {
	// Scenario: The cause is reachable through the error
	// Fails when: Unwrap does not return Cause, so errors.Unwrap and errors.Is do not reach the build error.
	cause := errors.New("building platform package from /tmp/p: #registry: field not allowed")
	err := exampleCoreMajorError(cause)

	assert.Same(t, cause, errors.Unwrap(err), "errors.Unwrap returns the cause")
	assert.True(t, errors.Is(err, cause), "errors.Is with the cause is true")
}

func TestCoreMajorMismatchError_NoCauseUnwrapsToNil(t *testing.T) {
	// Scenario: The cause is reachable through the error
	// Fails when: Unwrap returns something other than the Cause field when Cause is nil, the other edge of "Unwrap SHALL return Cause".
	err := exampleCoreMajorError(nil)

	assert.Nil(t, errors.Unwrap(err), "with no cause, errors.Unwrap returns nil")
}

func TestCoreMajorMismatchError_MessageNamesTheFactsAndTheAction(t *testing.T) {
	// Scenario: The message names the facts and the action
	// Fails when: the first sentence leaves out the module, its version, its core or the kernel's core, or the message names another action than a release of the module built on the kernel's core.
	msg := exampleCoreMajorError(nil).Error()

	first, _, found := strings.Cut(msg, ";")
	require.True(t, found, "the action follows the first sentence: %s", msg)
	for _, fact := range []string{"opmodel.dev/catalogs/opm@v4", "4.8.0", "opmodel.dev/core@v2", "opmodel.dev/core@v1"} {
		assert.Contains(t, first, fact, "the first sentence names %s", fact)
	}
	assert.Contains(t, msg, "use a release of opmodel.dev/catalogs/opm@v4 that is built on opmodel.dev/core@v1", "the one action")
	assert.Equal(t, coreMajorExample, msg, "the message of the worked example")
}

func TestCoreMajorMismatchError_TwoModulesOnAnotherCoreMajorAreBothNamed(t *testing.T) {
	// Scenario: Two modules on another core major are both named
	// Fails when: the message names only the first module of Modules, or leaves out the version or the core of the second.
	err := exampleCoreMajorError(nil)
	err.Modules = append(err.Modules, oerrors.CoreMajorModule{
		Module: "opmodel.dev/catalogs/zz@v1", Version: "1.3.0", Cores: []string{"opmodel.dev/core@v0"},
	})

	msg := err.Error()

	assert.True(t, strings.HasPrefix(msg, coreMajorExample), "the first module and the action come first: %s", msg)
	assert.True(t, strings.HasSuffix(msg, "; also opmodel.dev/catalogs/zz@v1 1.3.0 on opmodel.dev/core@v0"),
		"the second module follows with its version and its core: %s", msg)
}

func TestCoreMajorMismatchError_NoModuleNamesThePlatformAndTheKernelCore(t *testing.T) {
	// Scenario: An error with no module names the platform and the kernel core
	// Fails when: printing an error with no module in Modules panics, or the message leaves out the platform module, the kernel core or that the platform is refused.
	for name, modules := range map[string][]oerrors.CoreMajorModule{
		"nil Modules":   nil,
		"empty Modules": {},
	} {
		t.Run(name, func(t *testing.T) {
			err := &oerrors.CoreMajorMismatchError{
				Platform:   "opmodel.dev/platforms/p@v0",
				KernelCore: "opmodel.dev/core@v1",
				Modules:    modules,
			}

			var msg string
			require.NotPanics(t, func() { msg = err.Error() }, "printing an error with no module does not panic")
			assert.Contains(t, msg, "opmodel.dev/platforms/p@v0", "the message names the platform module")
			assert.Contains(t, msg, "opmodel.dev/core@v1", "the message names the kernel core")
			assert.Contains(t, msg, "refused", "the message says that the platform is refused")
		})
	}
}

func TestCoreMajorMismatchError_MessageEndsWithTheCause(t *testing.T) {
	// Scenario: The message ends with the cause
	// Fails when: the text of the cause is left out of the message, or does not come last.
	msg := exampleCoreMajorError(errors.New("field not allowed")).Error()

	assert.True(t, strings.HasPrefix(msg, coreMajorExample), "the facts and the action come first: %s", msg)
	assert.True(t, strings.HasSuffix(msg, ": field not allowed"), "the message ends with the cause: %s", msg)
}
