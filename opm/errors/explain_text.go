package errors

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/open-platform-model/library/opm/internal/diaghint"
)

const (
	maxPositions       = 4
	maxModulePositions = 2
	maxValue           = 60
	maxMessage         = 400
	maxRead            = 8192
)

// appendPositions appends the positions not yet listed, up to limit.
func appendPositions(list []Position, limit int, more ...Position) []Position {
	for _, p := range more {
		if len(list) < limit && !slices.Contains(list, p) {
			list = append(list, p)
		}
	}
	return list
}

// userPosition reads a CUE position. ok is false for a file the kernel
// generated, which the user cannot open.
func userPosition(file string, line, column int) (Position, bool) {
	// The files the kernel renders into a user's own directory.
	if filepath.Base(file) == "opm-values.cue" || strings.Contains(filepath.ToSlash(file), "/opm-synth-instance/") {
		return Position{}, false
	}
	module, rel, ok := moduleFile(file)
	switch {
	case !ok:
		if strings.Contains(filepath.ToSlash(file), "/opm-render/") {
			return Position{}, false
		}
		return Position{File: file, Line: line, Column: column}, true
	case strings.HasPrefix(rel, "opm-synth-instance/"):
		return Position{}, false
	default:
		return Position{Module: module, File: rel, Line: line, Column: column}, true
	}
}

// moduleFile reads a path below a registry module's in-memory root, or below
// the CUE module cache, as the module and the file in it.
func moduleFile(path string) (module, file string, ok bool) {
	if _, rest, found := strings.Cut(filepath.ToSlash(path), "/opm-registry-module/"); found {
		return syntheticModule(rest)
	}
	_, rest, found := strings.Cut(filepath.ToSlash(path), "/mod/extract/")
	if !found {
		return "", "", false
	}
	at := strings.Index(rest, "@")
	if at < 0 {
		return "", "", false
	}
	version, file, _ := strings.Cut(rest[at:], "/")
	return rest[:at] + version, file, true
}

// syntheticModule reads "<root>/<file>" below the in-memory registry module
// directory, where the root is "path@major@version" with "~" for "/".
func syntheticModule(rest string) (module, file string, ok bool) {
	root, file, _ := strings.Cut(rest, "/")
	at := strings.LastIndex(root, "@")
	if at < 0 {
		return "", "", false
	}
	name, version := strings.ReplaceAll(root[:at], "~", "/"), root[at+1:]
	if major := strings.LastIndex(name, "@"); major >= 0 {
		name = name[:major]
	}
	return name + "@" + version, file, true
}

var (
	// internalLead matches the wraps that name the kernel's own steps.
	internalLead = regexp.MustCompile(`(Kernel\.\w+|instance synthesis|staging render module|building render module|loading the render module|executing transforms|compiling values sources|unifying values sources|building \w+ package from [^:]+|loading \w+ package from [^:]+ \([^)]*\)): `)
	// stagedPath matches a path below a root that exists in memory or in the
	// cache only.
	stagedPath = regexp.MustCompile(`[^\s"'(]*(opm-registry-module|opm-render|/mod/extract)/[^\s"'():,]*`)
	lineLead   = regexp.MustCompile(`^line \d+: `)
)

// clean removes internal names and staging paths from a text, words the texts
// that only a builder of the kernel would understand, and cuts it.
func clean(text string) string {
	// Only the start of a text is shown, so a long one is cut before the work.
	if len(text) > maxRead {
		text = strings.ToValidUTF8(text[:maxRead], "")
	}
	text = internalLead.ReplaceAllString(text, "")
	// A decoder's text about a values file can quote a word of it.
	if strings.HasPrefix(text, "values file ") {
		text = decoderQuoted.ReplaceAllStringFunc(text, keepToken)
	}
	text = stagedPath.ReplaceAllStringFunc(text, func(p string) string {
		if pos, ok := userPosition(p, 0, 0); ok && pos.Module != "" {
			return strings.TrimSpace(pos.Module + " " + pos.File)
		}
		return "a generated file"
	})
	text = cueWords.Replace(text)
	for _, r := range rewrites {
		if r.noFetch && (strings.Contains(text, "cannot fetch ") || strings.Contains(text, textModuleGraph)) {
			continue
		}
		if m := r.match.FindStringSubmatchIndex(text); m != nil {
			text = string(r.match.ExpandString(nil, r.to, text, m))
		}
	}
	if strings.HasPrefix(text, "syntax error: ") {
		text = tokenNames.Replace(text)
	}
	return cutText(strings.TrimSpace(text), maxMessage)
}

