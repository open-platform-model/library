package errors

import (
	"context"
	"errors"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"cuelabs.dev/go/oci/ociregistry"
	"cuelang.org/go/mod/modregistry"
)

// Classify recognises a registry fetch failure and returns it wrapped in a
// [*FetchError], and an author-defect resolution failure and returns it
// wrapped in a [*ResolutionError]. It takes the raw errors the CUE module
// machinery returns: a registry fetch (mod/modconfig, mod/modregistry), a
// cue/load instance error, and the output of `cue mod tidy`.
//
// It returns nil for nil. It returns err unchanged when the chain already
// holds a *FetchError or a *ResolutionError (so classifying twice changes
// nothing), when the chain holds context.Canceled (the caller's cancellation
// is not a fetch failure), and when it recognises nothing, so any other
// author defect (a syntax error, a conflict) is never wrapped and never
// transient.
//
// It reads the typed chain first: context.DeadlineExceeded, an
// ociregistry.HTTPError status, modregistry.ErrNotFound, the ociregistry
// not-found, unauthorized and denied codes, and net.Error. Only when no typed
// cause is found does it match text, because cue/load flattens the cause of a
// failed import into a string. One text form is also read on the typed
// chain: a failed HTTP round trip (a net.Error) whose text is the token
// endpoint's answer, described below. The fetch forms are matched first, so a
// registry failure anywhere in the text never reads as an author defect; the
// author-defect forms only after. Classify is the only place in the library
// that matches the text of a registry or cue/load error, so that a frontend
// never matches message text itself (enhancement 0021).
//
// A registry that uses token authentication has a token endpoint, and that
// endpoint's answer is a registry answer: it classifies by its status (401
// and 403 are [FetchUnauthorized]) and never as [FetchUnreachable], on the
// typed chain and in the text fallback alike. So the error of a module push
// through CUE's registry client, which keeps no typed cause, classifies
// here too. One case is lost before it reaches Classify: CUE's registry
// client reports a 403 or 404 on a version lookup as not found and drops
// the status, for the token endpoint's answer too, so that is
// [FetchNotFound].
func Classify(err error) error {
	if err == nil {
		return nil
	}
	var fe *FetchError
	var re *ResolutionError
	if errors.As(err, &fe) || errors.As(err, &re) {
		return err
	}
	if errors.Is(err, context.Canceled) {
		return err
	}
	if kind, status, ok := classifyTyped(err); ok {
		return &FetchError{Kind: kind, Status: status, Err: err}
	}
	msg := err.Error()
	if kind, status, ok := classifyText(msg); ok {
		return &FetchError{Kind: kind, Status: status, Err: err}
	}
	if kind, ok := classifyResolutionText(msg); ok {
		return &ResolutionError{Kind: kind, Err: err}
	}
	return err
}

// classifyTyped reads the typed chain, most specific cause first.
func classifyTyped(err error) (FetchKind, int, bool) {
	if errors.Is(err, context.DeadlineExceeded) {
		return FetchUnreachable, 0, true
	}
	var he ociregistry.HTTPError
	if errors.As(err, &he) {
		return kindOfStatus(he.StatusCode()), he.StatusCode(), true
	}
	switch {
	case errors.Is(err, modregistry.ErrNotFound),
		errors.Is(err, ociregistry.ErrNameUnknown),
		errors.Is(err, ociregistry.ErrManifestUnknown),
		errors.Is(err, ociregistry.ErrBlobUnknown):
		return FetchNotFound, 0, true
	case errors.Is(err, ociregistry.ErrUnauthorized),
		errors.Is(err, ociregistry.ErrDenied):
		return FetchUnauthorized, 0, true
	}
	var ne net.Error
	if errors.As(err, &ne) {
		// The HTTP round trip returned an error. That is no response,
		// unless the error is the token endpoint's answer, which the OCI
		// client flattens into the round trip's error on purpose when it
		// refreshes a token, so no typed status is left to read.
		if status, ok := errorStatus(textTokenAnswer, err.Error()); ok {
			return kindOfStatus(status), status, true
		}
		return FetchUnreachable, 0, true
	}
	return 0, 0, false
}

