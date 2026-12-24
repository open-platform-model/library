package registryhttp_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	oerrors "github.com/open-platform-model/library/opm/errors"
	"github.com/open-platform-model/library/opm/helper/registryhttp"
)

func TestTransport_SilentRegistryIsUnreachable(t *testing.T) {
	std, ok := http.DefaultTransport.(*http.Transport)
	require.True(t, ok)
	short := std.Clone()
	short.ResponseHeaderTimeout = 50 * time.Millisecond
	http.DefaultTransport = short
	t.Cleanup(func() { http.DefaultTransport = std })

	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/v2/", http.NoBody)
	require.NoError(t, err)
	resp, err := (&http.Client{Transport: registryhttp.Transport()}).Do(req)
	if resp != nil {
		_ = resp.Body.Close()
	}
	require.ErrorContains(t, err, "registry "+strings.TrimPrefix(srv.URL, "http://")+" timed out")

	var fetch *oerrors.FetchError
	require.ErrorAs(t, oerrors.Classify(err), &fetch)
	require.Equal(t, oerrors.FetchUnreachable, fetch.Kind)
}
