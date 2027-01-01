package fieldowner_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/fieldowner"
)

// patched is the recorded refusal most alterations start from: opm-cli applied
// port 80, kubectl patch changed it to 8080, and port 80 is applied again.
const patched = "container-port-patched"

func anyone(string) bool { return true }
func nobody(string) bool { return false }

// refused reads an apply that an API server of Kubernetes 1.37 refused: the
// live object before it, the rendered object, the applying manager and the
// answer.
func refused(t *testing.T, name string) fieldowner.TakeoverInput {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "refused", name+".json"))
	require.NoError(t, err)
	var doc struct {
		Live, Rendered json.RawMessage
		Owner          string
		Refusal        metav1.Status
	}
	require.NoError(t, json.Unmarshal(raw, &doc))
	live, rendered := &unstructured.Unstructured{}, &unstructured.Unstructured{}
	require.NoError(t, live.UnmarshalJSON(doc.Live))
	require.NoError(t, rendered.UnmarshalJSON(doc.Rendered))
	return fieldowner.TakeoverInput{
		Input:   fieldowner.Input{Live: live, Rendered: rendered, Managers: runtimes},
		Owner:   doc.Owner,
		Refusal: &apierrors.StatusError{ErrStatus: doc.Refusal},
		From:    fieldowner.Kubectl,
	}
}

// listEntry is a list entry, as managed fields and as a message name it.
type listEntry struct{ path, field string }

func containerPort(container string, port int, protocol string) listEntry {
	return listEntry{
		path: fmt.Sprintf(`f:spec f:template f:spec f:containers k:{"name":%q} f:ports k:{"containerPort":%d,"protocol":%q}`,
			container, port, protocol),
		field: fmt.Sprintf(`.spec.template.spec.containers[name=%q].ports[containerPort=%d,protocol=%q]`, container, port, protocol),
	}
}

func servicePort(port int) listEntry {
	return listEntry{
		path:  fmt.Sprintf(`f:spec f:ports k:{"port":%d,"protocol":"TCP"}`, port),
		field: fmt.Sprintf(`.spec.ports[port=%d,protocol="TCP"]`, port),
	}
}

// holder names one managed-fields entry the way the API server tells them
// apart.
type holder struct {
	manager     string
	operation   metav1.ManagedFieldsOperationType
	apiVersion  string
	subresource string
}

// holdings reads who holds which paths. A manager that holds nothing is left
// out.
func holdings(t *testing.T, managed []metav1.ManagedFieldsEntry) map[holder][]string {
	t.Helper()
	out := map[holder][]string{}
	for _, m := range managed {
		require.Equal(t, "FieldsV1", m.FieldsType)
		require.NotNil(t, m.FieldsV1)
		raw, err := json.Marshal(m.FieldsV1)
		require.NoError(t, err)
		var set map[string]any
		require.NoError(t, json.Unmarshal(raw, &set))
		h := holder{m.Manager, m.Operation, m.APIVersion, m.Subresource}
		require.NotContains(t, out, h, "one entry for each manager, operation, version and subresource")
		if paths := members(set, nil); len(paths) > 0 {
			out[h] = paths
		}
	}
	return out
}

// members lists the paths a field set holds: a path is held when nothing
// stands below it or when it has the member ".".
func members(set map[string]any, at []string) []string {
	var out []string
	for key, below := range set {
		if key == "." {
			out = append(out, strings.Join(at, " "))
			continue
		}
		path := append(slices.Clone(at), key)
		if next, ok := below.(map[string]any); ok && len(next) > 0 {
			out = append(out, members(next, path)...)
			continue
		}
		out = append(out, strings.Join(path, " "))
	}
	slices.Sort(out)
	return out
}

// taken is an entry that a takeover has to move, and who holds it before.
type taken struct {
	manager   string
	operation metav1.ManagedFieldsOperationType
	entry     listEntry
}

