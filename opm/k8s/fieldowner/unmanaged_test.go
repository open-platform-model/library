package fieldowner_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/open-platform-model/library/opm/k8s/fieldowner"
	"github.com/open-platform-model/library/opm/k8s/labels"
)

// The recorded objects of this file. opm-cli applied each, and then the writes
// followed that the name tells. In the one edited by hand, kubectl changed the
// count, the image, the memory limit, the variable A, the name of the port, the
// node selector and both annotations, added the variable B and a finalizer and
// removed the variable C. The program injector put the container proxy in front.
const (
	editedByHand      = "edited-by-hand"
	conflictOfKubectl = "conflict-of-kubectl"
	heldByAnother     = "held-by-another-program"
	customKind        = "custom-kind"
	emptyList         = "custom-kind-empty-list"
	secretEdited      = "secret-edited-by-hand"
	secretHeld        = "secret-held-by-another-program"

	count  = ".spec.replicas"
	inPod  = ".spec.template.spec"
	shop   = inPod + `.containers[name="shop"]`
	image  = shop + ".image"
	memory = shop + ".resources.limits.memory"
	port80 = shop + `.ports[containerPort=80,protocol="TCP"]`
)

// unmanaged reads a rendered object and the live one that an API server of
// Kubernetes 1.37 answered with, and what kubectl printed, if anything.
func unmanaged(t *testing.T, name string) (in fieldowner.Input, said string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "unmanaged", name+".json"))
	require.NoError(t, err)
	var doc struct {
		Live, Rendered json.RawMessage
		Said           string
	}
	require.NoError(t, json.Unmarshal(raw, &doc))
	live, rendered := &unstructured.Unstructured{}, &unstructured.Unstructured{}
	require.NoError(t, live.UnmarshalJSON(doc.Live))
	require.NoError(t, rendered.UnmarshalJSON(doc.Rendered))
	return fieldowner.Input{Live: live, Rendered: rendered, Managers: runtimes}, doc.Said
}

// annotate sets the annotation unmanaged-fields, one field in each line.
func annotate(obj *unstructured.Unstructured, lines ...string) {
	all := obj.GetAnnotations()
	if all == nil {
		all = map[string]string{}
	}
	all[labels.AnnotationUnmanagedFields] = strings.Join(lines, "\n") + "\n"
	obj.SetAnnotations(all)
}

// keep calls KeepUnmanaged and checks that it changes neither object.
func keep(t *testing.T, in fieldowner.Input) fieldowner.Unmanaged {
	t.Helper()
	live, rendered := in.Live.DeepCopy(), in.Rendered.DeepCopy()
	got := fieldowner.KeepUnmanaged(in)
	assert.Equal(t, live, in.Live, "the live object is not modified")
	assert.Equal(t, rendered, in.Rendered, "the rendered object is not modified")
	require.NotNil(t, got.Apply)
	return got
}

// unordered sorts each list in v, because the order of the entries in an apply
// is not specified.
func unordered(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, below := range v {
			out[k] = unordered(below)
		}
		return out
	case []any:
		out := make([]any, 0, len(v))
		for _, e := range v {
			out = append(out, unordered(e))
		}
		slices.SortFunc(out, func(a, b any) int { return strings.Compare(text(a), text(b)) })
		return out
	}
	return v
}

func text(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return string(raw)
}

func assertApplies(t *testing.T, want, got *unstructured.Unstructured) {
	t.Helper()
	assert.Equal(t, unordered(want.Object), unordered(got.Object), "the object to apply")
}

func set(t *testing.T, obj *unstructured.Unstructured, v any, path ...string) {
	t.Helper()
	require.NoError(t, unstructured.SetNestedField(obj.Object, v, path...))
}

func setLimit(t *testing.T, container map[string]any, name, quantity string) {
	t.Helper()
	require.NoError(t, unstructured.SetNestedField(container, quantity, "resources", "limits", name))
}

func variable(name, v string) map[string]any { return map[string]any{"name": name, "value": v} }

