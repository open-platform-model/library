package errors

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlatformCoreTooOldError_Message(t *testing.T) {
	e := &PlatformCoreTooOldError{Platform: "prod", Field: "providedBy", Since: "1.2.0", Require: "1.2.0"}
	assert.Equal(t,
		`platform "prod" carries no "providedBy" (core derives it from release 1.2.0 on): re-pin opmodel.dev/core in the platform module to v1.2.0 or later`,
		e.Error())
}

// A missing field keeps its own Since as data, but the re-pin target is the
// floor the kernel enforces, so one re-pin is enough. The two releases
// differ here only to show which one the message names where.
func TestPlatformCoreTooOldError_RepinTargetIsTheFloor(t *testing.T) {
	e := &PlatformCoreTooOldError{Platform: "older", Field: "comparable", Since: "1.1.0", Require: "1.2.0"}
	assert.Equal(t,
		`platform "older" carries no "comparable" (core derives it from release 1.1.0 on): re-pin opmodel.dev/core in the platform module to v1.2.0 or later`,
		e.Error())
}

func TestPlatformCoreTooOldError_UnnamedPlatform(t *testing.T) {
	e := &PlatformCoreTooOldError{Field: "providedBy", Since: "1.2.0", Require: "1.2.0"}
	assert.Equal(t,
		`platform <unnamed> carries no "providedBy" (core derives it from release 1.2.0 on): re-pin opmodel.dev/core in the platform module to v1.2.0 or later`,
		e.Error())
}

func TestPlatformCoreTooOldError_EmptyRequireFallsBackToSince(t *testing.T) {
	e := &PlatformCoreTooOldError{Platform: "p", Field: "comparable", Since: "1.2.0"}
	assert.Contains(t, e.Error(), "to v1.2.0 or later")
}

func TestPlatformCoreTooOldError_RoutesThroughWrap(t *testing.T) {
	err := fmt.Errorf("render refused before staging: %w", &PlatformCoreTooOldError{Platform: "p", Field: "providedBy", Since: "1.2.0", Require: "1.2.0"})
	var got *PlatformCoreTooOldError
	require.True(t, errors.As(err, &got))
	assert.Equal(t, "providedBy", got.Field)
	assert.Equal(t, "1.2.0", got.Since)
	assert.Equal(t, "1.2.0", got.Require)
}
