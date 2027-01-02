package fieldowner_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/fieldowner"
	"github.com/open-platform-model/library/opm/k8s/labels"
)

// doc is an object of a kind of the core group.
func doc(kind, body string) string { return `{"apiVersion":"v1","kind":"` + kind + `",` + body + `}` }

// cont is a pod with the container "a" and the given rest of it.
func cont(rest string) string { return pod(`{"name":"a","image":"a:1"` + rest + `}`) }

// cset is a field set that holds the container "a", its image and the given rest.
func cset(rest string) string {
	return `{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{".":{},"f:name":{},"f:image":{}` + rest + `}}}}`
}

// c0 is the first container of what to apply.
func c0(t *testing.T, got fieldowner.Unmanaged) map[string]any {
	return at(t, got.Apply, "spec", "containers").([]any)[0].(map[string]any)
}

// ca is the path of the container "a".
const ca = `.spec.containers[name="a"]`
const envA = `"k:{\"name\":\"A\"}":{".":{},"f:name":{},"f:value":{}}`
const envB = `"k:{\"name\":\"B\"}":{".":{},"f:name":{},"f:value":{}}`

func opm(f string) manager   { return manager{"opm-cli", "Apply", f} }
func rival(f string) manager { return manager{"rival", "Apply", f} }
func hand(f string) manager  { return manager{"kubectl-edit", "Update", f} }

// Other programs and the user hold parts of what a line names.

// Whole env named, rival holds B, kubectl changed A.
func TestKeepUnmanagedLeavesOutTheVariableOfAnother(t *testing.T) {
	in := held(t, cont(`,"env":[{"name":"A","value":"hand"},{"name":"B","value":"rival"}]`), cont(`,"env":[{"name":"A","value":"m"}]`),
		opm(cset("")), hand(cset(`,"f:env":{`+envA+`}`)), rival(`{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{"f:env":{`+envB+`}}}}}`))
	annotate(in.Live, ca+".env")
	got := keep(t, in)
	assert.Equal(t, []any{map[string]any{"name": "A", "value": "hand"}}, c0(t, got)["env"])
}

// Whole containers named, rival holds only the image.
func TestKeepUnmanagedLeavesOutTheImageOfAnother(t *testing.T) {
	in := held(t, pod(`{"name":"a","image":"rival:1","args":["x"]}`), pod(`{"name":"a","image":"a:1","args":["x"]}`),
		opm(`{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{".":{},"f:name":{},"f:args":{}}}}}`),
		rival(`{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{"f:image":{}}}}}`))
	annotate(in.Live, ".spec.containers")
	got := keep(t, in)
	assert.Equal(t, map[string]any{"name": "a", "args": []any{"x"}}, c0(t, got))
}

// A named entry wholly of another program.
func TestKeepUnmanagedLeavesOutAnEntryOfAnother(t *testing.T) {
	in := held(t, cont(`,"env":[{"name":"A","value":"r"}]`), cont(`,"env":[{"name":"A","value":"m"}]`),
		opm(cset("")), rival(`{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{"f:env":{`+envA+`}}}}}`))
	annotate(in.Live, ca+`.env[name="A"]`)
	assert.NotContains(t, c0(t, keep(t, in)), "env")
}

// OPM put the variable there, rival holds only its value.
func TestKeepUnmanagedKeepsTheEntryWithoutTheValueOfAnother(t *testing.T) {
	in := held(t, cont(`,"env":[{"name":"A","value":"r"}]`), cont(`,"env":[{"name":"A","value":"m"}]`),
		opm(cset(`,"f:env":{"k:{\"name\":\"A\"}":{".":{},"f:name":{}}}`)),
		rival(`{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{"f:env":{"k:{\"name\":\"A\"}":{"f:value":{}}}}}}}`))
	annotate(in.Live, ca+`.env[name="A"]`)
	assert.Equal(t, []any{map[string]any{"name": "A"}}, c0(t, keep(t, in))["env"])
}