// shopOf changes the container shop, the first one of each render.
func shopOf(edit func(t *testing.T, shop map[string]any)) func(*testing.T, *unstructured.Unstructured) {
	return func(t *testing.T, obj *unstructured.Unstructured) {
		editContainer(t, obj, func(c map[string]any) { edit(t, c) })
	}
}

func namePort(name string) func(*testing.T, *unstructured.Unstructured) {
	return shopOf(func(_ *testing.T, c map[string]any) { c["ports"] = []any{port(name, 80)} })
}

// TestKeepUnmanaged names fields on the live object. want turns the render into
// the object to apply.
func TestKeepUnmanaged(t *testing.T) {
	newImage := shopOf(func(_ *testing.T, c map[string]any) { c["image"] = "shop:2" })
	noCount := func(_ *testing.T, obj *unstructured.Unstructured) {
		unstructured.RemoveNestedField(obj.Object, "spec", "replicas")
	}

	for _, tt := range []struct {
		name     string
		recorded string
		render   func(*testing.T, *unstructured.Unstructured) // a later version of the module
		lines    []string
		want     func(*testing.T, *unstructured.Unstructured)
		differs  []string
	}{
		{
			name: "three fields, beside a container of another program in front", recorded: editedByHand,
			lines: []string{count, image, memory},
			want: func(t *testing.T, obj *unstructured.Unstructured) {
				set(t, obj, int64(5), "spec", "replicas")
				editContainer(t, obj, func(c map[string]any) {
					c["image"] = "shop:hand"
					setLimit(t, c, "memory", "2Gi")
				})
			},
			differs: []string{count, image, memory},
		},
		{
			name: "a later version of the module", recorded: editedByHand, render: newImage,
			lines:   []string{image},
			want:    shopOf(func(_ *testing.T, c map[string]any) { c["image"] = "shop:hand" }),
			differs: []string{image},
		},
		{
			name: "a variable that the module does not have", recorded: editedByHand,
			lines: []string{shop + `.env[name="B"]`},
			want: shopOf(func(_ *testing.T, c map[string]any) {
				c["env"] = append(c["env"].([]any), variable("B", "hand"))
			}),
			differs: []string{shop + `.env[name="B"]`},
		},
		{
			name: "a variable that was removed by hand", recorded: editedByHand,
			lines:   []string{shop + `.env[name="C"]`},
			want:    shopOf(func(_ *testing.T, c map[string]any) { c["env"] = []any{variable("A", "module")} }),
			differs: []string{shop + `.env[name="C"]`},
		},
		{
			name: "all variables", recorded: editedByHand,
			lines:   []string{shop + ".env"},
			want:    shopOf(func(_ *testing.T, c map[string]any) { c["env"] = []any{variable("A", "hand"), variable("B", "hand")} }),
			differs: []string{shop + ".env"},
		},
		{
			name: "an entry in a list of plain values", recorded: editedByHand,
			lines: []string{`.metadata.finalizers[="example.com/hand"]`},
			want: func(_ *testing.T, obj *unstructured.Unstructured) {
				obj.SetFinalizers([]string{"example.com/module", "example.com/hand"})
			},
			differs: []string{`.metadata.finalizers[="example.com/hand"]`},
		},
		{
			name: "a key with dots and slashes, beside a shorter key that begins it", recorded: editedByHand,
			lines: []string{".metadata.annotations.example.com/a.b"},
			want: func(t *testing.T, obj *unstructured.Unstructured) {
				set(t, obj, "hand", "metadata", "annotations", "example.com/a.b")
			},
			differs: []string{".metadata.annotations.example.com/a.b"},
		},
		{
			name: "one key of a map that Kubernetes owns as a whole", recorded: editedByHand,
			lines: []string{inPod + ".nodeSelector.disk"},
			want: func(t *testing.T, obj *unstructured.Unstructured) {
				set(t, obj, "hdd", "spec", "template", "spec", "nodeSelector", "disk")
			},
			differs: []string{inPod + ".nodeSelector.disk"},
		},

		// The mark opmodel.dev/adopt was set by hand.
		{
			name: "a mark of OPM", recorded: editedByHand,
			lines:   []string{".metadata.annotations.opmodel.dev/adopt"},
			differs: []string{".metadata.annotations.opmodel.dev/adopt"},
		},
		{
			name: "all annotations, with a mark of OPM among them", recorded: editedByHand,
			lines: []string{".metadata.annotations"},
			want: func(_ *testing.T, obj *unstructured.Unstructured) {
				obj.SetAnnotations(map[string]string{"example.com/a": "hand", "example.com/a.b": "hand"})
			},
			differs: []string{".metadata.annotations"},
		},

		// What another program holds is left out.
		{
			name: "fields that another program applied", recorded: heldByAnother,
			lines: []string{count, image, memory},
			want: func(t *testing.T, obj *unstructured.Unstructured) {
				noCount(t, obj)
				editContainer(t, obj, func(c map[string]any) {
					delete(c, "image")
					c["resources"] = map[string]any{"limits": map[string]any{"cpu": "1000m"}}
				})
			},
			differs: []string{count, image, memory},
		},
		{
			name: "a block of which another program applied a part", recorded: heldByAnother,
			lines: []string{shop + ".resources"},
			want: shopOf(func(_ *testing.T, c map[string]any) {
				c["resources"] = map[string]any{"limits": map[string]any{"cpu": "1"}}
			}),
			differs: []string{shop + ".resources"},
		},
		{
			name: "a count that kubectl and another program hold, an image that OPM and another program hold", recorded: "held-by-two", render: newImage,
			lines: []string{count, image},
			want: func(t *testing.T, obj *unstructured.Unstructured) {
				noCount(t, obj)
				editContainer(t, obj, func(c map[string]any) { delete(c, "image") })
			},
			differs: []string{count, image},
		},
		{
			name: "what was there before server-side apply is no other program", recorded: "before-server-side-apply", render: newImage,
			lines:   []string{image},
			want:    shopOf(func(_ *testing.T, c map[string]any) { c["image"] = "shop:1" }),
			differs: []string{image},
		},
		{
			name: "another program applied the field at another API version", recorded: "applied-at-another-version",
			lines:   []string{".spec.minReplicas"},
			want:    func(t *testing.T, obj *unstructured.Unstructured) { set(t, obj, int64(4), "spec", "minReplicas") },
			differs: []string{".spec.minReplicas"},
		},

		// A list key with a default, which the render leaves out.
		{
			name: "an entry of a custom kind, its keys in another order", recorded: customKind,
			lines: []string{`.spec.parts[zone="main",name="x"].size`},
			want: func(t *testing.T, obj *unstructured.Unstructured) {
				set(t, obj, []any{map[string]any{"name": "x", "size": int64(5)}}, "spec", "parts")
			},
			differs: []string{`.spec.parts[name="x",zone="main"].size`},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in, _ := unmanaged(t, tt.recorded)
			if tt.render != nil {
				tt.render(t, in.Rendered)
			}
			annotate(in.Live, tt.lines...)
			want := in.Rendered.DeepCopy()
			if tt.want != nil {
				tt.want(t, want)
			}
			got := keep(t, in)
			assertApplies(t, want, got.Apply)
			assert.ElementsMatch(t, tt.differs, got.Differs)
			assert.Empty(t, got.NotFound)
		})
	}

	t.Run("a field that OPM alone holds", func(t *testing.T) {
		live := served(t, "deployment-applied")
		rendered := without(live)
		set(t, rendered, int64(3), "spec", "replicas")
		annotate(live, count)
		got := keep(t, fieldowner.Input{Live: live, Rendered: rendered, Managers: runtimes})
		want := rendered.DeepCopy()
		set(t, want, int64(5), "spec", "replicas")
		assertApplies(t, want, got.Apply)
		assert.Equal(t, []string{count}, got.Differs)
	})

	// Recorded one after the other: the program applied the count that OPM
	// held, and then OPM applied the object without it.
	for _, recorded := range []string{"taken-over", "taken-over-applied-once"} {
		t.Run("another program took the count over later, "+recorded, func(t *testing.T) {
			in, _ := unmanaged(t, recorded)
			set(t, in.Rendered, int64(4), "spec", "replicas")
			annotate(in.Live, count)
			got := keep(t, in)
			want := in.Rendered.DeepCopy()
			noCount(t, want)
			assertApplies(t, want, got.Apply)
			assert.Equal(t, []string{count}, got.Differs)
		})
	}

	t.Run("one key of a map that another program holds as a whole does not vanish", func(t *testing.T) {
		in, _ := unmanaged(t, heldByAnother)
		annotate(in.Live, inPod+".nodeSelector.disk")
		got := keep(t, in)
		// Sent without the key, the map of the other program would lose it.
		selector, sent, err := unstructured.NestedStringMap(got.Apply.Object, "spec", "template", "spec", "nodeSelector")
		require.NoError(t, err)
		require.True(t, sent)
		assert.Equal(t, map[string]string{"disk": "hdd", "zone": "a"}, selector)
		assert.Equal(t, []string{inPod + ".nodeSelector.disk"}, got.Differs)
	})

	t.Run("an annotation that was removed by hand", func(t *testing.T) {
		in, _ := unmanaged(t, editedByHand)
		unstructured.RemoveNestedField(in.Live.Object, "metadata", "annotations", "example.com/a")
		annotate(in.Live, ".metadata.annotations.example.com/a")
		got := keep(t, in)
		want := in.Rendered.DeepCopy()
		unstructured.RemoveNestedField(want.Object, "metadata", "annotations", "example.com/a")
		assertApplies(t, want, got.Apply)
		assert.Empty(t, got.NotFound)
	})

	t.Run("a container that the live object does not have yet", func(t *testing.T) {
		in, _ := unmanaged(t, editedByHand)
		setContainers(t, in.Rendered, append(containersOf(t, in.Rendered), map[string]any{"name": "side", "image": "side:1"}))
		annotate(in.Live, inPod+`.containers[name="side"].image`, count)
		got := keep(t, in)
		want := in.Rendered.DeepCopy()
		set(t, want, int64(5), "spec", "replicas")
		assertApplies(t, want, got.Apply)
		assert.Empty(t, got.NotFound)
	})
}

