package disks_test

import (
	"strings"
	"testing"

	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/encoding/yaml"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"

	"github.com/open-platform-model/library/opm/k8s/disks"
)

// The shapes below are those the opm catalogs 4 and 5 render for one stateful
// component "db" of an instance "shop", and what Kubernetes makes of them.

const (
	catalog4Set = `
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: shop-db
  namespace: shop
  labels:
    app.kubernetes.io/name: db
    component.opmodel.dev/name: db
    module-instance.opmodel.dev/name: shop
spec:
  replicas: 1
  serviceName: shop-db
  template:
    spec:
      containers:
      - name: pg
        image: postgres:17-alpine
        volumeMounts:
        - {name: data, mountPath: /data}
      volumes:
      - name: data
        persistentVolumeClaim: {claimName: shop-db-data}
`
	catalog4Claim = `
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: shop-db-data
  namespace: shop
  labels:
    app.kubernetes.io/name: db
    module-instance.opmodel.dev/name: shop
    volume.opmodel.dev/name: data
spec:
  accessModes: [ReadWriteOnce]
  resources: {requests: {storage: 1Gi}}
`
	catalog5Set = `
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: shop-db
  namespace: shop
  labels:
    app.kubernetes.io/name: db
    component.opmodel.dev/name: db
    module-instance.opmodel.dev/name: shop
spec:
  replicas: 1
  serviceName: shop-db
  template:
    spec:
      containers:
      - name: pg
        image: postgres:17-alpine
        volumeMounts:
        - {name: data, mountPath: /data}
  volumeClaimTemplates:
  - metadata:
      name: data
      labels:
        app.kubernetes.io/name: db
        module-instance.opmodel.dev/name: shop
        volume.opmodel.dev/name: data
    spec:
      accessModes: [ReadWriteOnce]
      resources: {requests: {storage: 1Gi}}
`
)

func obj(t *testing.T, doc string, edit ...func(*unstructured.Unstructured)) *unstructured.Unstructured {
	t.Helper()
	f, err := yaml.Extract("object.yaml", doc)
	require.NoError(t, err)
	data, err := cuecontext.New().BuildFile(f).MarshalJSON()
	require.NoError(t, err)
	u := &unstructured.Unstructured{}
	require.NoError(t, u.UnmarshalJSON(data))
	for _, e := range edit {
		e(u)
	}
	return u
}

// claim is a live claim of the instance, as catalog 5 labels it, under name.
func claim(t *testing.T, name string, edit ...func(*unstructured.Unstructured)) *unstructured.Unstructured {
	t.Helper()
	c := obj(t, catalog4Claim, edit...)
	c.SetName(name)
	return c
}

func unlabel(keys ...string) func(*unstructured.Unstructured) {
	return func(u *unstructured.Unstructured) {
		l := u.GetLabels()
		for _, k := range keys {
			delete(l, k)
		}
		u.SetLabels(l)
	}
}

func label(key, value string) func(*unstructured.Unstructured) {
	return func(u *unstructured.Unstructured) {
		l := u.GetLabels()
		l[key] = value
		u.SetLabels(l)
	}
}

func replicas(n int64) func(*unstructured.Unstructured) {
	return func(u *unstructured.Unstructured) {
		_ = unstructured.SetNestedField(u.Object, n, "spec", "replicas")
	}
}

func deleting(u *unstructured.Unstructured) {
	u.Object["metadata"].(map[string]any)["deletionTimestamp"] = "2026-12-25T10:00:00Z"
}

// podVolume replaces the pod volumes of a StatefulSet with one claim volume.
func podVolume(name, claimName string) func(*unstructured.Unstructured) {
	return func(u *unstructured.Unstructured) {
		_ = unstructured.SetNestedSlice(u.Object, []any{map[string]any{
			"name": name, "persistentVolumeClaim": map[string]any{"claimName": claimName},
		}}, "spec", "template", "spec", "volumes")
	}
}

// move is what a case expects of one volume.
type move struct {
	// volume is "" for "data".
	volume         string
	today, new     string
	source         disks.Source
	missing        string
	exists, unread bool
}

