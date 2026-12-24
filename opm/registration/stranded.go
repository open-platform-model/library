package registration

import "slices"

// Instance is one module instance, as far as a lost contract concerns it.
type Instance struct {
	// Name identifies the instance, as "<namespace>/<name>".
	Name string

	// Requires lists the contract FQNs the instance's components demand.
	Requires []string
}

// Loss is what losing some contracts takes away. The zero Loss strands nobody,
// and the two lists are empty or filled together.
type Loss struct {
	// Contracts lists the lost contracts that an instance demands, sorted.
	Contracts []string

	// Instances names the instances demanding at least one of them, sorted.
	Instances []string
}

// Stranded says which instances demand a contract the platform would lose.
// lost is the whole provides of a claim that is refused or deleted, or what a
// claim leaves out ([Dropped]).
func Stranded(lost []string, instances []Instance) Loss {
	var loss Loss
	for _, instance := range instances {
		demands := false
		for _, fqn := range instance.Requires {
			if slices.Contains(lost, fqn) {
				loss.Contracts = append(loss.Contracts, fqn)
				demands = true
			}
		}
		if demands {
			loss.Instances = append(loss.Instances, instance.Name)
		}
	}
	slices.Sort(loss.Contracts)
	loss.Contracts = slices.Compact(loss.Contracts)
	slices.Sort(loss.Instances)
	return loss
}

// Dropped returns the contracts of old that next leaves out, in the order of
// old.
func Dropped(old, next []string) []string {
	var dropped []string
	for _, fqn := range old {
		if !slices.Contains(next, fqn) {
			dropped = append(dropped, fqn)
		}
	}
	return dropped
}