func TestKeepUnmanagedEmptyList(t *testing.T) {
	absent := func(in fieldowner.Input) { unstructured.RemoveNestedField(in.Live.Object, "spec", "parts") }
	// The render states both keys: nothing in the live object would say which
	// zone an entry without one has.
	stated := func(in fieldowner.Input) {
		in.Rendered.Object["spec"].(map[string]any)["parts"].([]any)[0].(map[string]any)["zone"] = "main"
	}
	for _, tt := range []struct {
		name  string
		alter func(fieldowner.Input)
		line  string
	}{
		{"the list is empty", nil, ".spec.parts"},
		{"the list is absent", absent, ".spec.parts"},
		{"an entry of the empty list", stated, `.spec.parts[name="x",zone="main"]`},
		{"an entry of the absent list", func(in fieldowner.Input) { absent(in); stated(in) }, `.spec.parts[name="x",zone="main"]`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in, _ := unmanaged(t, emptyList)
			if tt.alter != nil {
				tt.alter(in)
			}
			annotate(in.Live, tt.line)
			got := keep(t, in)
			parts, _, err := unstructured.NestedSlice(got.Apply.Object, "spec", "parts")
			require.NoError(t, err)
			assert.Empty(t, parts)
			assert.Empty(t, got.NotFound)
		})
	}
}

