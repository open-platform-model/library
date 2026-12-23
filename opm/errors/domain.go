package errors

import (
	"fmt"
	"slices"
	"strings"

	cueerrors "cuelang.org/go/cue/errors"
)

// TransformError indicates transformer execution failed for one matched
// (component, transformer) pair. Unlike the verdict rows, it wraps a real
// cause: the CUE error the pair's output carried, or the kernel's own
// concreteness refusal.
type TransformError struct {
	Component   string
	Transformer string
	Cause       error
}

// Error names the component and the transformer, followed by the cause. A
// CUE error of the output prints as the fields of the output that failed.
func (e *TransformError) Error() string {
	return fmt.Sprintf("component %q, transformer %q: %s",
		e.Component, e.Transformer, transformCauseText(e.Cause))
}

// Unwrap returns Cause, the failure underneath the pair.
func (e *TransformError) Unwrap() error {
	return e.Cause
}

// transformCauseText is the text of a transform error's cause. CUE prints a
// list of errors as its first entry and a count, and for an output that entry
// is the summary of core's struct-or-list disjunction, which names no field.
// So for a CUE error this keeps the entries that lie deepest: it drops the
// summaries, and each entry whose path leads to another entry. Any other
// cause, such as one the kernel worded, prints as it is.
func transformCauseText(cause error) string {
	if _, ok := cause.(cueerrors.Error); !ok { //nolint:errorlint // a wrapped CUE error carries the kernel's own words
		return fmt.Sprint(cause)
	}
	entries := cueerrors.Errors(cause)
	var lines []string
	for _, entry := range entries {
		path := entry.Path()
		if slices.ContainsFunc(entries, func(other cueerrors.Error) bool {
			p := other.Path()
			return len(p) > len(path) && slices.Equal(p[:len(path)], path)
		}) {
			continue
		}
		format, args := entry.Msg()
		msg := fmt.Sprintf(format, args...)
		// CUE gives a summary no type of its own, so its text is the signal.
		if strings.Contains(msg, "errors in empty disjunction") {
			continue
		}
		// The path starts at rendered.<pair>, and the message names the pair.
		if len(path) > 2 && path[0] == "rendered" {
			path = path[2:]
		}
		line := msg
		if len(path) > 0 {
			line = strings.Join(path, ".") + ": " + msg
		}
		if !slices.Contains(lines, line) {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return cause.Error()
	}
	return strings.Join(lines, "; ")
}
