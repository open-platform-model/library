package ownership_test

import (
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/ownership"
)

// The key and the reason as they stand on objects in clusters and in what a
// frontend prints. The tests spell them out, so a changed constant cannot
// take them along.
const (
	keepKey    = "opmodel.dev/keep"
	markedKeep = ownership.SkipReason("marked-keep")
)

// notAllowed holds values of the mark that are neither "true" nor "false".
var notAllowed = []string{"", "yes", "ture", "True", "TRUE", "False", "FALSE", " false", "false ", "false\n", " true", "0"}

// keep sets the keep annotation beside the annotations a live object has.
func keep(v string) liveOpt { return annotate(keepKey, v) }

func annotate(k, v string) liveOpt {
	return func(u *unstructured.Unstructured) {
		a := u.GetAnnotations()
		if a == nil {
			a = map[string]string{}
		}
		a[k] = v
		u.SetAnnotations(a)
	}
}

// own is a live object of this instance, shaped by more.
func own(more ...liveOpt) []liveOpt {
	return append([]liveOpt{managedBy("opm-cli"), uuid(thisUUID), uid("u-live"), rv("42")}, more...)
}

func judge(obj ownership.Object, l *unstructured.Unstructured) ownership.DeleteVerdict {
	return ownership.CanDelete(ownership.DeleteInput{Object: obj, Live: l, InstanceUUID: thisUUID})
}

func assertMarked(t *testing.T, got ownership.DeleteVerdict) {
	t.Helper()
	assert.Equal(t, markedKeep, got.Skip)
	assert.False(t, got.Proceed())
	assert.Empty(t, got.UID)
	assert.Empty(t, got.ResourceVersion)
	assert.Nil(t, got.Preconditions())
}

func assertProceeds(t *testing.T, got ownership.DeleteVerdict) {
	t.Helper()
	assert.True(t, got.Proceed(), "skipped as %q", got.Skip)
	assert.Empty(t, got.Message)
	assert.Equal(t, "u-live", string(got.UID))
	assert.Equal(t, "42", got.ResourceVersion)
}

func TestMarkedKeep(t *testing.T) {
	assert.True(t, ownership.MarkedKeep(map[string]string{keepKey: "true"}), "true")
	for _, v := range notAllowed {
		assert.True(t, ownership.MarkedKeep(map[string]string{keepKey: v}), "%q", v)
	}

	assert.False(t, ownership.MarkedKeep(map[string]string{keepKey: "false"}), "false")
	assert.False(t, ownership.MarkedKeep(nil), "no annotations")
	assert.False(t, ownership.MarkedKeep(map[string]string{}), "empty annotations")
	assert.False(t, ownership.MarkedKeep(map[string]string{
		"opmodel.dev/adopt":       "true",
		"opmodel.dev/keep-not":    "true",
		"helm.sh/resource-policy": "keep",
	}), "other annotations")
}

func TestInvalidKeep(t *testing.T) {
	for _, v := range notAllowed {
		value, invalid := ownership.InvalidKeep(map[string]string{keepKey: v})
		assert.True(t, invalid, "%q", v)
		assert.Equal(t, v, value, "the value comes back as written")
	}

	for name, annotations := range map[string]map[string]string{
		"true":               {keepKey: "true"},
		"false":              {keepKey: "false"},
		"no annotations":     nil,
		"no keep annotation": {"opmodel.dev/adopt": "ture"},
	} {
		value, invalid := ownership.InvalidKeep(annotations)
		assert.False(t, invalid, name)
		assert.Empty(t, value, name)
	}
}

func TestCanDeleteLeavesAMarkedObjectInPlace(t *testing.T) {
	obj := ownership.Object{Group: "postgresql.cnpg.io", Kind: "Cluster", Namespace: "club", Name: "guestbook-db"}
	l := live("postgresql.cnpg.io/v1", "Cluster", "club", "guestbook-db", own(keep("true"))...)
	before := l.DeepCopy()

	got := judge(obj, l)
	assertMarked(t, got)
	assert.Equal(t, "Cluster/club/guestbook-db is marked with opmodel.dev/keep; left in place", got.Message)
	assert.Equal(t, before, l, "the live object is not modified")
}

func TestCanDeleteTheMarkCountsForEveryKind(t *testing.T) {
	for _, tt := range []struct {
		obj        ownership.Object
		apiVersion string
	}{
		{ownership.Object{Kind: "Secret", Namespace: "club", Name: "x"}, "v1"},
		{ownership.Object{Kind: "PersistentVolumeClaim", Namespace: "club", Name: "x"}, "v1"},
		{ownership.Object{Group: "batch", Kind: "Job", Namespace: "club", Name: "x"}, "batch/v1"},
		{ownership.Object{Group: "apps", Kind: "Deployment", Namespace: "club", Name: "x"}, "apps/v1"},
		{ownership.Object{Group: "rbac.authorization.k8s.io", Kind: "ClusterRole", Name: "x"}, "rbac.authorization.k8s.io/v1"},
	} {
		t.Run(tt.obj.Kind, func(t *testing.T) {
			got := judge(tt.obj, live(tt.apiVersion, tt.obj.Kind, tt.obj.Namespace, tt.obj.Name, own(keep("true"))...))
			assertMarked(t, got)
			assert.Equal(t, tt.obj.String()+" is marked with opmodel.dev/keep; left in place", got.Message)
		})
	}
}

