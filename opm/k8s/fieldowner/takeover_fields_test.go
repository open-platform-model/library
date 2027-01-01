package fieldowner_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/fieldowner"
)

// The recorded refusals the alterations of this file start from. In each,
// opm-cli applied the object, kubectl changed it, and opm-cli applies again.
const (
	namelessPort     = "service-port-without-name"
	secretVariable   = "variable-pointed-to-secret"
	valueVariable    = "variable-of-secret-set-to-value"
	emptyDirVolume   = "volume-source-changed-to-empty-dir"
	claimVolume      = "volume-source-changed-to-claim"
	tcpProbe         = "probe-changed-to-tcp-socket"
	httpProbe        = "probe-changed-to-http-get"
	mountOfNoVolume  = "mount-path-changed-volume-dropped"
	portAndVariable  = "port-and-variable-changed"
	limitTooLow      = "limit-below-request"
	nodePortKept     = "service-node-port-kept"
	hookNotAllowed   = "render-sets-hook-in-init-container"
	causeForbidden   = metav1.CauseType("FieldValueForbidden")
	moreThanOneProbe = "Forbidden: may not specify more than 1 handler type"

	emptyVariable     = "empty-variable-beside-refused-one"
	configMapVariable = "variable-moved-to-config-map"
	probeDetail       = "probe-detail-changed-render-has-another-kind"
	volumeDetail      = "volume-detail-changed-render-has-another-source"
	volumeByHand      = "volume-source-changed-mounts-by-hand"
	twoServicePorts   = "service-two-ports-one-node-port-kept"
)

// inShop is something in the container shop.
func inShop(path, field string) listEntry {
	return listEntry{
		path:  `f:spec f:template f:spec f:containers k:{"name":"shop"} ` + path,
		field: `.spec.template.spec.containers[name="shop"]` + field,
	}
}

func variableField(name, field string) listEntry {
	return inShop(`f:env k:{"name":"`+name+`"} f:`+field, `.env[name="`+name+`"].`+field)
}

func volumeSource(volume, source string) listEntry {
	return listEntry{
		path:  `f:spec f:template f:spec f:volumes k:{"name":"` + volume + `"} f:` + source,
		field: `.spec.template.spec.volumes[name="` + volume + `"].` + source,
	}
}

func cause(kind metav1.CauseType, field, message string) metav1.StatusCause {
	return metav1.StatusCause{Type: kind, Field: field, Message: message}
}

func causesOf(t *testing.T, in *fieldowner.TakeoverInput) []metav1.StatusCause {
	t.Helper()
	var status *apierrors.StatusError
	require.ErrorAs(t, in.Refusal, &status)
	return slices.Clone(status.ErrStatus.Details.Causes)
}

// editContainer changes the first container of the Deployment obj.
func editContainer(t *testing.T, obj *unstructured.Unstructured, edit func(container map[string]any)) {
	t.Helper()
	containers := containersOf(t, obj)
	edit(containers[0].(map[string]any))
	setContainers(t, obj, containers)
}

// secretSource is the source of a variable that reads a key of the Secret db.
func secretSource(key string) map[string]any {
	return map[string]any{"secretKeyRef": map[string]any{"name": "db", "key": key}}
}

// addSide gives both objects a second container, side, and lets kubectl-patch
// hold a probe of it that only the live one has.
func addSide(t *testing.T, in *fieldowner.TakeoverInput, probe map[string]any, held string) {
	t.Helper()
	side := func() map[string]any { return map[string]any{"name": "side", "image": "busybox"} }
	setContainers(t, in.Rendered, append(containersOf(t, in.Rendered), side()))
	live := side()
	live["livenessProbe"] = probe
	setContainers(t, in.Live, append(containersOf(t, in.Live), live))
	editEntry(t, in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) {
		replaceFields(t, m, `"f:containers":{`, `"f:containers":{"k:{\"name\":\"side\"}":{"f:livenessProbe":`+held+`},`)
	})
}