// TestKeepUnmanagedKeyNotKnown holds that an entry without one of its keys is
// not guessed at when no field set says what the API server fills in.
func TestKeepUnmanagedKeyNotKnown(t *testing.T) {
	line := `.spec.parts[name="x",zone="main"]`
	in, _ := unmanaged(t, emptyList)
	annotate(in.Live, line)
	got := keep(t, in)
	assertApplies(t, in.Rendered, got.Apply)
	assert.Equal(t, []string{line}, got.NotFound)
}

func TestKeepUnmanagedOwnershipNotKnown(t *testing.T) {
	for _, tt := range []struct {
		name  string
		alter func([]metav1.ManagedFieldsEntry) []metav1.ManagedFieldsEntry
	}{
		{"no managed fields", func([]metav1.ManagedFieldsEntry) []metav1.ManagedFieldsEntry { return nil }},
		{"managed fields of another form", func(all []metav1.ManagedFieldsEntry) []metav1.ManagedFieldsEntry {
			all[len(all)-1].FieldsType = "FieldsV9"
			return all
		}},
		{"an entry without fields", func(all []metav1.ManagedFieldsEntry) []metav1.ManagedFieldsEntry {
			all[len(all)-1].FieldsV1 = nil
			return all
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// Could it be read, the count and the image would be left out.
			in, _ := unmanaged(t, heldByAnother)
			in.Live.SetManagedFields(tt.alter(in.Live.GetManagedFields()))
			annotate(in.Live, count, image, port80+".name")
			got := keep(t, in)
			want := in.Rendered.DeepCopy()
			set(t, want, int64(5), "spec", "replicas")
			editContainer(t, want, func(c map[string]any) { c["image"] = "shop:rival" })
			assertApplies(t, want, got.Apply)
			assert.ElementsMatch(t, []string{count, image}, got.Differs)
			assert.Empty(t, got.NotFound)
		})
	}
}

