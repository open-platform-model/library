package errors

import (
	"fmt"
	"strings"
)

// CoreMajorMismatchError reports that Kernel.AcquirePlatformFromDir, or
// Kernel.Render before staging, refused a platform because a module of it is
// built on another core major than the kernel. A core major is a breaking
// change of the core schema.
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

// Error names the facts of the refusal and the one action. The first
// sentence names the first module of Modules with its version and its cores,
// and the core of the kernel; the action is to use a release of that module
// that is built on the core of the kernel. Each further module follows as
// "; also <module> <version> on <cores>", and the text of Cause, when there
// is one, ends the message after ": ". The module whose path is Platform is
// named "platform module", any other "catalog module".
func (e *CoreMajorMismatchError) Error() string {
	var b strings.Builder
	if len(e.Modules) == 0 {
		fmt.Fprintf(&b, "a module of the platform %s is built on another core major than the kernel, which is built on %s: a core major is a breaking change, so the platform is refused",
			e.Platform, e.KernelCore)
	} else {
		first := e.Modules[0]
		kind := "catalog module"
		if first.Module == e.Platform {
			kind = "platform module"
		}
		fmt.Fprintf(&b, "%s %s is built on %s, and the kernel is built on %s: a core major is a breaking change, so the platform %s is refused; use a release of %s that is built on %s",
			kind, first.named(), strings.Join(first.Cores, ", "), e.KernelCore, e.Platform, first.Module, e.KernelCore)
		for _, m := range e.Modules[1:] {
			fmt.Fprintf(&b, "; also %s on %s", m.named(), strings.Join(m.Cores, ", "))
		}
	}
	if e.Cause != nil {
		b.WriteString(": ")
		b.WriteString(e.Cause.Error())
	}
	return b.String()
}

// Unwrap returns Cause.
func (e *CoreMajorMismatchError) Unwrap() error {
	return e.Cause
}

// named returns the module path followed by the version, or the module path
// alone when the version is empty.
func (m CoreMajorModule) named() string {
	if m.Version == "" {
		return m.Module
	}
	return m.Module + " " + m.Version
}
