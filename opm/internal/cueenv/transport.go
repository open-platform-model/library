package cueenv

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"cuelang.org/go/mod/modconfig"
)

// The waits every registry request of the library is limited to when
// http.DefaultTransport sets none. None of them limits the transfer of a
// response body, so a large download over a slow link still completes.
const (
	connectLimit        = 30 * time.Second
	tlsHandshakeLimit   = 10 * time.Second
	responseHeaderLimit = time.Minute
)

// Transport returns the HTTP transport of one registry client: a copy of
// http.DefaultTransport, so its proxy and TLS settings hold, that limits the
// wait to connect, for the TLS handshake and for the response header. A limit
// http.DefaultTransport already sets is kept, and a DefaultTransport that is
// not an *http.Transport is used as it is. A request that runs into a limit
// fails with an error that names the registry host and says that it timed
// out; it is still a net.Error, so it classifies as unreachable.
func Transport() http.RoundTripper {
	std, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return namingTransport{http.DefaultTransport}
	}
	t := std.Clone()
	if t.DialContext == nil && t.Dial == nil { //nolint:staticcheck // a caller's deprecated Dial is still a dialer to keep
		t.DialContext = (&net.Dialer{Timeout: connectLimit, KeepAlive: connectLimit}).DialContext
		t.ForceAttemptHTTP2 = true
	}
	if t.TLSHandshakeTimeout == 0 {
		t.TLSHandshakeTimeout = tlsHandshakeLimit
	}
	if t.ResponseHeaderTimeout == 0 {
		t.ResponseHeaderTimeout = responseHeaderLimit
	}
	return namingTransport{t}
}

// ModuleRegistry is modconfig.NewRegistry with [Transport] when cfg names no
// transport.
func ModuleRegistry(cfg modconfig.Config) (modconfig.CachedRegistry, error) {
	if cfg.Transport == nil {
		cfg.Transport = Transport()
	}
	return modconfig.NewRegistry(&cfg)
}

// LazyModuleRegistry is the registry for one load whose caller holds none,
// in place of the one cue/load would build from env, which waits for a silent
// registry for ever. Like that one it is built only when the load needs it.
func LazyModuleRegistry(env []string) modconfig.Registry {
	return &modconfig.LazyRegistry{New: func() (modconfig.CachedRegistry, error) {
		return ModuleRegistry(modconfig.Config{Env: env})
	}}
}

type namingTransport struct{ base http.RoundTripper }

func (t namingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	// The caller's own deadline is not the registry's silence.
	var ne net.Error
	if err != nil && req.Context().Err() == nil && errors.As(err, &ne) && ne.Timeout() {
		return resp, &timeoutError{host: req.URL.Host, err: err}
	}
	return resp, err
}

// timeoutError is a registry that did not answer within a limit of
// [Transport]. It is a net.Error.
type timeoutError struct {
	host string
	err  error
}

func (e *timeoutError) Error() string   { return fmt.Sprintf("registry %s timed out: %v", e.host, e.err) }
func (e *timeoutError) Unwrap() error   { return e.err }
func (e *timeoutError) Timeout() bool   { return true }
func (e *timeoutError) Temporary() bool { return true }