// rewrites turn a whole text into a plain sentence. The first group of a
// match that a sentence names is taken over.
var rewrites = []struct {
	match *regexp.Regexp
	to    string
	// noFetch keeps a sentence off a text that a failed fetch is part of.
	noFetch bool
}{
	{regexp.MustCompile(`(?s)^.*component ("[^"]*"): trait ("[^"]*") states no optional posture.*$`), `component $1: the trait $2 does not say whether it is optional: its catalog has to set "optional"`, false},
	{regexp.MustCompile(`(?s)^(.*?)invalid interpolation.*$`), `${1}a value cannot be put into a text here: it has another type or is not set`, false},
	{regexp.MustCompile(`(?s)^decoding render diagnostics.*$`), `the platform could not match its transformers to the components`, false},
	// The words of the JSON reader, which quote one character. A letter or a
	// digit can be part of a value typed without quotes, so only the reason
	// for another character is kept.
	{regexp.MustCompile(`(?s)^.*invalid JSON for file.*?: (invalid character '(?:\\[^']|[^'\\\pL\pN])' [a-zA-Z :]+|unexpected end of JSON input)$`), `not valid JSON: $1`, false},
	{regexp.MustCompile(`(?s)^.*invalid JSON for file.*$`), `not valid JSON`, false},
	{regexp.MustCompile(`(?s)^.*cannot find package "([^"]+)".*$`), `cannot find the package "$1": check the import path, and that its module is in cue.mod/module.cue`, true},
	{regexp.MustCompile(`(?s)^.*expected kind "(\w+)", got "(\w+)".*$`), `expected a $1, but this is a $2`, false},
	{regexp.MustCompile(`(?s)^.*expected kind "(\w+)", (found no kind field|kind is not a concrete string).*$`), `expected a $1, but this does not say what it is (no "kind" field)`, false},
	{regexp.MustCompile(`(?s)^.*RenderInput\.(\w+).*$`), `the program that renders passed no usable $1 (a fault of the program, not of your files)`, false},
	{regexp.MustCompile(`(?s)^.*?(expected [^,]*?(?:'[^']*'[^,]*?)*), found ('[^']*').*$`), `syntax error: $1, found $2`, false},
}

// cueWords says in words what CUE calls a struct.
var cueWords = strings.NewReplacer(
	"in struct literal", "between { and }",
	"a struct", group,
	"type struct", "type group of fields",
)

// tokenNames says in words what a parser calls its tokens.
var tokenNames = strings.NewReplacer(
	"'EOF'", "the end of the file", "'STRING'", "a string", "'IDENT'", "a name",
	"'INT'", "a number", "'FLOAT'", "a number",
	"expected label", "expected a field name", "expected operand", "expected a value",
)

// webPage is what the registry client says of an HTML answer, such as a login
// page of a proxy.
const webPage = `"text/html" does not look like JSON`

// unknownHost is what Go says of a host name that does not resolve.
const unknownHost = "no such host"

