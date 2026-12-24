package registration_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/open-platform-model/library/opm/registration"
)

func TestStranded(t *testing.T) {
	instances := []registration.Instance{
		{Name: "team-c/needs-both", Requires: []string{restore, backup}},
		{Name: "team-b/needs-backup", Requires: []string{backup}},
		{Name: "team-a/needs-nothing"},
	}
	cases := []struct {
		name string
		lost []string
		want registration.Loss
	}{
		{"a whole provides", []string{restore, backup}, registration.Loss{
			Contracts: []string{backup, restore},
			Instances: []string{"team-b/needs-backup", "team-c/needs-both"},
		}},
		{"only demanded contracts", []string{restore, "unwanted"}, registration.Loss{
			Contracts: []string{restore},
			Instances: []string{"team-c/needs-both"},
		}},
		{"nobody demands", []string{"unwanted"}, registration.Loss{}},
		{"nothing lost", nil, registration.Loss{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, registration.Stranded(tc.lost, instances))
		})
	}
}

func TestDropped(t *testing.T) {
	assert.Equal(t, []string{restore, backup},
		registration.Dropped([]string{restore, "kept", backup}, []string{"added", "kept"}))
	assert.Empty(t, registration.Dropped([]string{backup}, []string{backup, restore}))
	assert.Equal(t, []string{backup}, registration.Dropped([]string{backup}, nil))
}
