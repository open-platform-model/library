package registration_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/registration"
)

func TestAcquisition(t *testing.T) {
	cause := errors.New("boom")
	fetch := func(kind oerrors.FetchKind, status int) error {
		return fmt.Errorf("acquiring: %w", &oerrors.FetchError{Kind: kind, Status: status, Err: cause})
	}
	wrongKind := fmt.Errorf("expected kind %q: %w", "Catalog", oerrors.ErrWrongKind)

	cases := []struct {
		name      string
		err       error
		transient bool
		wrongKind bool
	}{
		{name: "unreachable", err: fetch(oerrors.FetchUnreachable, 0), transient: true},
		{name: "503", err: fetch(oerrors.FetchOther, 503), transient: true},
		{name: "429", err: fetch(oerrors.FetchOther, 429), transient: true},
		{name: "404", err: fetch(oerrors.FetchNotFound, 404)},
		{name: "401", err: fetch(oerrors.FetchUnauthorized, 401)},
		{name: "untyped", err: cause},
		{name: "wrong kind", err: wrongKind, wrongKind: true},
		{name: "wrong kind beside an outage", err: errors.Join(fetch(oerrors.FetchUnreachable, 0), wrongKind), wrongKind: true},
		{name: "invalid package", err: errors.Join(fetch(oerrors.FetchUnreachable, 0), oerrors.ErrInvalidPackage)},
		{name: "missing field", err: errors.Join(fetch(oerrors.FetchUnreachable, 0), oerrors.ErrMissingRequiredField)},
		{name: "identity", err: errors.Join(fetch(oerrors.FetchUnreachable, 0), &oerrors.IdentityError{})},
		{name: "unresolved demands", err: errors.Join(fetch(oerrors.FetchUnreachable, 0), &oerrors.UnresolvedDemandsError{})},
		{name: "unmatched components", err: errors.Join(fetch(oerrors.FetchUnreachable, 0), &oerrors.UnmatchedComponentsError{})},
		{name: "nil", err: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.transient, registration.Transient(tc.err))
			if tc.err == nil {
				return
			}
			got := registration.AcquisitionRefusal(claim("a"), tc.err)
			assert.False(t, got.Accepted)
			// The joined causes print on several lines; the prefix and the
			// cause's own text are the whole message.
			if tc.wrongKind {
				assert.Equal(t, registration.ReasonCatalogWrongKind, got.Reason)
				assert.Equal(t, "Claimed artifact "+k8up+" at 1.0.0 is not a catalog: "+tc.err.Error(), got.Message)
				return
			}
			assert.Equal(t, registration.ReasonCatalogUnresolved, got.Reason)
			assert.Equal(t, "Claimed catalog "+k8up+" at 1.0.0 could not be resolved: "+tc.err.Error(), got.Message)
		})
	}
}