// Rival put the container in, kubectl edited its args; the whole entry named.
func TestKeepUnmanagedKeepsTheKeysOfAnEntry(t *testing.T) {
	in := held(t, cont(`,"args":["hand"]`), pod(`{"name":"b","image":"b:1"}`), rival(cset("")),
		hand(`{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{"f:args":{}}}}}`))
	annotate(in.Live, ca)
	assert.Contains(t, at(t, keep(t, in).Apply, "spec", "containers"), map[string]any{"name": "a", "args": []any{"hand"}})
}

// A named block with a value that Kubernetes filled in.
func TestKeepUnmanagedSendsNoDefault(t *testing.T) {
	in := held(t, cont(`,"resources":{"limits":{"cpu":"r"},"claims":[{"name":"x"}],"d":"default"}`), cont(""), opm(cset("")),
		rival(`{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{"f:resources":{"f:limits":{"f:cpu":{}}}}}}}`), hand(`{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{"f:resources":{"f:claims":{}}}}}}`))
	annotate(in.Live, ca+".resources")
	assert.Equal(t, map[string]any{"claims": []any{map[string]any{"name": "x"}}}, c0(t, keep(t, in))["resources"])
}

// Entries and their keys.

// The design: a line for the whole entry keeps it, though OPM alone holds it.
func TestKeepUnmanagedKeepsANamedEntryThatTheModuleDrops(t *testing.T) {
	in := held(t, cont(`,"args":["x"]`), pod(`{"name":"b","image":"b:1"}`), opm(cset(`,"f:args":{}`)))
	annotate(in.Live, ca)
	assert.Contains(t, at(t, keep(t, in).Apply, "spec", "containers"), map[string]any{"name": "a", "image": "a:1", "args": []any{"x"}})
}

// The module drops it, kubectl holds the entry too.
func TestKeepUnmanagedKeepsADroppedEntryThatAnotherHolds(t *testing.T) {
	in := held(t, cont(`,"args":["x"]`), pod(`{"name":"b","image":"b:1"}`), opm(cset(`,"f:args":{}`)), hand(cset("")))
	annotate(in.Live, ca+".image")
	assert.Len(t, at(t, keep(t, in).Apply, "spec", "containers"), 2)
}

// The only variable removed by hand.
func TestKeepUnmanagedLeavesNoEmptyList(t *testing.T) {
	in := held(t, cont(""), cont(`,"env":[{"name":"A","value":"m"}]`), opm(cset("")))
	annotate(in.Live, ca+`.env[name="A"]`)
	assert.NotContains(t, c0(t, keep(t, in)), "env")
}

// Unnamed rest of an entry that kubectl added: only the named field.
func TestKeepUnmanagedSendsOnlyTheNamedFieldOfAnEntry(t *testing.T) {
	in := held(t, cont(`,"env":[{"name":"B","value":"hand","valueFrom":{"x":"y"}}]`), cont(""), opm(cset("")),
		hand(cset(`,"f:env":{"k:{\"name\":\"B\"}":{".":{},"f:name":{},"f:value":{},"f:valueFrom":{}}}`)))
	annotate(in.Live, ca+`.env[name="B"].value`)
	assert.Equal(t, []any{map[string]any{"name": "B", "value": "hand"}}, c0(t, keep(t, in))["env"])
}

// UDP beside TCP by hand, the render has one.
func TestKeepUnmanagedTwoEntriesMatchInTheCluster(t *testing.T) {
	in := held(t, cont(`,"ports":[{"containerPort":80,"protocol":"UDP","name":"u"},{"containerPort":80,"protocol":"TCP","name":"t"}]`), cont(`,"ports":[{"containerPort":80,"protocol":"TCP","name":"m"}]`),
		opm(cset(`,"f:ports":{"k:{\"containerPort\":80,\"protocol\":\"TCP\"}":{".":{},"f:containerPort":{},"f:name":{}}}`)))
	l := ca + ".ports[containerPort=80].name"
	annotate(in.Live, l)
	assert.Equal(t, []string{l}, keep(t, in).NotFound)
}