// assertTakeover judges in and checks that exactly want moved into the Apply
// entry of the owner, and that every other ownership stayed.
func assertTakeover(t *testing.T, in fieldowner.TakeoverInput, want ...taken) {
	t.Helper()
	live, rendered := in.Live.DeepCopy(), in.Rendered.DeepCopy()
	got, ok := fieldowner.TakeOverRefused(in)
	require.True(t, ok, "the refused apply is given a takeover")
	assert.Equal(t, live, in.Live, "the live object is not modified")
	assert.Equal(t, rendered, in.Rendered, "the rendered object is not modified")

	version := in.Rendered.GetAPIVersion()
	after := holdings(t, in.Live.GetManagedFields())
	owner := holder{in.Owner, metav1.ManagedFieldsOperationApply, version, ""}
	var fields []fieldowner.TakenField
	touched := map[holder]bool{owner: true}
	for _, w := range want {
		fields = append(fields, fieldowner.TakenField{Manager: w.manager, Field: w.entry.field})
		from := holder{w.manager, w.operation, version, ""}
		touched[from] = true
		var moved, kept []string
		for _, p := range after[from] {
			if p == w.entry.path || strings.HasPrefix(p, w.entry.path+" ") {
				moved = append(moved, p)
			} else {
				kept = append(kept, p)
			}
		}
		require.NotEmpty(t, moved, "the recorded object has %s held by %s", w.entry.field, w.manager)
		after[from] = kept
		if len(kept) == 0 {
			delete(after, from)
		}
		all := slices.Concat(after[owner], moved)
		slices.Sort(all)
		after[owner] = slices.Compact(all)
	}
	assert.ElementsMatch(t, fields, got.Fields)

	managed := patchedFields(t, got.Patch)
	assert.Equal(t, after, holdings(t, managed))
	for _, m := range in.Live.GetManagedFields() {
		if !touched[holder{m.Manager, m.Operation, m.APIVersion, m.Subresource}] {
			assert.Contains(t, managed, m, "the entry of %s stays as it was", m.Manager)
		}
	}
}

// patchedFields reads the managed fields a takeover patch sets.
func patchedFields(t *testing.T, patch []byte) []metav1.ManagedFieldsEntry {
	t.Helper()
	var doc struct{ Metadata metav1.ObjectMeta }
	require.NoError(t, json.Unmarshal(patch, &doc))
	return doc.Metadata.ManagedFields
}

// setPorts replaces the ports of a container of the Deployment obj.
func setPorts(t *testing.T, obj *unstructured.Unstructured, container int, ports ...any) {
	t.Helper()
	containers := containersOf(t, obj)
	containers[container].(map[string]any)["ports"] = ports
	setContainers(t, obj, containers)
}

func containersOf(t *testing.T, obj *unstructured.Unstructured) []any {
	t.Helper()
	containers, found, err := unstructured.NestedSlice(obj.Object, "spec", "template", "spec", "containers")
	require.NoError(t, err)
	require.True(t, found)
	return containers
}

func setContainers(t *testing.T, obj *unstructured.Unstructured, containers []any) {
	t.Helper()
	require.NoError(t, unstructured.SetNestedSlice(obj.Object, containers, "spec", "template", "spec", "containers"))
}

func port(name string, number int64) map[string]any {
	return map[string]any{"name": name, "containerPort": number}
}

// setCauses replaces the causes of the refusal.
func setCauses(t *testing.T, in *fieldowner.TakeoverInput, causes ...metav1.StatusCause) {
	t.Helper()
	var status *apierrors.StatusError
	require.ErrorAs(t, in.Refusal, &status)
	status.ErrStatus.Details.Causes = causes
}

func duplicate(field string) metav1.StatusCause {
	return metav1.StatusCause{Type: metav1.CauseTypeFieldValueDuplicate, Message: `Duplicate value: "http"`, Field: field}
}

// editManaged changes the managed fields of the live object.
func editManaged(in *fieldowner.TakeoverInput, edit func([]metav1.ManagedFieldsEntry) []metav1.ManagedFieldsEntry) {
	in.Live.SetManagedFields(edit(in.Live.GetManagedFields()))
}