var (
	// rateLimited matches a registry's words for a limit on requests, in the
	// text of its answer only: a file or module name may hold them too.
	rateLimited = regexp.MustCompile(`[45][0-9]{2} [A-Z][A-Za-z ]*: [^\n]*(?i:too ?many ?requests|rate.?limit)`)
	// untrusted matches what Go says of a certificate it refuses.
	untrusted = regexp.MustCompile(`x509: [^\n"]*`)
	// moduleMajor matches a module with its major version alone.
	moduleMajor = regexp.MustCompile(`[a-z0-9._-]+\.[a-z0-9._~/-]+@v\d+\b`)
	// address matches a URL.
	address = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s"]*`)
	// tlsFailure matches what Go says of a failed handshake.
	tlsFailure = regexp.MustCompile(`tls: [a-zA-Z ]+`)
	// plainWords matches a cause that holds no address and no credential.
	plainWords = regexp.MustCompile(`^[a-zA-Z][a-zA-Z ,'-]{2,60}$`)
	// localFault matches what stops a fetch on this computer itself.
	localFault = regexp.MustCompile(`no space left on device|disk quota exceeded|read-only file system|permission denied|input/output error|too many open files`)
	// hostOrName matches a word that names a host or a module.
	hostOrName = regexp.MustCompile(`\S*\.\S*`)
	// damagedAnswer matches what CUE says of an answer it cannot read.
	damagedAnswer = regexp.MustCompile(`cannot decode |digest mismatch|not a valid zip|unexpected EOF|does not look like JSON`)
	// directFetch matches the frame of a fetch of one artifact.
	directFetch = regexp.MustCompile(`^fetching (module|catalog) `)
	// quoted matches a quoted word of a decoder's or parser's text.
	quoted = regexp.MustCompile("'[^']*'|`[^`]*`|\"[^\"]*\"")
	// decoderQuoted matches a word a YAML or JSON decoder quotes.
	decoderQuoted = regexp.MustCompile("'[^']*'|`[^`]*`")
	// moduleVersion matches a module with its version.
	moduleVersion = regexp.MustCompile(`[a-z0-9._-]+\.[a-z0-9._~/-]+@v\d+\.\d+\.\d+[\w.+-]*`)
)

// keepToken keeps a quoted name of a token or a punctuation mark, which can
// hold no value of the user, and hides every other quoted word.
func keepToken(q string) string {
	switch inner := q[1 : len(q)-1]; {
	case inner == "EOF" || inner == "STRING" || inner == "IDENT" || inner == "INT" || inner == "FLOAT":
		return q
	case len([]rune(inner)) <= 1:
		return q
	case len(inner) <= 2 && !strings.ContainsFunc(inner, unicode.IsLetter) && !strings.ContainsFunc(inner, unicode.IsDigit):
		return q
	default:
		return "(not shown)"
	}
}

// isValueText reports whether s is how CUE writes a value: a quoted text, a
// struct, a list or a number. A bare word is a name or a path and is never cut.
func isValueText(s string) bool {
	return s != "" && strings.ContainsRune("\"'{[-0123456789", rune(s[0]))
}

// cutText shortens a whole message to limit, and never inside a path or the
// name of a module: the word the limit falls in is kept when it is one.
func cutText(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	start, end := limit, limit
	for start > 0 && r[start-1] != ' ' {
		start--
	}
	for end < len(r) && r[end] != ' ' {
		end++
	}
	if !strings.ContainsAny(string(r[start:end]), "/@") {
		return cutAt(s, limit)
	}
	if end == len(r) {
		return s
	}
	return string(r[:end]) + "…"
}

// cut shortens a quoted value.
func cut(s string) string { return cutAt(s, maxValue) }

func cutAt(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	end := "…"
	if r[0] == '"' {
		end = `…"`
	}
	return string(r[:limit]) + end
}

// isKind reports whether s is the name of a CUE type.
func isKind(s string) bool {
	switch s {
	case "_", "string", "int", "float", "number", "bool", "bytes", "null", "struct", "list":
		return true
	}
	return false
}

// isScalar reports whether s is how CUE writes one concrete value.
func isScalar(s string) bool { return scalarKind(s) != "" }

func scalarKind(s string) string {
	switch {
	case s == "true" || s == "false":
		return "bool"
	case s == "null":
		return "null"
	case len(s) > 1 && s[0] == '"' && s[len(s)-1] == '"' && !strings.Contains(s, `" | `):
		return "string"
	}
	if _, err := strconv.ParseInt(s, 10, 64); err == nil {
		return "int"
	}
	if _, err := strconv.ParseFloat(s, 64); err == nil {
		return "float"
	}
	return ""
}