// The render has two, the cluster none yet.
func TestKeepUnmanagedTwoEntriesMatchInTheRender(t *testing.T) {
	in := held(t, cont(""), cont(`,"ports":[{"containerPort":80,"protocol":"UDP","name":"u"},{"containerPort":80,"protocol":"TCP","name":"t"}]`), opm(cset("")))
	l := ca + ".ports[containerPort=80].name"
	annotate(in.Live, l)
	assert.Equal(t, []string{l}, keep(t, in).NotFound)
}

// The render leaves the zone out, OPM holds two zones.
func TestKeepUnmanagedTwoEntriesMatchInTheManagedFields(t *testing.T) {
	set := func(z string) string {
		return `"k:{\"name\":\"x\",\"zone\":\"` + z + `\"}":{".":{},"f:name":{},"f:size":{}}`
	}
	in := held(t, `{"apiVersion":"example.com/v1","kind":"Gadget","spec":{"parts":[{"name":"x","zone":"a","size":5},{"name":"x","zone":"b","size":6}]}}`,
		`{"apiVersion":"example.com/v1","kind":"Gadget","spec":{"parts":[{"name":"x","size":1}]}}`, opm(`{"f:spec":{"f:parts":{`+set("a")+`,`+set("b")+`}}}`))
	l := `.spec.parts[name="x",zone="a"].size`
	annotate(in.Live, l)
	assert.Equal(t, []string{l}, keep(t, in).NotFound)
}

func TestKeepUnmanagedReportsALineOnce(t *testing.T) {
	in := held(t, cont(""), cont(""), opm(cset("")))
	annotate(in.Live, ".spec.x", ".spec.x")
	assert.Equal(t, []string{".spec.x"}, keep(t, in).NotFound)
}

func TestKeepUnmanagedFindsTheOwnerReferences(t *testing.T) {
	in := held(t, doc("Pod", `"metadata":{"ownerReferences":[{"apiVersion":"v1","kind":"X","name":"o","uid":"1"}]}`), doc("Pod", `"spec":{}`), hand(`{"f:metadata":{"f:ownerReferences":{"k:{\"uid\":\"1\"}":{}}}}`))
	annotate(in.Live, ".metadata.ownerReferences")
	got := keep(t, in)
	assert.Empty(t, got.NotFound)
}

// What differs.

// Only one value in a named list differs.
func TestKeepUnmanagedDiffersInOneValueOfAList(t *testing.T) {
	in := held(t, cont(`,"env":[{"name":"A","value":"hand"}]`), cont(`,"env":[{"name":"A","value":"m"}]`), opm(cset("")), hand(cset(`,"f:env":{`+envA+`}`)))
	annotate(in.Live, ca+".env")
	assert.Equal(t, []string{ca + ".env"}, keep(t, in).Differs)
}

// An entry of the render is gone by hand.
func TestKeepUnmanagedDiffersInAnEntryThatIsGone(t *testing.T) {
	in := held(t, cont(`,"env":[{"name":"A","value":"m"}]`), cont(`,"env":[{"name":"A","value":"m"},{"name":"B","value":"m"}]`), opm(cset(`,"f:env":{`+envA+`}`)))
	annotate(in.Live, ca+".env")
	assert.Equal(t, []string{ca + ".env"}, keep(t, in).Differs)
}

// A label added by hand, all labels named.
func TestKeepUnmanagedDiffersInALabelThatWasAdded(t *testing.T) {
	in := held(t, doc("Pod", `"metadata":{"labels":{"a":"1","b":"2"}},"spec":{}`), doc("Pod", `"metadata":{"labels":{"a":"1"}},"spec":{}`),
		opm(`{"f:metadata":{"f:labels":{"f:a":{}}}}`), hand(`{"f:metadata":{"f:labels":{"f:b":{}}}}`))
	annotate(in.Live, ".metadata.labels")
	got := keep(t, in)
	assert.Equal(t, []string{".metadata.labels"}, got.Differs)
	assert.Empty(t, got.NotFound)
	assert.Equal(t, map[string]string{"a": "1", "b": "2"}, got.Apply.GetLabels())
}