// TestTakeOverRefusedFields covers the refusals other than a duplicate value.
// assertTakeover also checks that everything else that was changed by hand
// stays with its manager; what that is in a recorded object, its case names.
func TestTakeOverRefusedFields(t *testing.T) {
	const apply, update = metav1.ManagedFieldsOperationApply, metav1.ManagedFieldsOperationUpdate

	for _, tt := range []struct {
		name     string
		recorded string
		want     []taken
	}{
		{"two Service ports without a name", namelessPort, []taken{{"kubectl-patch", update, servicePort(8080)}}},
		{"a mount without its volume, another mount and volume by hand stay", mountOfNoVolume, []taken{
			{"kubectl-patch", update, inShop(`f:volumeMounts k:{"mountPath":"/other"}`, `.volumeMounts[mountPath="/other"]`)},
		}},
		{"a variable pointed to a Secret, another variable by hand stays", secretVariable, []taken{{"kubectl-set", update, variableField("PASSWORD", "valueFrom")}}},
		{"a variable of a Secret set to a value", valueVariable, []taken{{"kubectl-set", update, variableField("PASSWORD", "value")}}},
		{"a volume source, the answer names the rendered one, another volume by hand stays", emptyDirVolume, []taken{{"kubectl-patch", update, volumeSource("data", "emptyDir")}}},
		{"a volume source, the answer names the one by hand", claimVolume, []taken{{"kubectl-patch", update, volumeSource("data", "persistentVolumeClaim")}}},
		{"a probe kind, the answer names the one by hand, the period by hand stays", tcpProbe, []taken{{"kubectl-patch", update, inShop("f:livenessProbe f:tcpSocket", ".livenessProbe.tcpSocket")}}},
		{"a probe kind, the answer names the rendered one, the period by hand stays", httpProbe, []taken{{"kubectl-patch", update, inShop("f:livenessProbe f:httpGet", ".livenessProbe.httpGet")}}},
		{"a Service port that kept its fixed node port", nodePortKept, []taken{{"kubectl-patch", update, servicePort(8080)}}},
		{"two Service ports of which one kept its fixed node port", twoServicePorts, []taken{
			{"kubectl-patch", update, servicePort(8080)},
			{"kubectl-patch", update, servicePort(8081)},
		}},
		{"a fixed node port, the render has one port and no name for it", "node-port-render-without-name-alone", []taken{{"kubectl-patch", update, servicePort(8080)}}},
		{"two ports, one by hand of which only the owner holds the host port stays", "host-port-held-by-owner-only", []taken{
			{"kubectl", apply, containerPort("shop", 80, "TCP")},
			{"kubectl", apply, containerPort("shop", 95, "TCP")},
		}},
		{"a variable moved from a Secret to a ConfigMap", configMapVariable, []taken{{"kubectl-patch", update, listEntry{
			variableField("PASSWORD", "valueFrom").path + " f:configMapKeyRef", variableField("PASSWORD", "valueFrom").field + ".configMapKeyRef",
		}}}},
		{"a variable, another one that is empty in the render keeps its Secret", emptyVariable, []taken{{"kubectl-patch", update, variableField("MODE", "valueFrom")}}},
		{"a detail of a probe, the render has another kind", probeDetail, []taken{{"kubectl-patch", update, inShop("f:livenessProbe f:httpGet", ".livenessProbe.httpGet")}}},
		{"a detail of a volume, the render has another source", volumeDetail, []taken{{"kubectl-patch", update, volumeSource("data", "secret")}}},
		{"a volume source, mounts of it by hand in an init container and a container by hand stay", volumeByHand, []taken{{"kubectl-patch", update, volumeSource("data", "persistentVolumeClaim")}}},
		{"a port and a variable at once", portAndVariable, []taken{
			{"kubectl-patch", update, containerPort("shop", 8080, "TCP")},
			{"kubectl-set", update, variableField("PASSWORD", "valueFrom")},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assertTakeover(t, refused(t, tt.recorded), tt.want...)
		})
	}

	// The rest alters a recorded answer.
	t.Run("the other runtime holds the source, and no function is passed", func(t *testing.T) {
		in := refused(t, secretVariable)
		editEntry(t, &in, "kubectl-set", func(m *metav1.ManagedFieldsEntry) { m.Manager, m.Operation = "opm-controller", apply })
		in.From = nil
		assertTakeover(t, in, taken{"opm-controller", apply, variableField("PASSWORD", "valueFrom")})
	})

	t.Run("a node port that two protocols of the render share", func(t *testing.T) {
		in := refused(t, nodePortKept)
		ports := func(number int64) []any {
			return []any{
				map[string]any{"name": "http", "port": number, "nodePort": int64(30080), "protocol": "TCP"},
				map[string]any{"name": "http3", "port": number, "nodePort": int64(30080), "protocol": "UDP"},
			}
		}
		require.NoError(t, unstructured.SetNestedSlice(in.Rendered.Object, ports(9090), "spec", "ports"))
		assertTakeover(t, in, taken{"kubectl-patch", update, servicePort(8080)})
	})

	t.Run("the mount that follows from the volume is named first", func(t *testing.T) {
		in := refused(t, emptyDirVolume)
		causes := causesOf(t, &in)
		slices.Reverse(causes)
		setCauses(t, &in, causes...)
		assertTakeover(t, in, taken{"kubectl-patch", update, volumeSource("data", "emptyDir")})
	})

	t.Run("a probe by hand in a container without a rendered one stays", func(t *testing.T) {
		const held = `{".":{},"f:tcpSocket":{".":{},"f:port":{}}}`
		in := refused(t, tcpProbe)
		addSide(t, &in, map[string]any{"tcpSocket": map[string]any{"port": int64(1)}}, held)
		assertTakeover(t, in, taken{"kubectl-patch", update, inShop("f:livenessProbe f:tcpSocket", ".livenessProbe.tcpSocket")})
	})

	t.Run("a source by hand for a variable without a rendered value stays", func(t *testing.T) {
		in := refused(t, secretVariable)
		editContainer(t, in.Rendered, func(c map[string]any) {
			c["env"] = append(c["env"].([]any), map[string]any{"name": "EXTRA"})
		})
		editContainer(t, in.Live, func(c map[string]any) {
			extra := c["env"].([]any)[2].(map[string]any)
			require.Equal(t, "EXTRA", extra["name"])
			delete(extra, "value")
			extra["valueFrom"] = secretSource("EXTRA")
		})
		editEntry(t, &in, "kubectl-set", func(m *metav1.ManagedFieldsEntry) {
			replaceFields(t, m, `{".":{},"f:name":{},"f:value":{}}`, `{"f:valueFrom":{".":{},"f:secretKeyRef":{}}}`)
		})
		assertTakeover(t, in, taken{"kubectl-set", update, variableField("PASSWORD", "valueFrom")})
	})
}