// editEntry changes the managed-fields entry of one manager.
func editEntry(t *testing.T, in *fieldowner.TakeoverInput, manager string, edit func(*metav1.ManagedFieldsEntry)) {
	t.Helper()
	editManaged(in, func(all []metav1.ManagedFieldsEntry) []metav1.ManagedFieldsEntry {
		i := slices.IndexFunc(all, func(m metav1.ManagedFieldsEntry) bool { return m.Manager == manager })
		require.GreaterOrEqual(t, i, 0)
		edit(&all[i])
		return all
	})
}

// replaceFields replaces a text of a recorded field set.
func replaceFields(t *testing.T, m *metav1.ManagedFieldsEntry, old, replacement string) {
	t.Helper()
	raw, err := json.Marshal(m.FieldsV1)
	require.NoError(t, err)
	require.Contains(t, string(raw), old)
	m.FieldsV1 = &metav1.FieldsV1{}
	require.NoError(t, json.Unmarshal([]byte(strings.Replace(string(raw), old, replacement, 1)), m.FieldsV1))
}

// alsoHeldBy records that another manager holds what kubectl-patch holds.
func alsoHeldBy(manager string) func([]metav1.ManagedFieldsEntry) []metav1.ManagedFieldsEntry {
	return func(all []metav1.ManagedFieldsEntry) []metav1.ManagedFieldsEntry {
		for _, m := range all {
			if m.Manager == "kubectl-patch" {
				m.Manager = manager
				return append(all, m)
			}
		}
		return all
	}
}