// Args got one more by hand.
func TestKeepUnmanagedDiffersInAnArgumentThatWasAdded(t *testing.T) {
	in := held(t, cont(`,"args":["x","y"]`), cont(`,"args":["x"]`), opm(cset("")), hand(cset(`,"f:args":{}`)))
	annotate(in.Live, ca+".args")
	assert.Equal(t, []string{ca + ".args"}, keep(t, in).Differs)
}

// One argument changed by hand.
func TestKeepUnmanagedDiffersInAnArgumentThatWasChanged(t *testing.T) {
	in := held(t, cont(`,"args":["hand"]`), cont(`,"args":["m"]`), opm(cset("")), hand(cset(`,"f:args":{}`)))
	annotate(in.Live, ca+".args")
	assert.Equal(t, []string{ca + ".args"}, keep(t, in).Differs)
}

// The value of a variable is no quantity.
func TestKeepUnmanagedComparesAVariableAsText(t *testing.T) {
	in := held(t, cont(`,"env":[{"name":"A","value":"1.0"}]`), cont(`,"env":[{"name":"A","value":"1"}]`), opm(cset("")), hand(cset(`,"f:env":{`+envA+`}`)))
	annotate(in.Live, ca+`.env[name="A"].value`)
	assert.Equal(t, []string{ca + `.env[name="A"].value`}, keep(t, in).Differs)
}

func TestKeepUnmanagedComparesARequestAsAQuantity(t *testing.T) {
	in := held(t, cont(`,"resources":{"requests":{"cpu":"1"}}`), cont(`,"resources":{"requests":{"cpu":"1000m"}}`), opm(cset(`,"f:resources":{"f:requests":{"f:cpu":{}}}`)))
	annotate(in.Live, ca+`.resources.requests.cpu`)
	assert.Empty(t, keep(t, in).Differs)
}

func TestKeepUnmanagedComparesASizeLimitAsAQuantity(t *testing.T) {
	d := func(q string) string {
		return doc("Pod", `"spec":{"volumes":[{"name":"v","emptyDir":{"sizeLimit":"`+q+`"}}]}`)
	}
	in := held(t, d("1Gi"), d("1024Mi"), opm(`{"f:spec":{"f:volumes":{"k:{\"name\":\"v\"}":{".":{},"f:name":{},"f:emptyDir":{".":{},"f:sizeLimit":{}}}}}}`))
	annotate(in.Live, `.spec.volumes[name="v"].emptyDir.sizeLimit`)
	assert.Empty(t, keep(t, in).Differs)
}

// The hard limits of a quota and the capacity of a volume are quantities too.
func TestKeepUnmanagedComparesAQuotaAndACapacityAsAQuantity(t *testing.T) {
	for kind, field := range map[string]string{"ResourceQuota": "hard", "PersistentVolume": "capacity"} {
		t.Run(kind, func(t *testing.T) {
			spec := func(q string) string { return doc(kind, `"spec":{"`+field+`":{"storage":"`+q+`"}}`) }
			in := held(t, spec("1Gi"), spec("1024Mi"), opm(`{"f:spec":{"f:`+field+`":{"f:storage":{}}}}`))
			annotate(in.Live, ".spec."+field+".storage")
			assert.Empty(t, keep(t, in).Differs)
		})
	}
}