// kindOfStatus maps a registry answer to its kind.
func kindOfStatus(status int) FetchKind {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return FetchUnauthorized
	case http.StatusNotFound:
		return FetchNotFound
	default:
		return FetchOther
	}
}

// The text forms the embedded CUE (v0.17.1) produces when it flattens a fetch
// or resolution failure into a string. Each is pinned by TestCUEFailureForms and
// TestClassify_CUEFailureForms in classify_cue_test.go, which drive the
// embedded CUE; a CUE bump that changes one fails there, and this list moves
// with it.
const (
	// textUnreachable is the OCI client's prefix for a request whose HTTP
	// round trip returned an error. That is a request that got no HTTP
	// response, with one exception that textTokenAnswer takes first.
	textUnreachable = "cannot do HTTP request"
	// textModuleNotFound is modregistry.ErrNotFound's text, which a 403 or
	// 404 tag lookup also reads as.
	textModuleNotFound = "module not found"
	// textCannotFetch is cue/load's prefix around a fetch whose cause is
	// none of the above.
	textCannotFetch = "cannot fetch "
	// textImportUnprovided is modpkgload's ImportMissingError: no module of
	// the build provides an imported package. textVersionNotProvided takes
	// the exact-version form first, as a fetch failure.
	textImportUnprovided = "cannot find module providing package "
	// textImportAmbiguous is modpkgload's AmbiguousImportError: more than
	// one module of the build provides an imported package.
	textImportAmbiguous = "ambiguous import: "
	// textModuleFileUnparsed is the prefix graph expansion wraps around a
	// dependency module file that does not parse: modcache's for a fetched
	// one, and modpkgload's "... in replacement directory" for a local
	// replacement.
	textModuleFileUnparsed = "cannot parse module file"
	// textModuleGraph is the prefix around every failure of the expansion of
	// the module graph, of a fetch and of a module file alike.
	textModuleGraph = "cannot expand module graph"
	// textNotJSON is the OCI client's text for an answer that is no registry
	// answer, such as a web page.
	textNotJSON = "does not look like JSON"
)

// textCutRead matches what stops the read of an answer that has started: the
// OCI client's words for a body that ended early.
var textCutRead = regexp.MustCompile(`(failed to read body|failed to get module zip contents)[^\n]*(unexpected EOF|connection reset by peer)`)

// textImportedModuleFileUnparsed matches the direct import path's form of a
// dependency module file that does not parse: cue/load prefixes the parse
// error with the module's coordinate (cue/load modfilecache.go), and
// cue/build wraps it as "import failed". A local replacement directory's
// module file that does not parse takes the same form, naming the replaced
// coordinate. At that site nothing else starts with a coordinate, and the
// file-position form of an import failure ("import failed: <file>:3:8: ...")
// has the position after the version, so it never matches. The text after the coordinate is the author's module
// file content and is never read.
var textImportedModuleFileUnparsed = regexp.MustCompile(`import failed: [^\s:@]+@v[0-9]+\.[0-9]+\.[0-9]+[^\s:]*: `)

// textTokenAnswer matches a token request that was answered. With token
// authentication the OCI client asks the registry's token endpoint for a
// token inside the HTTP round trip, and returns that endpoint's answer as
// the round trip's error. The text is then the no-response prefix, the
// request, and the status at the end of the line:
// `cannot do HTTP request: Post "<url>": 403 Forbidden`, or, when the client
// was refreshing a token it held,
// `... Post "<url>": cannot acquire access token: 403 Forbidden`. The second
// form has no typed status even on a chain that is not flattened, so
// classifyTyped reads this pattern too. A request that got
// no response ends in its transport cause instead, never in a status, and
// the URL is quoted, so it cannot hold the tail. The registry did answer,
// so this form classifies by its status. The status text must be the one
// net/http gives the code.
//
// This is the one text match accepted beside the typed chain as an exception
// to "no message text" (enhancement 0021); adr/014 records why and its limits.
var textTokenAnswer = regexp.MustCompile(`(?m)cannot do HTTP request: [^\n]*: ([1-5][0-9]{2}) ([A-Za-z][A-Za-z' -]*)$`)

