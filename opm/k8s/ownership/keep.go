package ownership

// MarkedKeep reports whether the annotations of an object keep it from being
// deleted. It does not judge yet.
func MarkedKeep(annotations map[string]string) bool { return false }

// InvalidKeep returns the value of the keep annotation as written, and true,
// when it is not an allowed one. It does not judge yet.
func InvalidKeep(annotations map[string]string) (value string, invalid bool) { return "", false }