// One of the field sets has the paths of another API version: who holds the
// rest of a named block is not known, so its live value is sent and differs.
func TestKeepUnmanagedOneOwnerNotKnown(t *testing.T) {
	in := held(t, cont(`,"resources":{"limits":{"cpu":"r"},"requests":{"cpu":"1"}}`), cont(""), opm(cset("")),
		rival(`{"f:spec":{"f:containers":{"k:{\"name\":\"a\"}":{"f:resources":{"f:limits":{"f:cpu":{}}}}}}}`), hand(`{"f:old":{}}`))
	managed := in.Live.GetManagedFields()
	managed[2].APIVersion = "v1beta1"
	in.Live.SetManagedFields(managed)
	annotate(in.Live, ca+".resources", ca+".resources.requests")
	got := keep(t, in)
	assert.Equal(t, map[string]any{"requests": map[string]any{"cpu": "1"}}, c0(t, got)["resources"])
	assert.Equal(t, []string{ca + ".resources", ca + ".resources.requests"}, got.Differs)
}

// The render has an empty block that Kubernetes does not store.
func TestKeepUnmanagedAnEmptyBlockIsNoDifference(t *testing.T) {
	in := held(t, cont(""), cont(`,"resources":{}`), opm(cset("")))
	annotate(in.Live, ca+".resources")
	assert.Empty(t, keep(t, in).Differs)
}

// Owners unknown, a value that Kubernetes may have filled in.
func TestKeepUnmanagedUnknownOwnersKeepWhatMayBeADefault(t *testing.T) {
	in := held(t, cont(`,"resources":{"limits":{"cpu":"1"}}`), cont(""))
	in.Live.SetManagedFields(nil)
	annotate(in.Live, ca+".resources")
	got := keep(t, in)
	assert.Equal(t, map[string]any{"limits": map[string]any{"cpu": "1"}}, c0(t, got)["resources"])
	assert.Equal(t, []string{ca + ".resources"}, got.Differs)
}

// Marks and Secrets.

// No managed fields, a mark by hand named.
func TestKeepUnmanagedWritesNoMarkOfUnknownOwner(t *testing.T) {
	in := held(t, doc("Pod", `"metadata":{"annotations":{"opmodel.dev/adopt":"u"}}`), doc("Pod", `"spec":{}`))
	in.Live.SetManagedFields(nil)
	annotate(in.Live, ".metadata.annotations.opmodel.dev/adopt")
	assert.NotContains(t, keep(t, in).Apply.GetAnnotations(), "opmodel.dev/adopt")
}

// No managed fields, the module has a mark, all annotations named.
func TestKeepUnmanagedKeepsTheMarkOfTheModule(t *testing.T) {
	in := held(t, doc("Pod", `"metadata":{"annotations":{"a":"1"}}`), doc("Pod", `"metadata":{"annotations":{"a":"0"}}`))
	in.Live.SetManagedFields(nil)
	annotate(in.Live, ".metadata.annotations")
	annotate(in.Rendered, ".metadata.annotations")
	assert.Contains(t, keep(t, in).Apply.GetAnnotations(), "opmodel.dev/unmanaged-fields")
}

// .data named, render has stringData.
func TestKeepUnmanagedSecretDataNamedAsAWhole(t *testing.T) {
	in := held(t, doc("Secret", `"data":{"p":"aGFuZA=="}`), doc("Secret", `"stringData":{"p":"m"}`), opm(`{"f:data":{"f:p":{}}}`))
	annotate(in.Live, ".data")
	got := keep(t, in)
	assert.Equal(t, map[string]any{"p": "aGFuZA=="}, got.Apply.Object["data"])
	assert.NotContains(t, got.Apply.Object, "stringData")
}

// Rival wrote the key through stringData.
func TestKeepUnmanagedSecretKeyOfAnotherProgram(t *testing.T) {
	in := held(t, doc("Secret", `"data":{"p":"cml2YWw="}`), doc("Secret", `"stringData":{"p":"m"}`), rival(`{"f:stringData":{"f:p":{}}}`))
	annotate(in.Live, ".data.p")
	got := keep(t, in)
	assert.NotContains(t, got.Apply.Object, "data")
	assert.NotContains(t, got.Apply.Object, "stringData")
}

