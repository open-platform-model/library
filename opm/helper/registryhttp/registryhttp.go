// Package registryhttp gives a frontend that talks to a registry itself the
// HTTP transport that the library's own registry clients use. It is opt-in: a
// frontend whose registry traffic all goes through the kernel needs nothing
// from here.
package registryhttp

import (
	"net/http"

	"github.com/open-platform-model/library/opm/internal/cueenv"
)

// Transport returns the HTTP transport for one registry client, such as the
// Transport of a modconfig.Config. It is a copy of [http.DefaultTransport]
// that limits the wait to connect (30 seconds), for the TLS handshake (10
// seconds) and for the response header (one minute), and not the transfer of
// a response body. A limit that [http.DefaultTransport] sets is kept in place
// of the library's.
//
// A request that runs into a limit fails with an error that names the
// registry host and says that it timed out. It is a [net.Error], and
// classifies as unreachable like the kernel's own fetch errors.
func Transport() http.RoundTripper {
	return cueenv.Transport()
}
