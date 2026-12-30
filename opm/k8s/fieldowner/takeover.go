package fieldowner

// TakeoverInput is what [TakeOverRefused] judges.
type TakeoverInput struct {
	Input
	// Owner is the field manager name of the apply that was refused.
	Owner string
	// Refusal is the error the API server answered the apply with.
	Refusal error
	// From reports whether entries of a field manager may be taken. Entries of
	// Managers are taken without asking it.
	From func(manager string) bool
}

// Takeover is the change of ownership after which a refused apply goes
// through.
type Takeover struct {
	// Patch is a JSON merge patch of the live object. It applies only to the
	// object that was read.
	Patch []byte
	// Fields are the entries the patch takes, for a message.
	Fields []TakenField
}

// TakenField is one list entry that a takeover takes from a field manager.
type TakenField struct{ Manager, Field string }

// TakeOverRefused returns the patch after which the refused apply goes
// through, and what it takes from whom.
func TakeOverRefused(in TakeoverInput) (Takeover, bool) {
	return Takeover{}, false
}

// Kubectl reports whether manager is a field manager name that kubectl writes
// under.
func Kubectl(manager string) bool {
	return false
}