// textStatus matches an HTTP status as the OCI client writes a registry's
// error answer: ": 503 Service Unavailable: ". The status text must be the
// one net/http gives the code, so a number in a path never matches.
var textStatus = regexp.MustCompile(`(?:^|: )([1-5][0-9]{2}) ([A-Za-z][A-Za-z' -]*): `)

// textVersionNotProvided matches cue/load's "cannot find module providing
// package P" only where P names an exact version, which is a standalone
// path@version load (the schema loader's): there the registry was asked for
// that version and it does not provide the package, a fetch failure.
// Elsewhere the same words report an import no module of the build provides
// (a package missing from the main module's own path, an undeclared module,
// a package missing from a declared dependency). An import path carries at
// most a major version, so those never match here; classifyResolutionText
// types them as ResolutionImportUnprovided.
var textVersionNotProvided = regexp.MustCompile(`cannot find module providing package \S+@v[0-9]+\.[0-9]+\.[0-9]+`)

// classifyText is the fetch half of the text fallback, most specific form
// first: an answered token request before the no-response prefix it shares.
// It recognises only a failed registry interaction, and it runs before
// classifyResolutionText, so a fetch form anywhere in the text wins.
// It does not match cue/load's "cannot expand module graph" on its own: that
// prefix also wraps a dependency whose module file does not parse,
// which is an author defect (ResolutionModuleFileInvalid) and not a fetch, so
// it classifies only through the form it carries.
func classifyText(msg string) (FetchKind, int, bool) {
	if status, ok := errorStatus(textTokenAnswer, msg); ok {
		return kindOfStatus(status), status, true
	}
	if strings.Contains(msg, textUnreachable) {
		return FetchUnreachable, 0, true
	}
	if status, ok := errorStatus(textStatus, msg); ok {
		return kindOfStatus(status), status, true
	}
	// An answer that was cut is a failed connection. A dependency's file is
	// read while the graph is expanded, where the cut has no words around it.
	graph := strings.Contains(msg, textModuleGraph) && !strings.Contains(msg, textModuleFileUnparsed)
	if textCutRead.MatchString(msg) ||
		graph && (strings.HasSuffix(msg, "unexpected EOF") || strings.HasSuffix(msg, "connection reset by peer")) {
		return FetchUnreachable, 0, true
	}
	if strings.Contains(msg, textNotJSON) || graph && damagedAnswer.MatchString(msg) {
		return FetchOther, 0, true
	}
	if strings.Contains(msg, textModuleNotFound) || textVersionNotProvided.MatchString(msg) {
		return FetchNotFound, 0, true
	}
	if strings.Contains(msg, textCannotFetch) {
		return FetchOther, 0, true
	}
	return 0, 0, false
}

// errorStatus returns the first HTTP error status form matches in msg: a
// code of 400 or higher followed by the status text net/http gives it. form
// captures the code and the text.
func errorStatus(form *regexp.Regexp, msg string) (int, bool) {
	for _, m := range form.FindAllStringSubmatch(msg, -1) {
		status, err := strconv.Atoi(m[1])
		if err != nil || status < 400 || http.StatusText(status) != m[2] {
			continue
		}
		return status, true
	}
	return 0, false
}

// classifyResolutionText is the author-defect half of the text fallback. It
// runs only when classifyText found no fetch form. When a text carries
// several author-defect forms, the first in this order decides.
func classifyResolutionText(msg string) (ResolutionKind, bool) {
	switch {
	case strings.Contains(msg, textImportUnprovided):
		return ResolutionImportUnprovided, true
	case strings.Contains(msg, textImportAmbiguous):
		return ResolutionImportAmbiguous, true
	case strings.Contains(msg, textModuleFileUnparsed), textImportedModuleFileUnparsed.MatchString(msg):
		return ResolutionModuleFileInvalid, true
	}
	return 0, false
}
