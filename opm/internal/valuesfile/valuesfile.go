// Package valuesfile renders a values cue.Value as the source of a package
// file declaring the top-level `values` field. It is the one renderer behind
// every place the library writes caller-supplied values into a CUE package
// (instance synthesis in opm/internal/synth, extra values layered onto an
// on-disk instance package by Kernel.AcquireInstanceFromDir), so the two
// paths cannot drift.
//
// It lives under opm/internal/ so it stays out of the library's public
// SemVer surface while remaining importable from opm/kernel and the
// kernel's other internals.
package valuesfile

import (
	"fmt"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
)

// Render produces the source of a file in package pkg whose single
// declaration is `values: <rendered>`. The value is rendered back to
// canonical CUE via format.Node on the value's syntax, NEVER by
// string-interpolating raw input, so an attacker-influenced value cannot
// inject CUE source. It returns (nil, nil) when values does not exist,
// signalling the caller to omit the file entirely.
func Render(pkg string, values cue.Value) ([]byte, error) {
	if !values.Exists() {
		return nil, nil
	}

	node := values.Syntax(cue.Final(), cue.Concrete(false))
	quoteTryLabels(node)
	rendered, err := format.Node(node)
	if err != nil {
		return nil, fmt.Errorf("rendering values to CUE source: %w", err)
	}

	var b strings.Builder
	b.WriteString("package ")
	b.WriteString(pkg)
	b.WriteString("\n\n")
	b.WriteString("values: ")
	b.Write(rendered)
	b.WriteString("\n")
	return []byte(b.String()), nil
}

// quoteTryLabels quotes every field label "try" in the syntax n, in place.
// CUE 0.17.1 exports the label as a bare identifier, and the parser reads
// that as the start of a try clause. CUE 0.18.1 exports it quoted, so this
// function can go when the library moves there.
func quoteTryLabels(n ast.Node) {
	ast.Walk(n, func(n ast.Node) bool {
		if field, ok := n.(*ast.Field); ok {
			if label, ok := field.Label.(*ast.Ident); ok && label.Name == "try" {
				field.Label = ast.NewString(label.Name)
			}
		}
		return true
	}, nil)
}
