package disks_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/open-platform-model/library/opm/k8s/disks"
	"github.com/open-platform-model/library/opm/k8s/labels"
)

func TestReleased(t *testing.T) {
	const uuid = "5f0c8f0e-6d6e-5d5c-9b52-0d8f5d7c0b11"
	tests := []struct {
		name   string
		labels map[string]string
		want   bool
	}{
		{"a claim of the instance", map[string]string{labels.ModuleInstanceUUID: uuid, labels.ModuleInstanceName: "shop"}, false},
		{"the user took the label off", map[string]string{labels.ModuleInstanceUUID: uuid}, true},
		{"the user emptied the label", map[string]string{labels.ModuleInstanceUUID: uuid, labels.ModuleInstanceName: ""}, true},
		{"the user took the identity label off too", map[string]string{labels.Name: "db"}, true},
		{"the user took every label off", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, disks.Released(tt.labels))
		})
	}
}
