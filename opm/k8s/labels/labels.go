package labels

// Label keys and values. The values are byte-equal to the copies the cli and
// the controller carried in their pkg/core before the tier existed.
const (
	// ManagedBy is the standard Kubernetes managed-by label key. Core's CUE
	// stamps it on every rendered object with the rendering runtime's value.
	ManagedBy = "app.kubernetes.io/managed-by"

	// ManagedByCLI is the managed-by value of the cli, core's #runtimeName
	// when the cli renders.
	ManagedByCLI = "opm-cli"

	// ManagedByController is the managed-by value of the controller, core's
	// #runtimeName when the controller renders.
	ManagedByController = "opm-controller"

	// ManagedByLegacy is the managed-by value OPM stamped before each runtime
	// stamped its own name. It is recognised for objects applied back then and
	// never stamped on a new object.
	ManagedByLegacy = "open-platform-model"

	// Component is the OPM object category (the cli writes "inventory"), not
	// a component name: it marks what kind of OPM bookkeeping object carries
	// it. Only the cli writes it, on its own inventory objects. The component
	// a rendered object came from is [ComponentName].
	Component = "opmodel.dev/component"

	// ComponentName records the module component that produced a rendered
	// object; its value is the component name. Core's CUE stamps it at
	// render. Inventory records it on each entry as provenance; the stale set
	// ignores it.
	ComponentName = "component.opmodel.dev/name"

	// ModuleInstanceName is the name of the module instance an object
	// belongs to. Core's CUE stamps it at render.
	ModuleInstanceName = "module-instance.opmodel.dev/name"

	// ModuleInstanceNamespace is the namespace of the module instance an
	// object belongs to. Only the cli writes it, on its own inventory
	// objects.
	ModuleInstanceNamespace = "module-instance.opmodel.dev/namespace"

	// ModuleInstanceUUID is the identity UUID of the module instance an
	// object belongs to, used to discover its objects. Core's CUE stamps it
	// at render.
	ModuleInstanceUUID = "module-instance.opmodel.dev/uuid"

	// Name is the standard Kubernetes name label key. Core's CUE stamps it
	// on every rendered object of a component with the component name, and
	// the claims of a component carry it too.
	Name = "app.kubernetes.io/name"

	// VolumeName records the module volume a PersistentVolumeClaim holds the
	// data of; its value is the volume name. The catalog stamps it on the
	// claims it renders and on the claim templates of a StatefulSet.
	VolumeName = "volume.opmodel.dev/name"
)

// Annotation keys.
const (
	// AnnotationAdopt is the adopt annotation: a user sets it on an existing
	// live object to hand that object to a module instance whose apply would
	// otherwise refuse it. Its value is the adopting instance's
	// [ModuleInstanceUUID] value. No OPM runtime writes it; a user writes it
	// by hand (enhancement 0012).
	AnnotationAdopt = "opmodel.dev/adopt"

	// AnnotationKeep is the keep annotation: it marks an object that OPM does
	// not delete, neither with its module instance nor when a new version no
	// longer contains it. Its allowed values are "true" and "false", in small
	// letters. The author of a module writes it into the module, or a user
	// writes it on the live object; no code of the library writes it.
	AnnotationKeep = "opmodel.dev/keep"

	// AnnotationUnmanagedFields names fields of its object that OPM leaves
	// alone, one in each line and written as the API server writes them in a
	// conflict, such as .spec.replicas. OPM never writes one that the module
	// does not set.
	AnnotationUnmanagedFields = "opmodel.dev/unmanaged-fields"
)

// IsOPMManagedBy reports whether a managed-by label value identifies an OPM
// runtime: the cli's value, the controller's value, or the legacy value objects
// applied before runtime-owned values still carry. The match is exact and
// case-sensitive.
func IsOPMManagedBy(value string) bool {
	switch value {
	case ManagedByCLI, ManagedByController, ManagedByLegacy:
		return true
	default:
		return false
	}
}
