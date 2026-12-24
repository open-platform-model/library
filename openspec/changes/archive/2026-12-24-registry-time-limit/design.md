## Context

`modconfig` takes a base `http.RoundTripper`, and `cue/load` builds a registry of its own, with the default transport, when its config holds none.

## Decisions

- One transport constructor in `opm/internal/cueenv`: a copy of `http.DefaultTransport`, so proxy and TLS settings hold.
- A limit that the process transport already sets is kept. That is also how a program sets another one.
- Every `load.Config` of the library names a registry, so no load falls back to the one of `cue/load`.
- No new option or field: nothing asks for another value yet.
