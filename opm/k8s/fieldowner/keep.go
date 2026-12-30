package fieldowner

// KeepSetByHand reports whether an apply of in.Rendered would take off a keep
// annotation that a user set by hand. It does not judge yet.
func KeepSetByHand(in Input) bool { return false }
