package errors

import (
	"fmt"
	"strings"
)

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

// Error returns a message that names the module and the core package of the
// kernel, lists the core paths that the module holds when it holds any, names
// the two actions that mend it, and ends with the text of the load failure.
func (e *ModuleCoreMissingError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "module %s lists no %s in its dependencies", e.Module, e.Core)
	if len(e.Listed) > 0 {
		fmt.Fprintf(&b, " (it lists %s)", strings.Join(e.Listed, ", "))
	}
	fmt.Fprintf(&b, ", and the kernel makes an instance on %s: pin a release of a catalog that is built on %s, or add %s to the dependencies of the module: ",
		e.Core, e.Core, e.Core)
	if e.Err != nil {
		b.WriteString(e.Err.Error())
	}
	return b.String()
}

// Unwrap returns the load failure, so that errors.As and errors.Is reach it
// and the [*ResolutionError] inside it.
func (e *ModuleCoreMissingError) Unwrap() error {
	return e.Err
}
