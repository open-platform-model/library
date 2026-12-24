// Package diaghint carries what the kernel knows about an error at the moment
// it returns it and that opm/errors.Explain cannot read off the error itself.
package diaghint

// Secret is an error about values whose schema marks fields as secret. Its
// text and its chain are those of Err; Explain reads Paths and prints no
// value at or under one of them.
type Secret struct {
	// Err is the error as the kernel would return it without the mark.
	Err error

	// Paths are the secret fields below `values`, one element per field name.
	// The element "*" stands for any field name or list index.
	Paths [][]string
}

// Error returns the text of Err, unchanged.
func (e *Secret) Error() string { return e.Err.Error() }

// Unwrap returns Err.
func (e *Secret) Unwrap() error { return e.Err }