func TestTakeOverRefused(t *testing.T) {
	const apply, update = metav1.ManagedFieldsOperationApply, metav1.ManagedFieldsOperationUpdate

	for _, tt := range []struct {
		name     string
		recorded string
		from     func(string) bool
		want     taken
	}{
		{"a container port changed with kubectl", patched, fieldowner.Kubectl, taken{"kubectl-patch", update, containerPort("shop", 8080, "TCP")}},
		{"a Service port changed with kubectl", "service-port-patched", fieldowner.Kubectl, taken{"kubectl-patch", update, servicePort(8080)}},
		{"a port that a rollback and the owner both hold", "container-port-rolled-back", fieldowner.Kubectl, taken{"kubectl", update, containerPort("shop", 80, "TCP")}},
		{"a port, a variable, a container and a restart by hand stay", "container-port-among-additions", fieldowner.Kubectl, taken{"kubectl-patch", update, containerPort("shop", 8080, "TCP")}},
		{"a manager that holds only other fields need not be allowed", "container-port-among-additions", func(m string) bool { return m == "kubectl-patch" }, taken{"kubectl-patch", update, containerPort("shop", 8080, "TCP")}},
		{"an object that kubectl apply made", "container-port-client-side-apply", fieldowner.Kubectl, taken{"kubectl-client-side-apply", update, containerPort("shop", 80, "TCP")}},
		{"an object that kubectl apply --server-side made", "container-port-server-side-apply", fieldowner.Kubectl, taken{"kubectl", apply, containerPort("shop", 80, "TCP")}},
		{"a port that both runtimes hold", "container-port-two-runtimes", nobody, taken{"opm-controller", apply, containerPort("shop", 80, "TCP")}},
		{"a container port that only the controller holds", "container-port-controller-only", nobody, taken{"opm-controller", apply, containerPort("shop", 80, "TCP")}},
		{"a Service port that only the controller holds", "service-port-controller-only", nobody, taken{"opm-controller", apply, servicePort(80)}},
		{"a variable of the controller stays beside the port", "container-port-controller-only-variable-dropped", nobody, taken{"opm-controller", apply, containerPort("shop", 80, "TCP")}},
		{"a container port that only the CLI holds", "container-port-cli-only", nobody, taken{"opm-cli", apply, containerPort("shop", 80, "TCP")}},
		{"a Service port that only the CLI holds", "service-port-cli-only", nobody, taken{"opm-cli", apply, servicePort(80)}},
		{"a runtime is taken from when no function is passed", "container-port-controller-only", nil, taken{"opm-controller", apply, containerPort("shop", 80, "TCP")}},
		{"kubectl changed an object of the controller", "container-port-controller-then-patched", fieldowner.Kubectl, taken{"kubectl-patch", update, containerPort("shop", 8080, "TCP")}},
		{"another program holds a field of a second port that the render replaces too", "container-port-beside-field-of-other-program", fieldowner.Kubectl, taken{"kubectl-patch", update, containerPort("shop", 8080, "TCP")}},
		{"a rendered port keeps the host address that kubectl set on it", "host-address-set-on-rendered-port", fieldowner.Kubectl, taken{"kubectl-patch", update, containerPort("shop", 81, "TCP")}},
		{"kubectl set a host address on another rendered port, its own port with that address stays", "host-address-set-on-another-port", fieldowner.Kubectl, taken{"kubectl-patch", update, containerPort("shop", 8080, "TCP")}},
		{"the render has another host address than kubectl set, a port with that one stays", "host-address-set-render-has-another", fieldowner.Kubectl, taken{"kubectl-patch", update, containerPort("shop", 8080, "TCP")}},
		{"a port by hand of which only the owner holds the name stays", "port-name-held-by-owner-only", fieldowner.Kubectl, taken{"kubectl", apply, containerPort("shop", 80, "TCP")}},
		{"a Service port by hand of which only the owner holds the node port stays", "node-port-held-by-owner-only", fieldowner.Kubectl, taken{"kubectl", apply, servicePort(80)}},
		{"another program, when every manager is allowed", "container-port-other-program", anyone, taken{"some-ui", update, containerPort("shop", 8080, "TCP")}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in := refused(t, tt.recorded)
			in.From = tt.from
			assertTakeover(t, in, tt.want)
		})
	}

	// The rest alters a recorded answer.
	byPatch := taken{"kubectl-patch", update, containerPort("shop", 8080, "TCP")}

	t.Run("each manager that holds the entry is taken from and named", func(t *testing.T) {
		in := refused(t, patched)
		editManaged(&in, alsoHeldBy("some-ui"))
		in.From = anyone
		assertTakeover(t, in, byPatch, taken{"some-ui", update, containerPort("shop", 8080, "TCP")})
	})

	t.Run("every cause is answered", func(t *testing.T) {
		in := refused(t, "container-port-among-additions")
		setContainers(t, in.Rendered, append(containersOf(t, in.Rendered),
			map[string]any{"name": "debug", "image": "busybox", "ports": []any{port("http", 7001)}}))
		setCauses(t, &in, duplicate("spec.template.spec.containers[0].ports[2].name"), duplicate("spec.template.spec.containers[1].ports[1].name"))
		assertTakeover(t, in, byPatch, taken{"kubectl-patch", update, containerPort("debug", 7000, "TCP")})
	})

	t.Run("the same number with another protocol is another entry", func(t *testing.T) {
		in := refused(t, patched)
		setPorts(t, in.Live, 0, map[string]any{"name": "http", "containerPort": int64(80), "protocol": "UDP"})
		editEntry(t, &in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) {
			replaceFields(t, m, `k:{\"containerPort\":8080,\"protocol\":\"TCP\"}`, `k:{\"containerPort\":80,\"protocol\":\"UDP\"}`)
		})
		assertTakeover(t, in, taken{"kubectl-patch", update, containerPort("shop", 80, "UDP")})
	})

	for name, tt := range map[string]struct {
		recorded string
		entry    listEntry
	}{
		"a container port": {"container-port-with-field-of-other-program", containerPort("shop", 8080, "TCP")},
		"a Service port":   {"service-port-with-field-of-other-program", servicePort(8080)},
	} {
		t.Run("every manager is allowed, and one that holds only a field of "+name+" is named", func(t *testing.T) {
			in := refused(t, tt.recorded)
			in.From = anyone
			assertTakeover(t, in, taken{"kubectl-patch", update, tt.entry}, taken{"some-ui", update, tt.entry})
		})
	}

	t.Run("another command of kubectl holds only a field of the entry", func(t *testing.T) {
		in := refused(t, "container-port-with-field-of-other-program")
		editEntry(t, &in, "some-ui", func(m *metav1.ManagedFieldsEntry) { m.Manager = "kubectl-edit" })
		assertTakeover(t, in, byPatch, taken{"kubectl-edit", update, containerPort("shop", 8080, "TCP")})
	})

	t.Run("another program that holds the name of a second port too does not hold that port", func(t *testing.T) {
		in := refused(t, "container-port-beside-field-of-other-program")
		editEntry(t, &in, "some-ui", func(m *metav1.ManagedFieldsEntry) {
			replaceFields(t, m, `{"f:hostPort":{}}`, `{"f:hostPort":{},"f:name":{}}`)
		})
		assertTakeover(t, in, byPatch)
	})

	t.Run("the owner keeps a list it applied empty", func(t *testing.T) {
		in := refused(t, patched)
		editEntry(t, &in, "opm-cli", func(m *metav1.ManagedFieldsEntry) {
			replaceFields(t, m, `"f:name":{}`, `"f:name":{},"f:ports":{}`)
		})
		assertTakeover(t, in, byPatch)
	})

	t.Run("an update of the owner moves into its Apply entry", func(t *testing.T) {
		in := refused(t, patched)
		editEntry(t, &in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) { m.Manager = "opm-cli" })
		assertTakeover(t, in, taken{"opm-cli", update, containerPort("shop", 8080, "TCP")})
	})

	t.Run("an Apply entry of the owner for a subresource is left", func(t *testing.T) {
		in := refused(t, patched)
		editEntry(t, &in, "opm-cli", func(m *metav1.ManagedFieldsEntry) { m.Subresource = "status" })
		assertTakeover(t, in, byPatch)
	})

	hostPort := func(name string, number int64, protocol string) map[string]any {
		return map[string]any{"name": name, "containerPort": number, "hostPort": int64(53), "protocol": protocol}
	}
	hostPortRefused := metav1.StatusCause{Type: metav1.CauseTypeFieldValueDuplicate, Message: `Duplicate value: "TCP//53"`, Field: "spec.template.spec.containers[0].ports[1].hostPort"}

	t.Run("a host port that two protocols of the render share", func(t *testing.T) {
		in := refused(t, patched)
		setPorts(t, in.Rendered, 0, hostPort("http", 80, "TCP"), hostPort("udp", 80, "UDP"))
		setPorts(t, in.Live, 0, hostPort("http", 8080, "TCP"), hostPort("udp", 80, "UDP"))
		setCauses(t, &in, duplicate("spec.template.spec.containers[0].ports[1].name"), hostPortRefused)
		assertTakeover(t, in, byPatch)
	})

	for name, other := range map[string]map[string]any{
		"another protocol":     {"protocol": "UDP"},
		"another host address": {"hostIP": "127.0.0.1"},
	} {
		t.Run("a port by hand with the same host port and "+name+" stays", func(t *testing.T) {
			in := refused(t, "container-port-among-additions")
			setPorts(t, in.Rendered, 0, hostPort("http", 80, "TCP"))
			ports := containersOf(t, in.Live)[0].(map[string]any)["ports"].([]any)
			for _, p := range ports {
				p := p.(map[string]any)
				p["hostPort"] = int64(53)
				if p["name"] != "http" {
					maps.Copy(p, other)
				}
			}
			require.Len(t, ports, 2)
			if other["protocol"] == "UDP" {
				editEntry(t, &in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) {
					replaceFields(t, m, `k:{\"containerPort\":9100,\"protocol\":\"TCP\"}`, `k:{\"containerPort\":9100,\"protocol\":\"UDP\"}`)
				})
			}
			setPorts(t, in.Live, 0, ports...)
			setCauses(t, &in, duplicate("spec.template.spec.containers[0].ports[1].name"), hostPortRefused)
			assertTakeover(t, in, byPatch)
		})
	}

	// side is a second container of the module with one port.
	side := func(t *testing.T, in *fieldowner.TakeoverInput, rendered int64) {
		t.Helper()
		container := func(p map[string]any) map[string]any {
			return map[string]any{"name": "side", "image": "busybox", "ports": []any{p}}
		}
		live := port("metrics", 81)
		live["protocol"] = "TCP"
		setContainers(t, in.Live, append(containersOf(t, in.Live), container(live)))
		setContainers(t, in.Rendered, append(containersOf(t, in.Rendered), container(port("metrics", rendered))))
		editEntry(t, in, "opm-cli", func(m *metav1.ManagedFieldsEntry) {
			replaceFields(t, m, `"f:containers":{`, `"f:containers":{"k:{\"name\":\"side\"}":{".":{},"f:name":{},"f:ports":{"k:{\"containerPort\":81,\"protocol\":\"TCP\"}":{".":{},"f:name":{},"f:containerPort":{}}}},`)
		})
	}
	t.Run("an unchanged port of another container", func(t *testing.T) {
		in := refused(t, patched)
		side(t, &in, 81)
		// kubectl holds the unchanged port too, as after a rollback.
		editEntry(t, &in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) {
			replaceFields(t, m, `"f:containers":{`, `"f:containers":{"k:{\"name\":\"side\"}":{"f:ports":{"k:{\"containerPort\":81,\"protocol\":\"TCP\"}":{".":{},"f:name":{}}}},`)
		})
		assertTakeover(t, in, byPatch)
	})
	t.Run("the next version changes a second port that only the owner holds", func(t *testing.T) {
		in := refused(t, patched)
		side(t, &in, 82)
		assertTakeover(t, in, byPatch)
	})

	t.Run("the owner is taken from although it is not passed as a runtime", func(t *testing.T) {
		in := refused(t, patched)
		editEntry(t, &in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) { m.Manager = "opm-cli" })
		in.Managers, in.From = nil, nil
		assertTakeover(t, in, taken{"opm-cli", update, containerPort("shop", 8080, "TCP")})
	})

	t.Run("a wrapped refusal is read", func(t *testing.T) {
		in := refused(t, patched)
		in.Refusal = fmt.Errorf("Deployment/a: %w", in.Refusal)
		assertTakeover(t, in, byPatch)
	})

	t.Run("a render without a namespace", func(t *testing.T) {
		in := refused(t, patched)
		in.Rendered.SetNamespace("")
		assertTakeover(t, in, byPatch)
	})
}

