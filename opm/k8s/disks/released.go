package disks

import "github.com/open-platform-model/library/opm/k8s/labels"

// Released reports, from the labels of a live PersistentVolumeClaim that the
// record of an instance lists, that its user took the instance label off it.
// OPM stamps that label on every claim it renders, so a listed claim without
// it was let go on purpose. That is how a user keeps a claim, and its data, out
// of what its instance removes, as [Message] tells them to do after a copy. A
// frontend never deletes such a claim, whatever the data policy says, and drops
// it from its record.
func Released(claimLabels map[string]string) bool {
	return claimLabels[labels.ModuleInstanceName] == ""
}
