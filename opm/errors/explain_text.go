package errors

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	maxPositions       = 4
	maxModulePositions = 2
	maxValue           = 60
	maxMessage         = 400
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
	if base := filepath.Base(file); base == "opm-values.cue" {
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

// clean removes internal names and staging paths from a text and cuts it.
func clean(text string) string {
	text = internalLead.ReplaceAllString(text, "")
	text = stagedPath.ReplaceAllStringFunc(text, func(p string) string {
		if pos, ok := userPosition(p, 0, 0); ok && pos.Module != "" {
			return strings.TrimSpace(pos.Module + " " + pos.File)
		}
		return "a generated file"
	})
	return cutAt(strings.TrimSpace(text), maxMessage)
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

func article(kind string) string { return "a " + kind }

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
