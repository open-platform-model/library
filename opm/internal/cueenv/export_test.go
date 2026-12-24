package cueenv

import "net/http"

// InnerForTest returns the transport that [Transport] wraps.
func InnerForTest(t http.RoundTripper) http.RoundTripper { return t.(namingTransport).base }