func TestTakeOverRefusedPatch(t *testing.T) {
	for _, recorded := range []string{patched, "service-port-patched", "container-port-controller-only", "container-port-among-additions"} {
		t.Run(recorded, func(t *testing.T) {
			in := refused(t, recorded)
			got, ok := fieldowner.TakeOverRefused(in)
			require.True(t, ok)

			var patch map[string]any
			require.NoError(t, json.Unmarshal(got.Patch, &patch))
			assert.Equal(t, []string{"metadata"}, slices.Collect(maps.Keys(patch)))
			metadata, _ := patch["metadata"].(map[string]any)
			assert.ElementsMatch(t, []string{"managedFields", "resourceVersion", "uid"}, slices.Collect(maps.Keys(metadata)))
			assert.Equal(t, in.Live.GetResourceVersion(), metadata["resourceVersion"])
			assert.Equal(t, string(in.Live.GetUID()), metadata["uid"])

			for range 20 {
				again, _ := fieldowner.TakeOverRefused(in)
				require.Equal(t, string(got.Patch), string(again.Patch), "the same input gives the same patch")
				require.Equal(t, got.Fields, again.Fields)
			}
			// Two calls in one second would hide a clock.
			var recordedTimes []string
			for _, m := range in.Live.GetManagedFields() {
				recordedTimes = append(recordedTimes, m.Time.UTC().String())
			}
			for _, m := range patchedFields(t, got.Patch) {
				if m.Time != nil {
					assert.Contains(t, recordedTimes, m.Time.UTC().String(), "a time comes from the live object, never from the clock")
				}
			}
		})
	}
}