// TestKeepUnmanagedAnnotation covers which annotation counts.
func TestKeepUnmanagedAnnotation(t *testing.T) {
	t.Run("the one that kubectl set on the live object", func(t *testing.T) {
		in, _ := unmanaged(t, editedByHand)
		got := keep(t, in)
		assert.ElementsMatch(t, []string{count, image, memory}, got.Differs)
		assert.NotContains(t, got.Apply.GetAnnotations(), labels.AnnotationUnmanagedFields, "OPM writes no annotation that the module does not set")
	})

	t.Run("the one of the module, when both are there", func(t *testing.T) {
		in, _ := unmanaged(t, editedByHand)
		annotate(in.Live, count)
		annotate(in.Rendered, image)
		got := keep(t, in)
		want := in.Rendered.DeepCopy()
		editContainer(t, want, func(c map[string]any) { c["image"] = "shop:hand" })
		assertApplies(t, want, got.Apply)
		assert.Equal(t, []string{image}, got.Differs)
	})

	for _, tt := range []struct {
		name  string
		alter func(in *fieldowner.Input)
	}{
		{"an empty one of the module, when both are there", func(in *fieldowner.Input) {
			in.Rendered.SetAnnotations(map[string]string{labels.AnnotationUnmanagedFields: ""})
		}},
		{"none is there", func(in *fieldowner.Input) { in.Live.SetAnnotations(nil) }},
		{"an empty one on the live object", func(in *fieldowner.Input) { annotate(in.Live, "", "") }},
		{"the object does not exist yet", func(in *fieldowner.Input) {
			in.Live = nil
			annotate(in.Rendered, count, ".spec.replcas")
		}},
		{"the object is being deleted", func(in *fieldowner.Input) {
			now := metav1.Now()
			in.Live.SetDeletionTimestamp(&now)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in, _ := unmanaged(t, editedByHand)
			tt.alter(&in)
			got := keep(t, in)
			assert.Same(t, in.Rendered, got.Apply, "the rendered object itself")
			assert.Empty(t, got.Differs)
			assert.Empty(t, got.NotFound)
		})
	}
}