// isCompound reports whether s is how CUE writes a struct or a list.
func isCompound(s string) bool {
	return strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[")
}

// group is what a message calls a CUE struct.
const group = "a group of fields"

// maxNamed bounds the fields a message names.
const maxNamed = 4

// named adds the fields of the schema to a message that wants a group of them.
func named(msg string, f diaghint.Field) string {
	if !strings.HasSuffix(msg, "want "+group) || len(f.Fields) == 0 {
		return msg
	}
	if len(f.Fields) > maxNamed {
		return msg + ": " + strings.Join(f.Fields[:maxNamed], ", ") + " and more"
	}
	return msg + ": " + strings.Join(f.Fields, ", ")
}

// withArticle is "a string", "an int", "null", "a group of fields".
func withArticle(kind string) string {
	switch kind {
	case "struct":
		return group
	case "null":
		return kind
	case "int":
		return "an " + kind
	default:
		return "a " + kind
	}
}

// orList joins the accepted forms of a choice.
func orList(items []string) string {
	if len(items) < 2 {
		return list(items, "")
	}
	head := list(items[:len(items)-1], ", ")
	return head + " or " + cut(items[len(items)-1])
}

func list(items []string, last string) string {
	short := make([]string, 0, len(items))
	for _, s := range items {
		short = append(short, cut(s))
	}
	const most = 8
	if len(short) > most {
		return strings.Join(short[:most], ", ") + ", and " + strconv.Itoa(len(short)-most) + " more"
	}
	return strings.Join(short, last)
}

// nearest returns the name of known that name is most likely a mistype of,
// or "".
func nearest(name string, known []string) string {
	best, bestAt := "", 3
	for _, k := range known {
		d := distance(strings.ToLower(name), strings.ToLower(k))
		if d < bestAt && d*2 < max(len(name), len(k)) {
			best, bestAt = k, d
		}
	}
	return best
}

// distance is the number of letters to add, remove, change or swap with the
// next one to turn a into b.
func distance(a, b string) int {
	x, y := []rune(a), []rune(b)
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			change := 1
			if x[i-1] == y[j-1] {
				change = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+change)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(x)][len(y)]
}

// fetchSubject names the module a failed fetch was for, when the failure holds
// no coordinate: the last one the cause names, else the one the wraps around
// it name, with its version when they give one. It is "" for none.
func fetchSubject(e *FetchError, whole error) string {
	var texts []string
	if e.Err != nil {
		texts = append(texts, e.Err.Error())
	}
	if whole != nil {
		texts = append(texts, whole.Error())
	}
	for _, pattern := range []*regexp.Regexp{moduleVersion, moduleMajor} {
		for _, text := range texts {
			// An address can hold a user name and a password.
			if found := pattern.FindAllString(address.ReplaceAllString(text, ""), -1); len(found) > 0 {
				return found[len(found)-1]
			}
		}
	}
	return ""
}

// causeEnd is what stopped a request that got no answer, in words that hold
// nothing of the request.
func causeEnd(cause string) string {
	// A name of a host or a module can hold one of the phrases.
	phrases := hostOrName.ReplaceAllString(address.ReplaceAllString(cause, ""), "")
	for _, c := range []struct{ match, say string }{
		{"connection refused", "connection refused"},
		{"connection reset", "connection reset by peer"},
		{"network is unreachable", "network is unreachable"},
		{"no route to host", "no route to host"},
		{"timeout", "timed out"},
		{"timed out", "timed out"},
		{"deadline exceeded", "timed out"},
	} {
		if strings.Contains(phrases, c.match) {
			return c.say
		}
	}
	if strings.HasSuffix(cause, "EOF") {
		return "the connection was closed"
	}
	if m := tlsFailure.FindString(cause); m != "" {
		return cut(m)
	}
	// Another cause is kept when its last part is plain words.
	if i := strings.LastIndex(cause, ": "); i >= 0 && plainWords.MatchString(cause[i+2:]) {
		return cause[i+2:]
	}
	return ""
}