// TestTakeOverRefusedNoAction starts each case from an apply that is given a
// takeover, so that none passes because nothing ever is.
func TestTakeOverRefusedNoAction(t *testing.T) {
	const image = "spec.template.spec.containers[0].image"
	for _, tt := range []struct {
		name  string
		alter func(t *testing.T, in *fieldowner.TakeoverInput)
	}{
		{"another program changed the port", func(t *testing.T, in *fieldowner.TakeoverInput) {
			*in = refused(t, "container-port-other-program")
		}},
		{"another program holds the port beside kubectl", func(_ *testing.T, in *fieldowner.TakeoverInput) {
			editManaged(in, alsoHeldBy("some-ui"))
		}},
		{"another program holds only a field of the container port", func(t *testing.T, in *fieldowner.TakeoverInput) {
			*in = refused(t, "container-port-with-field-of-other-program")
		}},
		{"another program holds only a field of the Service port", func(t *testing.T, in *fieldowner.TakeoverInput) {
			*in = refused(t, "service-port-with-field-of-other-program")
		}},
		{"a runtime that is not passed holds the port", func(t *testing.T, in *fieldowner.TakeoverInput) {
			*in = refused(t, "container-port-controller-only")
			in.Managers = []string{"opm-cli"}
		}},
		{"kubectl holds the port and no function is passed", func(_ *testing.T, in *fieldowner.TakeoverInput) { in.From = nil }},
		{"the live object has no resource version", func(_ *testing.T, in *fieldowner.TakeoverInput) { in.Live.SetResourceVersion("") }},
		{"the live object was read at another API version", func(_ *testing.T, in *fieldowner.TakeoverInput) { in.Live.SetAPIVersion("apps/v1beta2") }},
		{"no manager holds the port", func(t *testing.T, in *fieldowner.TakeoverInput) {
			editEntry(t, in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) {
				m.FieldsV1 = &metav1.FieldsV1{}
				require.NoError(t, json.Unmarshal([]byte(`{"f:spec":{"f:replicas":{}}}`), m.FieldsV1))
			})
		}},
		{"the entry was taken before", func(t *testing.T, in *fieldowner.TakeoverInput) {
			got, _ := fieldowner.TakeOverRefused(*in)
			in.Live.SetManagedFields(patchedFields(t, got.Patch))
		}},
		{"the render repeats the name", func(t *testing.T, in *fieldowner.TakeoverInput) {
			*in = refused(t, "render-repeats-port-name")
		}},
		{"the render repeats the name that kubectl holds too", func(t *testing.T, in *fieldowner.TakeoverInput) {
			setPorts(t, in.Rendered, 0, port("http", 80), port("http", 81))
			setCauses(t, in, duplicate("spec.template.spec.containers[0].ports[1].name"), duplicate("spec.template.spec.containers[0].ports[2].name"))
		}},
		{"the render repeats the name in another container", func(t *testing.T, in *fieldowner.TakeoverInput) {
			setContainers(t, in.Rendered, append(containersOf(t, in.Rendered),
				map[string]any{"name": "side", "image": "busybox", "ports": []any{port("http", 81), port("http", 82)}}))
			setCauses(t, in, duplicate("spec.template.spec.containers[0].ports[1].name"), duplicate("spec.template.spec.containers[1].ports[1].name"))
		}},
		{"a container by hand has the host port, beside a port that the apply removes", func(t *testing.T, in *fieldowner.TakeoverInput) {
			*in = refused(t, "renamed-port-beside-host-port-of-other-container")
		}},
		{"the render lacks the image", func(t *testing.T, in *fieldowner.TakeoverInput) {
			*in = refused(t, "render-lacks-image")
		}},
		{"the render lacks the image beside the port", func(t *testing.T, in *fieldowner.TakeoverInput) {
			containers := containersOf(t, in.Rendered)
			delete(containers[0].(map[string]any), "image")
			setContainers(t, in.Rendered, containers)
			setCauses(t, in, duplicate("spec.template.spec.containers[0].ports[1].name"),
				metav1.StatusCause{Type: metav1.CauseTypeFieldValueRequired, Message: "Required value", Field: image})
		}},
		{"the refusal names no cause", func(t *testing.T, in *fieldowner.TakeoverInput) {
			setCauses(t, in)
		}},
		{"the refusal has no details", func(t *testing.T, in *fieldowner.TakeoverInput) {
			var status *apierrors.StatusError
			require.ErrorAs(t, in.Refusal, &status)
			status.ErrStatus.Details = nil
		}},
		{"the refusal is a conflict", func(t *testing.T, in *fieldowner.TakeoverInput) {
			var status *apierrors.StatusError
			require.ErrorAs(t, in.Refusal, &status)
			status.ErrStatus.Reason, status.ErrStatus.Code = metav1.StatusReasonConflict, 409
		}},
		{"the error is not an answer of the API server", func(_ *testing.T, in *fieldowner.TakeoverInput) {
			in.Refusal = errors.New(in.Refusal.Error())
		}},
		{"there is no refusal", func(_ *testing.T, in *fieldowner.TakeoverInput) { in.Refusal = nil }},
		{"the managed fields are absent", func(_ *testing.T, in *fieldowner.TakeoverInput) { in.Live.SetManagedFields(nil) }},
		{"the managed fields of any manager cannot be read", func(t *testing.T, in *fieldowner.TakeoverInput) {
			editManaged(in, alsoHeldBy("some-ui"))
			editEntry(t, in, "some-ui", func(m *metav1.ManagedFieldsEntry) { m.FieldsType = "FieldsV2" })
			in.From = anyone
		}},
		{"the owner applied at another API version", func(t *testing.T, in *fieldowner.TakeoverInput) {
			editEntry(t, in, "opm-cli", func(m *metav1.ManagedFieldsEntry) { m.APIVersion = "apps/v1beta2" })
		}},
		{"the port was written at another API version", func(t *testing.T, in *fieldowner.TakeoverInput) {
			editEntry(t, in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) { m.APIVersion = "apps/v1beta2" })
		}},
		{"the object is being deleted", func(_ *testing.T, in *fieldowner.TakeoverInput) {
			now := metav1.Now()
			in.Live.SetDeletionTimestamp(&now)
		}},
		{"the object does not exist", func(_ *testing.T, in *fieldowner.TakeoverInput) { in.Live = nil }},
		{"nothing is rendered", func(_ *testing.T, in *fieldowner.TakeoverInput) { in.Rendered = nil }},
		{"another object is rendered", func(_ *testing.T, in *fieldowner.TakeoverInput) { in.Rendered.SetName("other") }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := fieldowner.TakeOverRefused(refused(t, patched))
			require.True(t, ok, "without the alteration there is a takeover")

			in := refused(t, patched)
			tt.alter(t, &in)
			got, ok := fieldowner.TakeOverRefused(in)
			assert.False(t, ok)
			assert.Zero(t, got)
		})
	}
}

func TestKubectl(t *testing.T) {
	for _, tt := range []struct {
		manager string
		want    bool
	}{
		{"kubectl", true},
		{"kubectl-edit", true},
		{"kubectl-client-side-apply", true},
		{"kubectlx", false},
		{"my-kubectl", false},
		{"my-kubectl-edit", false},
		{"opm-cli", false},
		{"", false},
	} {
		t.Run(tt.manager, func(t *testing.T) {
			assert.Equal(t, tt.want, fieldowner.Kubectl(tt.manager))
		})
	}
}