// The render has an unnamed key in data and stringData.
func TestKeepUnmanagedSecretKeyInDataAndStringData(t *testing.T) {
	in := held(t, doc("Secret", `"data":{"p":"aGFuZA==","u":"bQ=="}`), doc("Secret", `"data":{"u":"eA=="},"stringData":{"u":"m","p":"m"}`), opm(`{"f:data":{"f:p":{},"f:u":{}}}`))
	annotate(in.Live, ".data.p")
	assert.Equal(t, map[string]any{"p": "aGFuZA==", "u": "eA=="}, keep(t, in).Apply.Object["data"])
}

// The keep annotation is named, a user set it by hand, and the module sets
// another value or none: the mark stays with the user, and with the named
// fields the other ones go back.
func TestKeepUnmanagedLeavesTheKeepMarkToTheUser(t *testing.T) {
	for _, module := range []string{"", `,"annotations":{"opmodel.dev/keep":"false"}`} {
		for _, named := range [][]string{{".metadata.annotations.opmodel.dev/keep"}, {".metadata.annotations"}, {".spec.hostname"}} {
			in := held(t, doc("Pod", `"metadata":{"annotations":{"opmodel.dev/keep":"true"}},"spec":{"hostname":"hand","subdomain":"hand"}`),
				doc("Pod", `"metadata":{"name":"p"`+module+`},"spec":{"hostname":"m","subdomain":"m"}`),
				opm(`{"f:spec":{"f:subdomain":{}}}`),
				hand(`{"f:metadata":{"f:annotations":{"f:opmodel.dev/keep":{}}},"f:spec":{"f:hostname":{}}}`))
			in.Rendered.SetName(in.Live.GetName())
			annotate(in.Live, named...)
			in.Rendered = keep(t, in).Apply
			if fieldowner.KeepSetByHand(in) { // what a frontend does then
				in.Rendered = in.Rendered.DeepCopy()
				unstructured.RemoveNestedField(in.Rendered.Object, "metadata", "annotations", "opmodel.dev/keep")
			}
			assert.NotContains(t, in.Rendered.GetAnnotations(), "opmodel.dev/keep", "%q %v", module, named)
			assert.Equal(t, "m", at(t, in.Rendered, "spec", "subdomain"))
		}
	}
}

// A Namespace is an object of the app, a user set both namespace marks on it by
// hand, and the annotation names them or all annotations: OPM writes neither
// mark, whatever the module says, so they stay with the user and go on counting.
func TestKeepUnmanagedLeavesTheNamespaceMarksToTheUser(t *testing.T) {
	const marks = `"opmodel.dev/prune":"false","opmodel.dev/suspend":"true"`
	for _, module := range []string{"", `"opmodel.dev/prune":"true","opmodel.dev/suspend":"false"`} {
		for _, known := range []bool{true, false} {
			if module != "" && !known {
				continue // with no owner known, a mark of the module has the live value
			}
			for _, named := range [][]string{
				{".metadata.annotations.opmodel.dev/prune", ".metadata.annotations.opmodel.dev/suspend"},
				{".metadata.annotations"},
			} {
				in := held(t, doc("Namespace", `"metadata":{"name":"shop","annotations":{`+marks+`}}`),
					doc("Namespace", `"metadata":{"name":"shop","annotations":{`+module+`}}`),
					hand(`{"f:metadata":{"f:annotations":{"f:opmodel.dev/prune":{},"f:opmodel.dev/suspend":{}}}}`))
				if !known {
					in.Live.SetManagedFields(nil)
				}
				annotate(in.Live, named...)
				sent := keep(t, in).Apply.GetAnnotations()
				assert.False(t, labels.PruneMark(sent).Set, "%q %v %v", module, known, named)
				assert.False(t, labels.SuspendMark(sent).Set, "%q %v %v", module, known, named)

				live := in.Live.GetAnnotations()
				assert.Equal(t, labels.NamespaceMark{Set: true, Written: "false"}, labels.PruneMark(live))
				assert.Equal(t, labels.NamespaceMark{Set: true, Value: true, Written: "true"}, labels.SuspendMark(live))
			}
		}
	}
}
