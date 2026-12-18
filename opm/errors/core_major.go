package errors

// CoreMajorMismatchError reports that Kernel.AcquirePlatformFromDir refused a
// platform because a module of it is built on another core major than the
// kernel. A core major is a breaking change of the core schema.
type CoreMajorMismatchError struct {
	// Platform is the module path of the platform module, for example
	// "opmodel.dev/platforms/p@v0".
	Platform string

	// KernelCore is the core module of the kernel, for example
	// "opmodel.dev/core@v1".
	KernelCore string

	// Modules holds each module on another core major, sorted by Module.
	Modules []CoreMajorModule

	// Cause is the build error when the platform did not build, else nil.
	Cause error
}

// CoreMajorModule is one module of a [CoreMajorMismatchError].
type CoreMajorModule struct {
	// Module is the module path with its major, for example
	// "opmodel.dev/catalogs/opm@v4".
	Module string

	// Version is the version that the platform module pins, or empty when it
	// pins none.
	Version string

	// Cores holds the sorted core modules that the module imports.
	Cores []string
}

// Error names the facts of the refusal and the one action.
func (e *CoreMajorMismatchError) Error() string {
	panic("not implemented")
}

// Unwrap returns Cause.
func (e *CoreMajorMismatchError) Unwrap() error {
	panic("not implemented")
}