func TestMoves(t *testing.T) {
	render4 := func() []*unstructured.Unstructured {
		return []*unstructured.Unstructured{obj(t, catalog4Set), obj(t, catalog4Claim)}
	}
	render5 := func() []*unstructured.Unstructured {
		return []*unstructured.Unstructured{obj(t, catalog5Set)}
	}
	live4 := []*unstructured.Unstructured{obj(t, catalog4Set)}
	live5 := []*unstructured.Unstructured{obj(t, catalog5Set)}
	old, first := claim(t, "shop-db-data"), claim(t, "data-shop-db-0")
	key := func(name string) types.NamespacedName { return types.NamespacedName{Namespace: "shop", Name: name} }
	const right = "get persistentvolumeclaims in namespace shop"
	noVolumes := obj(t, catalog4Set, func(u *unstructured.Unstructured) {
		unstructured.RemoveNestedField(u.Object, "spec", "template", "spec", "volumes")
	})
	logs := claim(t, "shop-db-logs", label("volume.opmodel.dev/name", "logs"))
	crossed := func() []*unstructured.Unstructured {
		set := obj(t, catalog4Set, func(u *unstructured.Unstructured) {
			_ = unstructured.SetNestedSlice(u.Object, []any{
				map[string]any{"name": "logs", "persistentVolumeClaim": map[string]any{"claimName": "shop-db-data"}},
				map[string]any{"name": "x", "persistentVolumeClaim": map[string]any{"claimName": "shop-db-logs"}},
			}, "spec", "template", "spec", "volumes")
		})
		return []*unstructured.Unstructured{set, old, logs}
	}

	toTemplate := []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromStatefulSet}}
	toNamed := []move{{today: "data-shop-db-0", new: "shop-db-data", source: disks.FromStatefulSet}}

	tests := []struct {
		name string
		in   disks.Input
		want []move
	}{
		// Both directions, with the StatefulSet running.
		{
			name: "4 to 5 with a running app",
			in:   disks.Input{Rendered: render5(), StatefulSets: live4, Claims: []*unstructured.Unstructured{old}},
			want: toTemplate,
		},
		{
			name: "5 to 4 with a running app",
			in:   disks.Input{Rendered: render4(), StatefulSets: live5, Claims: []*unstructured.Unstructured{first}},
			want: toNamed,
		},
		{
			name: "4 to 5 with two copies on one disk",
			in: disks.Input{
				Rendered: []*unstructured.Unstructured{obj(t, catalog5Set, func(u *unstructured.Unstructured) {
					_ = unstructured.SetNestedField(u.Object, int64(2), "spec", "replicas")
				})},
				StatefulSets: live4, Claims: []*unstructured.Unstructured{old},
			},
			want: toTemplate,
		},
		{
			name: "4 to 5 with no copy running",
			in: disks.Input{
				Rendered: []*unstructured.Unstructured{obj(t, catalog5Set, func(u *unstructured.Unstructured) {
					_ = unstructured.SetNestedField(u.Object, int64(0), "spec", "replicas")
				})},
				StatefulSets: live4, Claims: []*unstructured.Unstructured{old},
			},
			want: toTemplate,
		},
		{
			name: "a persistentClaimRef of the old version gives way to an own disk",
			in: disks.Input{
				Rendered:     render5(),
				StatefulSets: []*unstructured.Unstructured{obj(t, catalog4Set, podVolume("data", "by-hand"))},
				Claims:       []*unstructured.Unstructured{claim(t, "by-hand", unlabel("module-instance.opmodel.dev/name", "volume.opmodel.dev/name"))},
			},
			want: []move{{today: "by-hand", new: "data-shop-db-0", source: disks.FromStatefulSet}},
		},
		{
			name: "catalog 4 named the pod volume apart from its claim",
			in: disks.Input{
				Rendered:     render5(),
				StatefulSets: []*unstructured.Unstructured{obj(t, catalog4Set, podVolume("storage", "shop-db-data"))},
				Claims:       []*unstructured.Unstructured{old},
			},
			want: toTemplate,
		},
		{
			name: "the start ordinal names the first copy",
			in: disks.Input{
				Rendered: []*unstructured.Unstructured{obj(t, catalog4Set), obj(t, catalog4Claim)},
				StatefulSets: []*unstructured.Unstructured{obj(t, catalog5Set, func(u *unstructured.Unstructured) {
					_ = unstructured.SetNestedField(u.Object, int64(3), "spec", "ordinals", "start")
				})},
				Claims: []*unstructured.Unstructured{claim(t, "data-shop-db-3")},
			},
			want: []move{{today: "data-shop-db-3", new: "shop-db-data", source: disks.FromStatefulSet}},
		},

		// With no StatefulSet, the claims say where the data is.
		{
			name: "4 to 5 after the StatefulSet was deleted",
			in:   disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{old}},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromLabels}},
		},
		{
			name: "5 to 4 after the StatefulSet was deleted",
			in: disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{
				claim(t, "data-shop-db-1"), first,
			}},
			want: []move{{today: "data-shop-db-0", new: "shop-db-data", source: disks.FromClaimTemplateName}},
		},
		{
			name: "a claim of another tool with the name of the first copy",
			in: disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{
				claim(t, "data-shop-db-0", unlabel("module-instance.opmodel.dev/name", "volume.opmodel.dev/name", "app.kubernetes.io/name")),
			}},
		},
		{
			name: "the label taken from the old claim after a copy",
			in: disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{
				claim(t, "shop-db-data", unlabel("module-instance.opmodel.dev/name")), first,
			}},
		},
		{
			name: "a claim of another instance with the name of the first copy",
			in: disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{
				claim(t, "data-shop-db-0", label("module-instance.opmodel.dev/name", "other")),
			}},
		},
		{
			name: "a catalog 4 claim with no volume label of another component",
			in: disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{
				claim(t, "shop-db-data", unlabel("volume.opmodel.dev/name"), label("app.kubernetes.io/name", "web")),
			}},
		},

		// With no StatefulSet, a new claim that exists does not lift the
		// refusal: it can be a leftover.
		{
			name: "4 to 5 with no StatefulSet and both claims",
			in:   disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{old, first}},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromLabels, exists: true}},
		},
		{
			name: "5 to 4 with no StatefulSet and both claims",
			in:   disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{old, first}},
			want: []move{{today: "data-shop-db-0", new: "shop-db-data", source: disks.FromClaimTemplateName, exists: true}},
		},
		{
			name: "the new claim belongs to another instance",
			in: disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{
				old, claim(t, "data-shop-db-0", label("module-instance.opmodel.dev/name", "other")),
			}},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromLabels, exists: true}},
		},

		// Do not refuse: the applies after a finished move and a reinstall on
		// kept claims.
		{name: "the page at step 7", in: disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{first}}},
		{name: "reinstall of catalog 4 on its kept claim", in: disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{old}}},
		{name: "reinstall of catalog 4 with several copies", in: disks.Input{
			Rendered: []*unstructured.Unstructured{obj(t, catalog4Set, replicas(3)), obj(t, catalog4Claim)},
			Claims:   []*unstructured.Unstructured{old},
		}},
		{name: "reinstall of catalog 5 with one copy", in: disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{first}}},
		{name: "reinstall of catalog 5 with several copies", in: disks.Input{
			Rendered: []*unstructured.Unstructured{obj(t, catalog5Set, replicas(3))},
			Claims:   []*unstructured.Unstructured{first, claim(t, "data-shop-db-1"), claim(t, "data-shop-db-2")},
		}},
		{name: "reinstall of a catalog 4 app whose pod volume is not its key", in: disks.Input{
			Rendered: []*unstructured.Unstructured{obj(t, catalog4Set, podVolume("storage", "shop-db-data")), obj(t, catalog4Claim)},
			Claims:   []*unstructured.Unstructured{old},
		}},

		// Catalog 4 can name the pod volume apart from the volume key.
		{
			name: "back to a pod volume apart from its key, with the app running",
			in: disks.Input{
				Rendered:     []*unstructured.Unstructured{obj(t, catalog4Set, podVolume("storage", "shop-db-data")), obj(t, catalog4Claim)},
				StatefulSets: live5, Claims: []*unstructured.Unstructured{first},
			},
			want: []move{{volume: "storage", today: "data-shop-db-0", new: "shop-db-data", source: disks.FromStatefulSet}},
		},
		{
			name: "back to a pod volume apart from its key, with no StatefulSet",
			in: disks.Input{
				Rendered: []*unstructured.Unstructured{obj(t, catalog4Set, podVolume("storage", "shop-db-data")), obj(t, catalog4Claim)},
				Claims:   []*unstructured.Unstructured{first},
			},
			want: []move{{volume: "storage", today: "data-shop-db-0", new: "shop-db-data", source: disks.FromClaimTemplateName}},
		},
		{
			name: "back to such a pod volume with a claim that has no volume label",
			in: disks.Input{
				Rendered: []*unstructured.Unstructured{
					obj(t, catalog4Set, podVolume("storage", "shop-db-data")),
					obj(t, catalog4Claim, unlabel("volume.opmodel.dev/name")),
				},
				StatefulSets: live5, Claims: []*unstructured.Unstructured{first},
			},
			want: []move{{volume: "storage", today: "data-shop-db-0", new: "shop-db-data", source: disks.FromStatefulSet}},
		},
		{
			name: "a catalog 4 claim with no volume label",
			in: disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{
				claim(t, "shop-db-data", unlabel("volume.opmodel.dev/name")),
			}},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromCatalog4Name}},
		},
		{
			name: "a claim under another name with the labels of the volume",
			in:   disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{claim(t, "z"), claim(t, "restored")}},
			want: []move{{today: "restored", new: "data-shop-db-0", source: disks.FromLabels}},
		},
		{
			name: "a claim that is being deleted still holds the data",
			in:   disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{claim(t, "shop-db-data", deleting)}},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromLabels}},
		},
		{
			name: "a new claim that is being deleted comes back empty",
			in: disks.Input{Rendered: render5(), StatefulSets: live4, Claims: []*unstructured.Unstructured{
				old, claim(t, "data-shop-db-0", deleting),
			}},
			want: toTemplate,
		},

		// A claim left by an earlier apply does not lift the refusal of a
		// running app.
		{
			name: "4 to 5 with a leftover disk of catalog 5",
			in:   disks.Input{Rendered: render5(), StatefulSets: live4, Claims: []*unstructured.Unstructured{old, first}},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromStatefulSet, exists: true}},
		},
		{
			name: "5 to 4 with a leftover disk of catalog 4",
			in:   disks.Input{Rendered: render4(), StatefulSets: live5, Claims: []*unstructured.Unstructured{old, first}},
			want: []move{{today: "data-shop-db-0", new: "shop-db-data", source: disks.FromStatefulSet, exists: true}},
		},
		{
			name: "a leftover disk and a claim of today that is forbidden",
			in: disks.Input{
				Rendered: render5(), StatefulSets: live4, Claims: []*unstructured.Unstructured{first},
				Unreadable: map[types.NamespacedName]string{key("shop-db-data"): right},
			},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromStatefulSet, missing: right, exists: true}},
		},

		// Do not refuse: the applies after a finished move.
		{name: "5 to 5 after a finished move", in: disks.Input{Rendered: render5(), StatefulSets: live5, Claims: []*unstructured.Unstructured{first}}},
		{name: "4 to 4 after a finished move back, beside the disks of 5", in: disks.Input{
			Rendered: render4(), StatefulSets: live4,
			Claims: []*unstructured.Unstructured{old, claim(t, "data-shop-db-1")},
		}},
		{name: "4 to 4 beside a leftover disk of the first copy", in: disks.Input{
			Rendered: render4(), StatefulSets: live4, Claims: []*unstructured.Unstructured{old, first},
		}},
		{name: "5 to 5 beside the old disk", in: disks.Input{
			Rendered: render5(), StatefulSets: live5, Claims: []*unstructured.Unstructured{old, first},
		}},
		{name: "scale up", in: disks.Input{
			Rendered: []*unstructured.Unstructured{obj(t, catalog5Set, replicas(3))}, StatefulSets: live5,
			Claims: []*unstructured.Unstructured{old, first},
		}},
		{name: "scale down", in: disks.Input{
			Rendered:     render5(),
			StatefulSets: []*unstructured.Unstructured{obj(t, catalog5Set, replicas(3))},
			Claims:       []*unstructured.Unstructured{first, claim(t, "data-shop-db-1"), claim(t, "data-shop-db-2")},
		}},
		{name: "a claim template and a pod volume of one name", in: disks.Input{
			Rendered:     []*unstructured.Unstructured{obj(t, catalog5Set, podVolume("data", "shop-db-data")), obj(t, catalog4Claim)},
			StatefulSets: []*unstructured.Unstructured{obj(t, catalog5Set, podVolume("data", "shop-db-data"))},
			Claims:       []*unstructured.Unstructured{old, first},
		}},

		// Do not refuse: no live claim at all.
		{name: "a first install of catalog 5", in: disks.Input{Rendered: render5()}},
		{name: "a first install of catalog 4", in: disks.Input{Rendered: render4()}},
		{name: "a running app whose claim is gone", in: disks.Input{Rendered: render5(), StatefulSets: live4}},
		{name: "templates that made no claim yet", in: disks.Input{Rendered: render4(), StatefulSets: live5}},

		// Do not refuse: nothing changes.
		{name: "4 to 4", in: disks.Input{Rendered: render4(), StatefulSets: live4, Claims: []*unstructured.Unstructured{old}}},
		{name: "4 to 4 without the StatefulSet", in: disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{old}}},
		{name: "5 to 5", in: disks.Input{Rendered: render5(), StatefulSets: live5, Claims: []*unstructured.Unstructured{first}}},
		{
			name: "5 to 5 without the StatefulSet",
			in:   disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{first, claim(t, "data-shop-db-1")}},
		},

		// Do not refuse: a volume that is new in the app.
		{
			name: "a second volume is added",
			in: disks.Input{
				Rendered: []*unstructured.Unstructured{obj(t, catalog5Set, func(u *unstructured.Unstructured) {
					templates, _, _ := unstructured.NestedSlice(u.Object, "spec", "volumeClaimTemplates")
					templates = append(templates, map[string]any{"metadata": map[string]any{"name": "logs"}})
					_ = unstructured.SetNestedSlice(u.Object, templates, "spec", "volumeClaimTemplates")
				})},
				StatefulSets: live5, Claims: []*unstructured.Unstructured{first},
			},
		},
		{
			name: "a new component beside the claims of another",
			in: disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{
				claim(t, "shop-web-data", label("app.kubernetes.io/name", "web")),
			}},
		},
		{
			name: "a claim of another instance with the catalog 4 name",
			in: disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{
				claim(t, "shop-db-data", label("module-instance.opmodel.dev/name", "other")),
			}},
		},
		{
			name: "only the disk of another copy is left",
			in:   disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{claim(t, "data-shop-db-1")}},
		},

		// Do not refuse: the new claim exists.
		{
			name: "4 to 5 after the disk was moved",
			in:   disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{first}},
		},
		{
			name: "5 to 4 after the disk was moved back",
			in:   disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{old, claim(t, "data-shop-db-1")}},
		},
		{
			name: "a size changes",
			in: disks.Input{
				Rendered: []*unstructured.Unstructured{obj(t, catalog5Set, func(u *unstructured.Unstructured) {
					templates, _, _ := unstructured.NestedSlice(u.Object, "spec", "volumeClaimTemplates")
					templates[0].(map[string]any)["spec"] = map[string]any{"resources": map[string]any{"requests": map[string]any{"storage": "2Gi"}}}
					_ = unstructured.SetNestedSlice(u.Object, templates, "spec", "volumeClaimTemplates")
				})},
				StatefulSets: live5, Claims: []*unstructured.Unstructured{first},
			},
		},

		// Do not refuse: a claim the module names and does not render.
		{
			name: "a persistentClaimRef in place of an own disk",
			in: disks.Input{
				Rendered:     []*unstructured.Unstructured{obj(t, catalog4Set, podVolume("data", "by-hand"))},
				StatefulSets: live5, Claims: []*unstructured.Unstructured{first},
			},
		},
		{
			name: "a persistentClaimRef of a claim that does not exist, with no StatefulSet",
			in: disks.Input{
				Rendered: []*unstructured.Unstructured{obj(t, catalog4Set, podVolume("data", "by-hand"))},
				Claims:   []*unstructured.Unstructured{first},
			},
		},

		// The render that was applied last, whose StatefulSet somebody deleted.
		{
			name: "catalog 4 restored beside a leftover disk of catalog 5",
			in:   disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{old, first}, SameRender: true},
		},
		{
			name: "catalog 5 restored beside the old disk",
			in:   disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{old, first}, SameRender: true},
		},
		{
			name: "the same render whose own claim is gone",
			in:   disks.Input{Rendered: render4(), Claims: []*unstructured.Unstructured{first}, SameRender: true},
			want: []move{{today: "data-shop-db-0", new: "shop-db-data", source: disks.FromClaimTemplateName}},
		},
		{
			name: "the same render whose own claim is being deleted",
			in:   disks.Input{Rendered: render5(), Claims: []*unstructured.Unstructured{old, claim(t, "data-shop-db-0", deleting)}, SameRender: true},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromLabels}},
		},
		{
			name: "the same render whose own claim is forbidden",
			in: disks.Input{
				Rendered: render5(), Claims: []*unstructured.Unstructured{old}, SameRender: true,
				Unreadable: map[types.NamespacedName]string{key("data-shop-db-0"): right},
			},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromLabels, missing: right, unread: true}},
		},
		{
			name: "the same render while the live StatefulSet uses the other disk",
			in:   disks.Input{Rendered: render5(), StatefulSets: live4, Claims: []*unstructured.Unstructured{old, first}, SameRender: true},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromStatefulSet, exists: true}},
		},

		// The live StatefulSet lacks the volume: it was switched off, and its
		// claim was kept.
		{
			name: "4 to 5 with the volume switched on again",
			in:   disks.Input{Rendered: render5(), StatefulSets: []*unstructured.Unstructured{noVolumes}, Claims: []*unstructured.Unstructured{old}},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromLabels}},
		},
		{
			name: "5 to 4 with the volume switched on again",
			in:   disks.Input{Rendered: render4(), StatefulSets: []*unstructured.Unstructured{noVolumes}, Claims: []*unstructured.Unstructured{first}},
			want: []move{{today: "data-shop-db-0", new: "shop-db-data", source: disks.FromClaimTemplateName}},
		},
		{
			name: "4 to 4 with the volume switched on again",
			in:   disks.Input{Rendered: render4(), StatefulSets: []*unstructured.Unstructured{noVolumes}, Claims: []*unstructured.Unstructured{old}},
		},
		{
			name: "a volume that is new in the app",
			in:   disks.Input{Rendered: render5(), StatefulSets: []*unstructured.Unstructured{noVolumes}},
		},

		// The pod volume name of one volume is the key of the other.
		{
			name: "a claim the same render mounts for another volume",
			in:   disks.Input{Rendered: crossed(), Claims: []*unstructured.Unstructured{old, logs}},
		},
		{
			name: "such a claim with no volume label",
			in: disks.Input{Rendered: crossed(), Claims: []*unstructured.Unstructured{
				claim(t, "shop-db-data", unlabel("volume.opmodel.dev/name")), claim(t, "shop-db-logs", unlabel("volume.opmodel.dev/name")),
			}},
		},

		// A claim the frontend may not read.
		{
			name: "forbidden claims with a StatefulSet that shows 4 to 5",
			in: disks.Input{Rendered: render5(), StatefulSets: live4, Unreadable: map[types.NamespacedName]string{
				key("shop-db-data"): right, key("data-shop-db-0"): right,
			}},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromStatefulSet, missing: right, unread: true}},
		},
		{
			name: "forbidden claims with a StatefulSet that shows 5 to 4",
			in: disks.Input{Rendered: render4(), StatefulSets: live5, Unreadable: map[types.NamespacedName]string{
				key("shop-db-data"): right, key("data-shop-db-0"): right,
			}},
			want: []move{{today: "data-shop-db-0", new: "shop-db-data", source: disks.FromStatefulSet, missing: right, unread: true}},
		},
		{
			name: "only the new claim is forbidden",
			in: disks.Input{
				Rendered: render5(), StatefulSets: live4, Claims: []*unstructured.Unstructured{old},
				Unreadable: map[types.NamespacedName]string{key("data-shop-db-0"): right},
			},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromStatefulSet, missing: right, unread: true}},
		},
		{
			name: "forbidden with no right named",
			in: disks.Input{Rendered: render5(), StatefulSets: live4, Unreadable: map[types.NamespacedName]string{
				key("shop-db-data"): "",
			}},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromStatefulSet, missing: right}},
		},
		{
			name: "forbidden claims with a StatefulSet that shows no change",
			in: disks.Input{Rendered: render5(), StatefulSets: live5, Unreadable: map[types.NamespacedName]string{
				key("data-shop-db-0"): right,
			}},
		},
		{
			name: "no StatefulSet, the old claim is known and the new one is forbidden",
			in: disks.Input{
				Rendered: render5(), Claims: []*unstructured.Unstructured{old},
				Unreadable: map[types.NamespacedName]string{key("data-shop-db-0"): right},
			},
			want: []move{{today: "shop-db-data", new: "data-shop-db-0", source: disks.FromLabels, missing: right, unread: true}},
		},
		{
			name: "no StatefulSet and every claim is forbidden",
			in: disks.Input{Rendered: render5(), Unreadable: map[types.NamespacedName]string{
				key("shop-db-data"): right, key("data-shop-db-0"): right,
			}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []move
			for _, m := range disks.Moves(tt.in) {
				assert.Equal(t, [4]string{"shop", "shop-db", "shop", "db"},
					[4]string{m.Namespace, m.StatefulSet, m.Instance, m.Component})
				volume := m.Volume
				if volume == "data" {
					volume = ""
				}
				got = append(got, move{volume: volume, today: m.Today, new: m.New, source: m.Source, missing: m.MissingRight,
					exists: m.NewExists, unread: m.NewUnread})
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestMovesReadsAnyNumberType covers a frontend whose decoder gives float64 or
// int, and objects that are no StatefulSet at all.
func TestMovesReadsAnyNumberType(t *testing.T) {
	for _, start := range []any{int64(2), float64(2), 2} {
		live := obj(t, catalog5Set)
		live.Object["spec"].(map[string]any)["ordinals"] = map[string]any{"start": start}
		moves := disks.Moves(disks.Input{
			Rendered:     []*unstructured.Unstructured{nil, obj(t, catalog4Set), obj(t, catalog4Claim)},
			StatefulSets: []*unstructured.Unstructured{nil, live},
			Claims:       []*unstructured.Unstructured{nil, claim(t, "data-shop-db-2")},
		})
		require.Len(t, moves, 1)
		assert.Equal(t, "data-shop-db-2", moves[0].Today)
	}
}

func TestClaimNames(t *testing.T) {
	names := func(rendered, live []*unstructured.Unstructured) []string {
		var out []string
		for _, n := range disks.ClaimNames(rendered, live) {
			out = append(out, n.String())
		}
		return out
	}
	render4 := []*unstructured.Unstructured{obj(t, catalog4Set), obj(t, catalog4Claim)}
	render5 := []*unstructured.Unstructured{obj(t, catalog5Set)}

	assert.Equal(t, []string{"shop/data-shop-db-0", "shop/shop-db-data"}, names(render5, nil))
	assert.Equal(t, []string{"shop/data-shop-db-0", "shop/shop-db-data"}, names(render4, nil))
	assert.Equal(t, []string{"shop/by-hand", "shop/data-shop-db-0"},
		names(render5, []*unstructured.Unstructured{obj(t, catalog4Set, podVolume("data", "by-hand"))}))
	assert.Equal(t, []string{"shop/shop-db-data"},
		names(render4, []*unstructured.Unstructured{obj(t, catalog4Set)}))
	// A live StatefulSet without the volume says nothing about its claim.
	assert.Equal(t, []string{"shop/data-shop-db-0", "shop/shop-db-data"},
		names(render5, []*unstructured.Unstructured{obj(t, catalog4Set, func(u *unstructured.Unstructured) {
			unstructured.RemoveNestedField(u.Object, "spec", "template", "spec", "volumes")
		})}))
	// A claim the module names and does not render is not read.
	assert.Empty(t, names([]*unstructured.Unstructured{obj(t, catalog4Set, podVolume("data", "by-hand"))}, nil))
}

func TestMessage(t *testing.T) {
	assert.Empty(t, disks.Message(nil))

	running := disks.Moves(disks.Input{
		Rendered:     []*unstructured.Unstructured{obj(t, catalog5Set)},
		StatefulSets: []*unstructured.Unstructured{obj(t, catalog4Set)},
		Claims:       []*unstructured.Unstructured{claim(t, "shop-db-data")},
	})
	assert.Equal(t, `refused: the new version would start on another disk than the one that holds the data. Nothing was changed.
app shop, volume data of StatefulSet shop/shop-db: the data is on claim shop-db-data (the StatefulSet in the cluster uses it), and the new version would start claim data-shop-db-0 empty.
To keep the data, move the disk to the new claim first: see the docs page "Move to catalog 5".
kubectl uses its own current context: check that it is this cluster before you run a command below.
Only when the data of a volume is not needed, stop the app and delete its old claim. The data goes with it. One line for each claim:
kubectl delete statefulset shop-db -n shop --ignore-not-found && kubectl delete pvc shop-db-data -n shop`, disks.Message(running))

	stopped := disks.Moves(disks.Input{
		Rendered: []*unstructured.Unstructured{obj(t, catalog5Set)},
		Claims:   []*unstructured.Unstructured{claim(t, "shop-db-data")},
	})
	msg := disks.Message(stopped)
	assert.NotContains(t, msg, "delete statefulset")
	assert.True(t, strings.HasSuffix(msg, "delete its old claim. The data goes with it. One line for each claim:\nkubectl delete pvc shop-db-data -n shop"), msg)

	unread := disks.Moves(disks.Input{
		Rendered:     []*unstructured.Unstructured{obj(t, catalog5Set)},
		StatefulSets: []*unstructured.Unstructured{obj(t, catalog4Set)},
		Unreadable:   map[types.NamespacedName]string{{Namespace: "shop", Name: "shop-db-data"}: "get persistentvolumeclaims in namespace shop"},
	})
	assert.Contains(t, disks.Message(unread), "the missing right: get persistentvolumeclaims in namespace shop.")

	two := append([]disks.Move{}, running[0], running[0])
	two[1].Volume, two[1].Today, two[1].New = "logs", "shop-db-logs", "logs-shop-db-0"
	msg = disks.Message(two)
	assert.Contains(t, msg, "volume logs of StatefulSet shop/shop-db")
	assert.True(t, strings.HasSuffix(msg,
		"\nkubectl delete statefulset shop-db -n shop --ignore-not-found && kubectl delete pvc shop-db-data -n shop"+
			"\nkubectl delete statefulset shop-db -n shop --ignore-not-found && kubectl delete pvc shop-db-logs -n shop"), msg)
}

// A new claim that exists is not called empty, and the message never says to
// delete it.
func TestMessage_NewClaimExists(t *testing.T) {
	msg := disks.Message(disks.Moves(disks.Input{
		Rendered:     []*unstructured.Unstructured{obj(t, catalog5Set)},
		StatefulSets: []*unstructured.Unstructured{obj(t, catalog4Set)},
		Claims:       []*unstructured.Unstructured{claim(t, "shop-db-data"), claim(t, "data-shop-db-0")},
	}))
	assert.Equal(t, `refused: the new version would start on another disk than the one that holds the data. Nothing was changed.
app shop, volume data of StatefulSet shop/shop-db: the app uses claim shop-db-data today, and the new version would use claim data-shop-db-0, another disk that exists already. Nobody checked what is on data-shop-db-0.
To keep the data, move the disk to the new claim first: see the docs page "Move to catalog 5". A new claim that exists already is in the way of that move: check what is on it first.
kubectl uses its own current context: check that it is this cluster before you run a command below.
Only when the data of a volume is not needed, stop the app and delete its old claim. The data goes with it. One line for each claim:
kubectl delete statefulset shop-db -n shop --ignore-not-found && kubectl delete pvc shop-db-data -n shop`, msg)
}

// With no live StatefulSet and both claims there, the message says which is
// which and gives the three ways out, the commands that delete last.
func TestMessage_TwoDisks(t *testing.T) {
	msg := disks.Message(disks.Moves(disks.Input{
		Rendered: []*unstructured.Unstructured{obj(t, catalog5Set)},
		Claims:   []*unstructured.Unstructured{claim(t, "shop-db-data"), claim(t, "data-shop-db-0")},
	}))
	assert.Equal(t, `refused: the new version would start on another disk than the one that holds the data. Nothing was changed.
app shop, volume data of StatefulSet shop/shop-db: two disks exist. By what OPM can see, claim shop-db-data holds the data (it carries the labels of this volume), and the new version would use claim data-shop-db-0. Nobody checked what is on data-shop-db-0.
To keep the data, move the disk to the new claim first: see the docs page "Move to catalog 5". A new claim that exists already is in the way of that move: check what is on it first.
kubectl uses its own current context: check that it is this cluster before you run a command below.
When you copied the data to the new claim yourself, take the label from the old disk. Nothing is deleted:
kubectl label pvc shop-db-data -n shop module-instance.opmodel.dev/name-
Only when the data of a volume is not needed, delete its old claim. The data goes with it. One line for each claim:
kubectl delete pvc shop-db-data -n shop`, msg)

	// A new claim of another instance is no copy of this app's data.
	msg = disks.Message(disks.Moves(disks.Input{
		Rendered: []*unstructured.Unstructured{obj(t, catalog5Set)},
		Claims: []*unstructured.Unstructured{
			claim(t, "shop-db-data"), claim(t, "data-shop-db-0", label("module-instance.opmodel.dev/name", "other")),
		},
	}))
	assert.Contains(t, msg, "can belong to another app")
	assert.NotContains(t, msg, "kubectl label")
}

// A claim that does not carry the instance label is named and gets no command.
func TestMessage_NoCommandForAClaimThatIsNotOurs(t *testing.T) {
	msg := disks.Message(disks.Moves(disks.Input{
		Rendered:     []*unstructured.Unstructured{obj(t, catalog5Set)},
		StatefulSets: []*unstructured.Unstructured{obj(t, catalog4Set, podVolume("data", "nas"))},
		Claims:       []*unstructured.Unstructured{claim(t, "nas", unlabel("module-instance.opmodel.dev/name"))},
	}))
	assert.Contains(t, msg, "OPM gives no command that deletes claim nas")
	assert.Contains(t, msg, "If you delete the StatefulSet and apply again, the data stays on claim nas and the app starts without it.")
	assert.NotContains(t, msg, "kubectl")

	// Unread, so nothing proves it is this instance's, and deleting the
	// StatefulSet is not offered either.
	msg = disks.Message(disks.Moves(disks.Input{
		Rendered:     []*unstructured.Unstructured{obj(t, catalog5Set)},
		StatefulSets: []*unstructured.Unstructured{obj(t, catalog4Set)},
		Unreadable:   map[types.NamespacedName]string{{Namespace: "shop", Name: "shop-db-data"}: "get"},
	}))
	assert.NotContains(t, msg, "kubectl")
	assert.NotContains(t, msg, "delete the StatefulSet")
}

// Every state of one volume: both directions, no StatefulSet or one of either
// form, and each claim absent, there or being deleted.
func TestMoves_EveryStateOfOneVolume(t *testing.T) {
	for _, to5 := range []bool{true, false} {
		for live := 0; live < 3; live++ {
			for old := 0; old < 3; old++ {
				for first := 0; first < 3; first++ {
					in := disks.Input{Rendered: []*unstructured.Unstructured{obj(t, catalog5Set)}}
					if !to5 {
						in.Rendered = []*unstructured.Unstructured{obj(t, catalog4Set), obj(t, catalog4Claim)}
					}
					if live > 0 {
						in.StatefulSets = []*unstructured.Unstructured{obj(t, []string{catalog4Set, catalog5Set}[live-1])}
					}
					for name, state := range map[string]int{"shop-db-data": old, "data-shop-db-0": first} {
						switch state {
						case 1:
							in.Claims = append(in.Claims, claim(t, name))
						case 2:
							in.Claims = append(in.Claims, claim(t, name, deleting))
						}
					}
					today := old
					if !to5 {
						today = first
					}
					usesOther := live == 1 && to5 || live == 2 && !to5
					want := today != 0 && (usesOther || live == 0)
					assert.Equal(t, want, len(disks.Moves(in)) == 1, "to5=%v live=%d old=%d first=%d", to5, live, old, first)
				}
			}
		}
	}
}

// TestMessage_NewClaimThatCouldNotBeRead covers a stopped app whose new claim
// the frontend may not read: the way out for copied data stands in it.
func TestMessage_NewClaimThatCouldNotBeRead(t *testing.T) {
	moves := disks.Moves(disks.Input{
		Rendered:   []*unstructured.Unstructured{obj(t, catalog5Set)},
		Claims:     []*unstructured.Unstructured{claim(t, "shop-db-data")},
		Unreadable: map[types.NamespacedName]string{{Namespace: "shop", Name: "data-shop-db-0"}: ""},
	})
	msg := disks.Message(moves)
	assert.Contains(t, msg, "which OPM could not check")
	assert.Contains(t, msg, "the missing right: get persistentvolumeclaims in namespace shop.")
	assert.Contains(t, msg, "kubectl label pvc shop-db-data -n shop module-instance.opmodel.dev/name-")
}