// TestTakeOverRefusedFieldsNoAction starts each case from a similar refusal
// that is given a takeover, so that none passes because nothing ever is.
func TestTakeOverRefusedFieldsNoAction(t *testing.T) {
	const container = "spec.template.spec.containers[0]"
	record := func(name string) func(*testing.T, *fieldowner.TakeoverInput) {
		return func(t *testing.T, in *fieldowner.TakeoverInput) { *in = refused(t, name) }
	}
	otherProgram := func(manager string) func(*testing.T, *fieldowner.TakeoverInput) {
		return func(t *testing.T, in *fieldowner.TakeoverInput) {
			editEntry(t, in, manager, func(m *metav1.ManagedFieldsEntry) { m.Manager = "some-ui" })
		}
	}

	for _, tt := range []struct {
		name  string
		base  string
		alter func(t *testing.T, in *fieldowner.TakeoverInput)
	}{
		// A value that can be meant, or that the render may not have.
		{"a limit by hand below the request", secretVariable, record(limitTooLow)},
		{"a hook the render may not set, beside changes by hand", httpProbe, record(hookNotAllowed)},
		{"the render changes the update strategy", httpProbe, func(t *testing.T, in *fieldowner.TakeoverInput) {
			require.NoError(t, unstructured.SetNestedField(in.Rendered.Object, "Recreate", "spec", "strategy", "type"))
			setCauses(t, in, cause(causeForbidden, "spec.strategy.rollingUpdate", "Forbidden: may not be specified when strategy type is 'Recreate'"))
		}},
		{"a second Service port by hand has a name", namelessPort, func(t *testing.T, in *fieldowner.TakeoverInput) {
			require.NoError(t, unstructured.SetNestedSlice(in.Live.Object,
				[]any{map[string]any{"name": "admin", "port": int64(8080), "protocol": "TCP"}}, "spec", "ports"))
			editEntry(t, in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) {
				replaceFields(t, m, `"f:port":{}`, `"f:name":{},"f:port":{}`)
			})
			setCauses(t, in, cause(metav1.CauseTypeFieldValueRequired, "spec.ports[0].name", "Required value"))
		}},

		// Another program, or nobody, holds what is in the way.
		{"another program changed the Service port", namelessPort, otherProgram("kubectl-patch")},
		{"another program changed the mount", mountOfNoVolume, otherProgram("kubectl-patch")},
		{"another program pointed the variable to a Secret", secretVariable, otherProgram("kubectl-set")},
		{"another program set the variable to a value", valueVariable, otherProgram("kubectl-set")},
		{"another program changed the volume source", emptyDirVolume, otherProgram("kubectl-patch")},
		{"another program changed the probe kind", httpProbe, otherProgram("kubectl-patch")},
		{"another program holds one of the two that are in the way", portAndVariable, otherProgram("kubectl-set")},
		{"another program holds the source beside kubectl", secretVariable, func(t *testing.T, in *fieldowner.TakeoverInput) {
			editManaged(in, func(all []metav1.ManagedFieldsEntry) []metav1.ManagedFieldsEntry {
				i := slices.IndexFunc(all, func(m metav1.ManagedFieldsEntry) bool { return m.Manager == "kubectl-set" })
				require.GreaterOrEqual(t, i, 0)
				other := all[i]
				other.Manager = "some-ui"
				return append(all, other)
			})
		}},
		{"nobody holds the source", secretVariable, func(t *testing.T, in *fieldowner.TakeoverInput) {
			editEntry(t, in, "kubectl-set", func(m *metav1.ManagedFieldsEntry) {
				m.FieldsV1 = &metav1.FieldsV1{}
				require.NoError(t, json.Unmarshal([]byte(`{"f:spec":{"f:replicas":{}}}`), m.FieldsV1))
			})
		}},

		// The render itself has the mistake, so the apply stays refused.
		{"the render has a probe without a kind, beside a container by hand", namelessPort, record("render-lacks-probe-kind")},
		{"the render has an empty claim name, beside a volume by hand", namelessPort, record("render-lacks-claim-name")},
		{"the render mounts a missing volume that has the name of the container", nodePortKept, record("render-mounts-missing-volume-named-like-container")},
		{"the render has a wrong port in the kind that kubectl gave another probe", probeDetail, record("two-probes-changed-render-has-wrong-port")},
		{"the render has the probe of another container incomplete", probeDetail, func(t *testing.T, in *fieldowner.TakeoverInput) {
			setCauses(t, in, append(causesOf(t, in),
				cause(metav1.CauseTypeFieldValueInvalid, "spec.template.spec.containers[1].livenessProbe.httpGet.port", "Invalid value: 0"))...)
		}},
		{"the render has two probe kinds in another container", probeDetail, func(t *testing.T, in *fieldowner.TakeoverInput) {
			setCauses(t, in, append(causesOf(t, in),
				cause(causeForbidden, "spec.template.spec.containers[1].livenessProbe.tcpSocket", moreThanOneProbe))...)
		}},
		{"the render repeats a port name beside the node port", nodePortKept, func(t *testing.T, in *fieldowner.TakeoverInput) {
			require.NoError(t, unstructured.SetNestedSlice(in.Rendered.Object, []any{
				map[string]any{"name": "http", "port": int64(9090), "nodePort": int64(30080)},
				map[string]any{"name": "web", "port": int64(81)},
				map[string]any{"name": "web", "port": int64(82)},
			}, "spec", "ports"))
		}},
		{"the render uses a node port twice", nodePortKept, func(t *testing.T, in *fieldowner.TakeoverInput) {
			require.NoError(t, unstructured.SetNestedSlice(in.Rendered.Object, []any{
				map[string]any{"name": "http", "port": int64(80), "nodePort": int64(30080)},
				map[string]any{"name": "web", "port": int64(81), "nodePort": int64(30080)},
			}, "spec", "ports"))
		}},
		{"the render has no name for its port, beside a port by hand that stays", nodePortKept, record("node-port-render-without-name-beside-port-by-hand")},
		{"the render lacks the name of one of its ports", nodePortKept, func(t *testing.T, in *fieldowner.TakeoverInput) {
			ports, _, err := unstructured.NestedSlice(in.Rendered.Object, "spec", "ports")
			require.NoError(t, err)
			require.NoError(t, unstructured.SetNestedSlice(in.Rendered.Object, append(ports, map[string]any{"port": int64(70)}), "spec", "ports"))
		}},
		{"another program holds the port with the node port", nodePortKept, otherProgram("kubectl-patch")},
		{"the render has the host network, beside host ports by hand", secretVariable, record("host-network-beside-host-ports-by-hand")},
		{"another internal error", nodePortKept, func(t *testing.T, in *fieldowner.TakeoverInput) {
			var status *apierrors.StatusError
			require.ErrorAs(t, in.Refusal, &status)
			status.ErrStatus.Message = "etcdserver: request timed out"
		}},
		{"a container by hand mounts the dropped volume too", mountOfNoVolume, func(t *testing.T, in *fieldowner.TakeoverInput) {
			setContainers(t, in.Live, append(containersOf(t, in.Live), map[string]any{
				"name": "debug", "image": "busybox", "volumeMounts": []any{map[string]any{"name": "data", "mountPath": "/data"}},
			}))
			editEntry(t, in, "kubectl-patch", func(m *metav1.ManagedFieldsEntry) {
				replaceFields(t, m, `"f:containers":{`, `"f:containers":{"k:{\"name\":\"debug\"}":{".":{},"f:name":{},"f:volumeMounts":{"k:{\"mountPath\":\"/data\"}":{".":{},"f:name":{}}}},`)
			})
			setCauses(t, in, append(causesOf(t, in),
				cause(metav1.CauseTypeFieldValueNotFound, "spec.template.spec.containers[1].volumeMounts[0].name", `Not found: "data"`))...)
		}},
		{"another field of a Service port is required", namelessPort, func(t *testing.T, in *fieldowner.TakeoverInput) {
			setCauses(t, in, cause(metav1.CauseTypeFieldValueRequired, "spec.ports[0].nodePort", "Required value"))
		}},
		{"the render has two ports without a name", namelessPort, func(t *testing.T, in *fieldowner.TakeoverInput) {
			require.NoError(t, unstructured.SetNestedSlice(in.Rendered.Object,
				[]any{map[string]any{"port": int64(80)}, map[string]any{"port": int64(81)}}, "spec", "ports"))
			var causes []metav1.StatusCause
			for _, field := range []string{"spec.ports[0].name", "spec.ports[1].name", "spec.ports[2].name"} {
				causes = append(causes, cause(metav1.CauseTypeFieldValueRequired, field, "Required value"))
			}
			setCauses(t, in, causes...)
		}},
		{"the render mounts the missing volume too", mountOfNoVolume, func(t *testing.T, in *fieldowner.TakeoverInput) {
			editContainer(t, in.Rendered, func(c map[string]any) {
				c["volumeMounts"] = []any{map[string]any{"name": "data", "mountPath": "/data"}}
			})
			setCauses(t, in, append(causesOf(t, in),
				cause(metav1.CauseTypeFieldValueNotFound, container+".volumeMounts[2].name", `Not found: "data"`))...)
		}},
		{"the render mounts a missing volume beside the changed one", emptyDirVolume, func(t *testing.T, in *fieldowner.TakeoverInput) {
			editContainer(t, in.Rendered, func(c map[string]any) {
				c["volumeMounts"] = append(c["volumeMounts"].([]any), map[string]any{"name": "cache", "mountPath": "/cache"})
			})
			setCauses(t, in, append(causesOf(t, in),
				cause(metav1.CauseTypeFieldValueNotFound, container+".volumeMounts[2].name", `Not found: "cache"`))...)
		}},
		{"the render sets the value and the source", secretVariable, func(t *testing.T, in *fieldowner.TakeoverInput) {
			editContainer(t, in.Rendered, func(c map[string]any) {
				password := c["env"].([]any)[1].(map[string]any)
				require.Equal(t, "PASSWORD", password["name"])
				password["valueFrom"] = secretSource("PASSWORD")
			})
		}},
		{"the render sets two probe kinds beside the one by hand", httpProbe, func(t *testing.T, in *fieldowner.TakeoverInput) {
			editContainer(t, in.Rendered, func(c map[string]any) {
				c["livenessProbe"].(map[string]any)["exec"] = map[string]any{"command": []any{"true"}}
			})
			setCauses(t, in, cause(causeForbidden, container+".livenessProbe.httpGet", moreThanOneProbe),
				cause(causeForbidden, container+".livenessProbe.tcpSocket", moreThanOneProbe))
		}},
		{"the render lacks the image beside the variable", secretVariable, func(t *testing.T, in *fieldowner.TakeoverInput) {
			editContainer(t, in.Rendered, func(c map[string]any) { delete(c, "image") })
			setCauses(t, in, append(causesOf(t, in),
				cause(metav1.CauseTypeFieldValueRequired, container+".image", "Required value"))...)
		}},
		{"a cause of another type beside the variable", secretVariable, func(t *testing.T, in *fieldowner.TakeoverInput) {
			setCauses(t, in, append(causesOf(t, in),
				cause(metav1.CauseTypeFieldValueNotSupported, container+".imagePullPolicy", `Unsupported value: "Sometimes"`))...)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, ok := fieldowner.TakeOverRefused(refused(t, tt.base))
			require.True(t, ok, "without the alteration there is a takeover")

			in := refused(t, tt.base)
			tt.alter(t, &in)
			got, ok := fieldowner.TakeOverRefused(in)
			assert.False(t, ok)
			assert.Zero(t, got)
		})
	}
}
