package cueenv_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/internal/cueenv"
)

// limitDefaultTransport makes http.DefaultTransport a copy of base with a
// short response header limit, which [cueenv.Transport] keeps.
func limitDefaultTransport(t *testing.T, base http.RoundTripper, limit time.Duration) {
	t.Helper()
	prev := http.DefaultTransport
	clone := base.(*http.Transport).Clone()
	clone.ResponseHeaderTimeout = limit
	http.DefaultTransport = clone
	t.Cleanup(func() { http.DefaultTransport = prev })
}

// silent is a handler that never answers until the request is gone.
func silent(release <-chan struct{}) http.HandlerFunc {
	return func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}
}

func get(t *testing.T, ctx context.Context, url string) (string, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	require.NoError(t, err)
	resp, err := (&http.Client{Transport: cueenv.Transport()}).Do(req)
	if err != nil {
		return "", err
	}
	defer func() { require.NoError(t, resp.Body.Close()) }()
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}

func TestTransport_LimitsAreSetAndTheCallersAreKept(t *testing.T) {
	_ = cueenv.Transport()
	std := http.DefaultTransport.(*http.Transport)
	assert.Zero(t, std.ResponseHeaderTimeout, "the process transport is never written to")

	prev := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = prev })
	http.DefaultTransport = &http.Transport{}
	got := cueenv.InnerForTest(cueenv.Transport()).(*http.Transport)
	assert.Equal(t, time.Minute, got.ResponseHeaderTimeout)
	assert.Equal(t, 10*time.Second, got.TLSHandshakeTimeout)
	assert.NotNil(t, got.DialContext)

	http.DefaultTransport = &http.Transport{ResponseHeaderTimeout: time.Hour}
	assert.Equal(t, time.Hour, cueenv.InnerForTest(cueenv.Transport()).(*http.Transport).ResponseHeaderTimeout)
}

func TestTransport_SilentServerTimesOutAndIsNamed(t *testing.T) {
	for _, h2 := range []bool{false, true} {
		release := make(chan struct{})
		srv := httptest.NewUnstartedServer(silent(release))
		var base = http.DefaultTransport
		if h2 {
			srv.EnableHTTP2 = true
			srv.StartTLS()
			base = srv.Client().Transport
		} else {
			srv.Start()
		}
		t.Run(srv.URL, func(t *testing.T) {
			limitDefaultTransport(t, base, 200*time.Millisecond)
			_, err := get(t, context.Background(), srv.URL)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "registry "+srv.Listener.Addr().String()+" timed out")
			var ne net.Error
			require.ErrorAs(t, err, &ne)
			assert.True(t, ne.Timeout())
		})
		close(release)
		srv.Close()
	}
}

func TestTransport_SlowBodyIsNotLimited(t *testing.T) {
	limitDefaultTransport(t, http.DefaultTransport, 100*time.Millisecond)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		for range 4 {
			time.Sleep(100 * time.Millisecond)
			_, _ = io.WriteString(w, "x")
			w.(http.Flusher).Flush()
		}
	}))
	defer srv.Close()

	body, err := get(t, context.Background(), srv.URL)
	require.NoError(t, err)
	assert.Equal(t, "xxxx", body)
}

func TestTransport_CallersDeadlineKeepsItsOwnError(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(silent(release))
	defer srv.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := get(t, ctx, srv.URL)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.NotContains(t, err.Error(), "timed out")
}