// TestKeepUnmanagedCopiedFromKubectl uses the message of kubectl apply
// --server-side as it was printed. kubectl then applied with
// --force-conflicts.
func TestKeepUnmanagedCopiedFromKubectl(t *testing.T) {
	_, said := unmanaged(t, conflictOfKubectl)
	var printed, fields []string
	for line := range strings.Lines(said) {
		if field, ok := strings.CutPrefix(line, "- "); ok {
			printed = append(printed, strings.TrimSuffix(line, "\n"))
			fields = append(fields, strings.TrimSuffix(field, "\n"))
		}
	}
	require.Len(t, printed, 7)

	for name, lines := range map[string][]string{"with the dash": printed, "without the dash": fields} {
		t.Run(name, func(t *testing.T) {
			in, _ := unmanaged(t, conflictOfKubectl)
			annotate(in.Live, lines...)
			got := keep(t, in)
			want := in.Rendered.DeepCopy()
			set(t, want, int64(5), "spec", "replicas")
			set(t, want, "hand", "metadata", "annotations", "example.com/a.b")
			editContainer(t, want, func(c map[string]any) {
				c["image"] = "shop:hand"
				c["env"] = []any{variable("A", "hand"), variable("C", "module")}
				c["ports"] = []any{port("web", 80)}
				setLimit(t, c, "cpu", "1")
				setLimit(t, c, "memory", "1Gi")
			})
			assertApplies(t, want, got.Apply)
			// The limits have the quantities of the module, written in another way.
			assert.ElementsMatch(t, slices.DeleteFunc(slices.Clone(fields), func(f string) bool {
				return strings.Contains(f, ".resources.")
			}), got.Differs)
			assert.Empty(t, got.NotFound)
		})
	}
}

func TestKeepUnmanagedForms(t *testing.T) {
	for _, line := range []string{
		port80 + ".name",
		"- " + port80 + ".name",
		strings.TrimPrefix(port80, ".") + ".name",
		shop + `.ports[protocol="TCP",containerPort=80].name`,
		shop + `.ports[containerPort=80].name`,
	} {
		t.Run(line, func(t *testing.T) {
			in, _ := unmanaged(t, editedByHand)
			annotate(in.Live, line)
			got := keep(t, in)
			want := in.Rendered.DeepCopy()
			namePort("web")(t, want)
			assertApplies(t, want, got.Apply)
			assert.Equal(t, []string{port80 + ".name"}, got.Differs)
			assert.Empty(t, got.NotFound)
		})
	}
}

func TestKeepUnmanagedNotFound(t *testing.T) {
	// Each stands beside a line that names the count, which still counts.
	for _, line := range []string{
		".spec.replcas",
		"- .spec.replcas",
		inPod + `.containers[name="web"].image`,
		shop + `.env[name="Z"].value`,
		".metadata.annotations.example.com/z",
		inPod + ".containers[0].image",
		inPod + ".containers[shop].image",
		inPod + `.containers[name="shop"`,
		"/spec/replicas",
		"the count",
		".status",
		".status.replicas",
		".metadata.resourceVersion",
		".metadata.uid",
		".metadata.managedFields",
	} {
		t.Run(line, func(t *testing.T) {
			in, _ := unmanaged(t, editedByHand)
			annotate(in.Live, line, count)
			got := keep(t, in)
			assert.Equal(t, []string{line}, got.NotFound)
			assert.Equal(t, []string{count}, got.Differs)
			want := in.Rendered.DeepCopy()
			set(t, want, int64(5), "spec", "replicas")
			assertApplies(t, want, got.Apply)
		})
	}

	t.Run("a key that two entries have", func(t *testing.T) {
		in, _ := unmanaged(t, heldByAnother)
		for _, obj := range []*unstructured.Unstructured{in.Live, in.Rendered} {
			setPorts(t, obj, 0, map[string]any{"name": "http", "containerPort": int64(80), "protocol": "TCP"},
				map[string]any{"name": "http3", "containerPort": int64(80), "protocol": "UDP"})
		}
		line := shop + ".ports[containerPort=80].name"
		annotate(in.Live, line)
		got := keep(t, in)
		assertApplies(t, in.Rendered, got.Apply)
		assert.Equal(t, []string{line}, got.NotFound)
		assert.Empty(t, got.Differs)
	})

	t.Run("dots that can be read in two ways", func(t *testing.T) {
		in, _ := unmanaged(t, customKind)
		annotate(in.Live, ".spec.settings.a.b", ".spec.settings.c.d")
		got := keep(t, in)
		want := in.Rendered.DeepCopy()
		set(t, want, "hand", "spec", "settings", "c.d")
		assertApplies(t, want, got.Apply)
		assert.Equal(t, []string{".spec.settings.a.b"}, got.NotFound)
		assert.Equal(t, []string{".spec.settings.c.d"}, got.Differs)
	})

	t.Run("the live object has another API version", func(t *testing.T) {
		in, _ := unmanaged(t, "read-at-another-version")
		annotate(in.Live, ".spec.minReplicas", ".spec.maxReplicas")
		got := keep(t, in)
		assertApplies(t, in.Rendered, got.Apply)
		assert.ElementsMatch(t, []string{".spec.minReplicas", ".spec.maxReplicas"}, got.NotFound)
		assert.Empty(t, got.Differs)
	})
}

