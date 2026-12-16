package errors

// ModuleCoreMissingError reports that a module lists no core at the major of
// the kernel. Kernel.SynthesizeInstance gives it when the build of the
// synthesized package fails with an import that no module provides and the
// dependency list of the module holds no core path at the major of the
// kernel.
type ModuleCoreMissingError struct {
	// Module is the module path with its major.
	Module string

	// Core is the package that the kernel makes the instance on, for example
	// "opmodel.dev/core@v1".
	Core string

	// Listed holds the sorted core paths that the dependency list of the
	// module holds, empty when it holds none.
	Listed []string

	// Err is the load failure, unchanged.
	Err error
}

// Error returns the message of the error.
func (e *ModuleCoreMissingError) Error() string {
	panic("not implemented")
}

// Unwrap returns the load failure.
func (e *ModuleCoreMissingError) Unwrap() error {
	panic("not implemented")
}