func TestCanDeleteJudgesTheValueOfTheMark(t *testing.T) {
	for _, v := range notAllowed {
		t.Run("kept for "+strconv.Quote(v), func(t *testing.T) {
			assertMarked(t, judge(deployment, liveDeployment(own(keep(v))...)))
		})
	}
	t.Run("false is no mark", func(t *testing.T) {
		assertProceeds(t, judge(deployment, liveDeployment(own(keep("false"))...)))
	})
	t.Run("the annotation of Helm is no mark", func(t *testing.T) {
		assertProceeds(t, judge(deployment, liveDeployment(own(annotate("helm.sh/resource-policy", "keep"))...)))
	})
	t.Run("a label with the key is no mark", func(t *testing.T) {
		label := func(u *unstructured.Unstructured) { setLabel(u, keepKey, "true") }
		assertProceeds(t, judge(deployment, liveDeployment(own(label)...)))
	})
}

func TestCanDeleteAMarkedObjectBeingDeletedProceeds(t *testing.T) {
	assertProceeds(t, judge(deployment, liveDeployment(own(keep("true"), terminating())...)))
}

// TestCanDeleteJudgesTheMarkLast holds that marked-keep also says "it is the
// instance's own": every ownership reason wins over the mark, and each way to
// pass the ownership checks reaches it.
func TestCanDeleteJudgesTheMarkLast(t *testing.T) {
	liveCRD := live("apiextensions.k8s.io/v1", "CustomResourceDefinition", "", "widgets.example.com", own(keep("true"))...)
	assert.Equal(t, ownership.SkipSafetyExcluded, judge(crd, liveCRD).Skip)

	for _, tt := range []struct {
		name string
		opts []liveOpt
		want ownership.SkipReason
	}{
		{"managed by helm", []liveOpt{managedBy("helm"), uuid(thisUUID), keep("true")}, ownership.SkipNotOPMManaged},
		{"no labels", []liveOpt{keep("true")}, ownership.SkipNotOPMManaged},
		{"another instance's", []liveOpt{managedBy("opm-cli"), uuid(otherUUID), keep("true")}, ownership.SkipOwnerMismatch},
		{"adopted elsewhere", own(adopt(otherUUID), keep("true")), ownership.SkipAdoptedElsewhere},
		{"adopted by this instance", own(adopt(thisUUID), keep("true")), markedKeep},
		{"no UUID label", []liveOpt{managedBy("opm-controller"), keep("true")}, markedKeep},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, judge(deployment, liveDeployment(tt.opts...)).Skip)
		})
	}
}

// TestCanDeleteKeepsAMarkedObjectWithoutAnInstanceUUID holds the mark for a
// caller that knows no instance UUID, for which the owner check passes.
func TestCanDeleteKeepsAMarkedObjectWithoutAnInstanceUUID(t *testing.T) {
	got := ownership.CanDelete(ownership.DeleteInput{Object: deployment, Live: liveDeployment(own(keep("true"))...)})
	assert.Equal(t, markedKeep, got.Skip)
}

func TestDeleteVerdictOwned(t *testing.T) {
	for _, tt := range []struct {
		name string
		obj  ownership.Object
		live *unstructured.Unstructured
		skip ownership.SkipReason
		want bool
	}{
		{"proceeds", deployment, liveDeployment(own()...), "", true},
		{"marked", deployment, liveDeployment(own(keep("true"))...), markedKeep, true},
		{"safety-excluded", namespace, live("v1", "Namespace", "", "team-a", own(keep("true"))...), ownership.SkipSafetyExcluded, false},
		{"already-absent", deployment, nil, ownership.SkipAlreadyAbsent, false},
		{"not-opm-managed", deployment, liveDeployment(managedBy("helm"), keep("true")), ownership.SkipNotOPMManaged, false},
		{"owner-mismatch", deployment, liveDeployment(managedBy("opm-cli"), uuid(otherUUID), keep("true")), ownership.SkipOwnerMismatch, false},
		{"adopted-elsewhere", deployment, liveDeployment(own(adopt(otherUUID), keep("true"))...), ownership.SkipAdoptedElsewhere, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := judge(tt.obj, tt.live)
			assert.Equal(t, tt.skip, got.Skip)
			assert.Equal(t, tt.want, got.Owned())
		})
	}
}

func TestSkipMarkedKeepLiteral(t *testing.T) {
	assert.Equal(t, markedKeep, ownership.SkipMarkedKeep)
}

// TestCanApplyTakesAMarkedObjectBack holds that the mark guards only a
// delete: a later install of the same instance applies over an object that
// stayed, although its new inventory does not know it.
func TestCanApplyTakesAMarkedObjectBack(t *testing.T) {
	got := ownership.CanApply(ownership.ApplyInput{
		Object: deployment, Live: liveDeployment(own(keep("true"))...), InstanceUUID: thisUUID,
	})
	assert.True(t, got.Allowed(), "refused as %q", got.Refuse)
}

// TestDocTellsAFrontendToAskOwned checks the part the library cannot do for
// a frontend: one that reads "does not proceed" as "not ours" would drop a
// marked object from its inventory, so the package doc names Owned.
func TestDocTellsAFrontendToAskOwned(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "doc.go", nil, parser.ParseComments)
	require.NoError(t, err)
	flat := strings.Join(strings.Fields(f.Doc.Text()), " ")
	for _, term := range []string{"[labels.AnnotationKeep]", "[DeleteVerdict.Owned]"} {
		assert.Contains(t, flat, term)
	}
}
