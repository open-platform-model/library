package kernel_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/kernel"
)

// lookupString reads a concrete string at path out of v, failing the test
// when it is absent or not a string.
func lookupString(t *testing.T, v cue.Value, path string) string {
	t.Helper()
	s, err := v.LookupPath(cue.ParsePath(path)).String()
	require.NoError(t, err, "lookup %s", path)
	return s
}

// compiledValue reads the value at path (one key for each step) out of the
// JSON of c, keeping every number as its literal (a json.Number). It is safe
// to call from a goroutine. A path that is absent is an error.
func compiledValue(c *kernel.Compiled, path ...string) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(c.JSON))
	dec.UseNumber()
	var cur any
	if err := dec.Decode(&cur); err != nil {
		return nil, fmt.Errorf("the JSON of component %q does not decode: %w", c.Component, err)
	}
	for i, key := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("component %q: %s is not an object", c.Component, strings.Join(path[:i], "."))
		}
		if cur, ok = m[key]; !ok {
			return nil, fmt.Errorf("component %q: no field %s", c.Component, strings.Join(path[:i+1], "."))
		}
	}
	return cur, nil
}

// compiledString reads the string at path out of the JSON of c.
func compiledString(c *kernel.Compiled, path ...string) (string, error) {
	v, err := compiledValue(c, path...)
	if err != nil {
		return "", err
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("component %q: %s is %T, not a string", c.Component, strings.Join(path, "."), v)
	}
	return s, nil
}

// mustCompiledString is compiledString that fails the test on an error.
func mustCompiledString(t *testing.T, c *kernel.Compiled, path ...string) string {
	t.Helper()
	s, err := compiledString(c, path...)
	require.NoError(t, err)
	return s
}

// mustCompiledNumber reads the number at path as its literal text.
func mustCompiledNumber(t *testing.T, c *kernel.Compiled, path ...string) string {
	t.Helper()
	v, err := compiledValue(c, path...)
	require.NoError(t, err)
	n, ok := v.(json.Number)
	require.True(t, ok, "%s is %T, not a number", strings.Join(path, "."), v)
	return n.String()
}

// mustSource compiles src into a [kernel.Source] through LoadSourceFromBytes,
// with origin baked as the filename — the contract Source documents.
func mustSource(t *testing.T, k *kernel.Kernel, origin, src string) kernel.Source {
	t.Helper()
	s, err := k.LoadSourceFromBytes(origin, []byte(src))
	require.NoError(t, err)
	return s
}
