package object

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// NumberRangeError is the refusal of a number that cannot be kept exactly.
type NumberRangeError struct {
	// Field is the path of the number, such as spec.ports[0].port.
	Field string
}

// Error names the field and never the number, which may be a secret.
func (e *NumberRangeError) Error() string {
	return "field " + e.Field + ": the number is too large to keep exactly; " +
		"Kubernetes keeps whole numbers from -9223372036854775808 to 9223372036854775807, " +
		"so write it as text if the field takes text"
}

// Decode reads exactly one JSON object the way the Kubernetes API machinery
// holds one: a whole number written without a fraction or an exponent becomes
// an int64, exactly, and every other number a float64. A whole number outside
// the range of int64, and a number outside the range of float64, is a
// *[NumberRangeError] that names the field, since neither an unstructured
// object nor the API server keeps it. A frontend decodes the values and the
// objects it records or applies with Decode, so that no number is rounded on
// the way.
func Decode(data []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			return nil, errNotObject
		}
		return nil, err
	}
	if obj == nil {
		return nil, errNotObject
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("trailing data after the object")
	}
	if _, err := exact(obj, ""); err != nil {
		return nil, err
	}
	return obj, nil
}

// exact replaces every json.Number below v with an int64 or a float64, in
// place, and returns the replacement of v itself. path names v.
func exact(v any, path string) (any, error) {
	switch t := v.(type) {
	case map[string]any:
		// Sorted, so the same input always names the same field.
		for _, k := range slices.Sorted(maps.Keys(t)) {
			next, err := exact(t[k], fieldPath(path, k))
			if err != nil {
				return nil, err
			}
			t[k] = next
		}
	case []any:
		for i := range t {
			next, err := exact(t[i], fmt.Sprintf("%s[%d]", path, i))
			if err != nil {
				return nil, err
			}
			t[i] = next
		}
	case json.Number:
		if !strings.ContainsAny(string(t), ".eE") {
			n, err := strconv.ParseInt(string(t), 10, 64)
			if err != nil {
				return nil, &NumberRangeError{Field: path}
			}
			return n, nil
		}
		f, err := t.Float64()
		if err != nil {
			return nil, &NumberRangeError{Field: path}
		}
		return f, nil
	}
	return v, nil
}

// fieldPath appends the key to path, quoting a key that a dot would misread.
func fieldPath(path, key string) string {
	switch {
	case key == "" || strings.ContainsAny(key, ".[]\" "):
		return path + "[" + strconv.Quote(key) + "]"
	case path == "":
		return key
	}
	return path + "." + key
}
