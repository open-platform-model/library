package lifecycle_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/inventory"
	"github.com/open-platform-model/library/opm/k8s/lifecycle"
)

const keptMessage = "Cluster/club/guestbook-db is marked with opmodel.dev/keep; left in place"

var (
	guestbookDB  = inventory.Entry{Group: "postgresql.cnpg.io", Kind: "Cluster", Namespace: "club", Name: "guestbook-db", Version: "v1"}
	guestbookWeb = inventory.Entry{Group: "apps", Kind: "Deployment", Namespace: "club", Name: "guestbook-web", Version: "v1"}
	guestbookKey = inventory.Entry{Kind: "Secret", Namespace: "club", Name: "guestbook-key", Version: "v1"}
)

// guestbook is a cluster with three objects of this instance, of which the
// database is marked to stay.
func guestbook() *cluster {
	marked := liveOf(guestbookDB, append(ours, uid("db"))...)
	marked.SetAnnotations(map[string]string{"opmodel.dev/keep": "true"})
	return &cluster{live: map[inventory.Entry]*unstructured.Unstructured{
		guestbookDB:  marked,
		guestbookWeb: liveOf(guestbookWeb, append(ours, uid("web"))...),
		guestbookKey: liveOf(guestbookKey, append(ours, uid("key"))...),
	}}
}

// TestAPlanLeavesAMarkedObjectAndCompletes drives a delete of the instance
// and a prune after a version that no longer has the three objects. The
// database comes first in the deletion order, so the plan has to go on after
// it.
func TestAPlanLeavesAMarkedObjectAndCompletes(t *testing.T) {
	all := []inventory.Entry{guestbookWeb, guestbookDB, guestbookKey}
	for name, entries := range map[string][]inventory.Entry{
		"delete": all,
		"prune":  inventory.StaleSet(append([]inventory.Entry{cm}, all...), []inventory.Entry{cm}),
	} {
		t.Run(name, func(t *testing.T) {
			p := lifecycle.NewDeletionPlan(entries, prune, thisUUID)
			require.Equal(t, []inventory.Entry{guestbookDB, guestbookWeb, guestbookKey}, entriesOf(p))
			c := guestbook()
			actions, final := driveToDone(t, p, c.answer(false), true)

			assert.Equal(t, []lifecycle.Outcome{
				{Step: 0, Result: lifecycle.ResultSkipped, Skip: "marked-keep", Message: keptMessage},
				{Step: 1, Result: lifecycle.ResultDeleted},
				{Step: 2, Result: lifecycle.ResultDeleted},
			}, final.Outcomes)

			for _, a := range actions {
				if a.Entry == guestbookDB {
					assert.NotEqual(t, lifecycle.ActionDelete, a.Kind, "no delete is named for the marked object")
				}
			}
			assert.Contains(t, actions, lifecycle.Action{
				Kind: lifecycle.ActionSkip, Step: 0, Entry: guestbookDB, Skip: "marked-keep", Message: keptMessage,
			})
			assert.Contains(t, c.live, guestbookDB, "the marked object is still there")
			assert.Len(t, c.live, 1, "the other two are gone")

			got := lifecycle.MayReleaseHold(p, final, lifecycle.HoldInput{})
			assert.True(t, got.Release)
			assert.Equal(t, lifecycle.HoldCleanupComplete, got.Because)
		})
	}
}

func TestTheMarkInTheJSONOfAState(t *testing.T) {
	p := lifecycle.NewDeletionPlan([]inventory.Entry{guestbookDB}, prune, thisUUID)
	_, final := driveToDone(t, p, guestbook().answer(false), false)
	got, err := json.Marshal(final)
	require.NoError(t, err)
	assert.JSONEq(t, `{"next":1,"outcomes":[{"step":0,"result":"skipped","skip":"marked-keep","message":"`+keptMessage+`"}]}`, string(got))
}