// TestKeepUnmanagedDiffers covers what is no difference. Each line stands
// beside one that names the count, which differs.
func TestKeepUnmanagedDiffers(t *testing.T) {
	for _, tt := range []struct {
		name  string
		lines []string
	}{
		{"a field with the value of the module", []string{shop + `.env[name="A"].value`}},
		{"a port whose protocol Kubernetes filled in", []string{port80}},
		{"a block that Kubernetes filled in", []string{".spec.strategy"}},
		{"a quantity written in another way", []string{shop + ".resources.limits.cpu"}},
		{"the same field in two forms", []string{"spec.replicas", count}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			in, _ := unmanaged(t, heldByAnother)
			annotate(in.Live, append(tt.lines, count)...)
			got := keep(t, in)
			assert.Equal(t, []string{count}, got.Differs)
			assert.Empty(t, got.NotFound)
		})
	}

	t.Run("a block with quantities written in another way", func(t *testing.T) {
		in, _ := unmanaged(t, conflictOfKubectl)
		annotate(in.Live, shop+".resources", count)
		assert.Equal(t, []string{count}, keep(t, in).Differs)
	})

	t.Run("a render decoded with float64 numbers", func(t *testing.T) {
		in, _ := unmanaged(t, heldByAnother)
		set(t, in.Rendered, float64(5), "spec", "replicas")
		annotate(in.Live, count, image)
		assert.Equal(t, []string{image}, keep(t, in).Differs)
	})
}

// The render has both keys under stringData.
func TestKeepUnmanagedSecret(t *testing.T) {
	fieldsOf := func(obj *unstructured.Unstructured) (data, stringData map[string]string) {
		data, _, err := unstructured.NestedStringMap(obj.Object, "data")
		require.NoError(t, err)
		stringData, _, err = unstructured.NestedStringMap(obj.Object, "stringData")
		require.NoError(t, err)
		return data, stringData
	}

	for _, line := range []string{".data.password", ".stringData.password"} {
		t.Run("edited by hand, "+line, func(t *testing.T) {
			in, _ := unmanaged(t, secretEdited)
			annotate(in.Live, line)
			got := keep(t, in)
			data, stringData := fieldsOf(got.Apply)
			assert.Equal(t, map[string]string{"password": "aGFuZA=="}, data)
			assert.Equal(t, map[string]string{"user": "module"}, stringData)
			assert.Equal(t, []string{".data.password"}, got.Differs, "the stored key, and no value")
			assert.Empty(t, got.NotFound)
		})

		t.Run("applied by another program, "+line, func(t *testing.T) {
			in, _ := unmanaged(t, secretHeld)
			annotate(in.Live, line)
			got := keep(t, in)
			data, stringData := fieldsOf(got.Apply)
			assert.NotContains(t, data, "password")
			assert.Equal(t, map[string]string{"user": "module"}, stringData)
		})
	}

	t.Run("a key with the value of the module", func(t *testing.T) {
		in, _ := unmanaged(t, secretEdited)
		annotate(in.Live, ".data.user", ".data.password")
		assert.Equal(t, []string{".data.password"}, keep(t, in).Differs)
	})

	t.Run("a key that the module dropped is not removed", func(t *testing.T) {
		in, _ := unmanaged(t, secretEdited)
		unstructured.RemoveNestedField(in.Rendered.Object, "stringData", "user")
		require.Equal(t, []string{"user"}, fieldowner.RemovedSecretKeys(in), "without the annotation")
		annotate(in.Live, ".data.user")
		in.Rendered = keep(t, in).Apply
		assert.Empty(t, fieldowner.RemovedSecretKeys(in))
	})
}
