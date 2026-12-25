package disks

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"

	"github.com/open-platform-model/library/opm/k8s/labels"
)

// Source says why a claim is taken to hold the data of a volume today.
type Source string

// The sources of the claim that holds the data.
const (
	// FromStatefulSet: the live StatefulSet uses the claim.
	FromStatefulSet Source = "live-statefulset"
	// FromClaimTemplateName: no StatefulSet is live, and the claim has the
	// name a claim template gives the claim of the first copy.
	FromClaimTemplateName Source = "claim-template-name"
	// FromLabels: no StatefulSet is live, and the claim carries the instance,
	// component and volume labels of the volume.
	FromLabels Source = "claim-labels"
	// FromCatalog4Name: no StatefulSet is live, the claim has no volume label,
	// and it has the name catalog 4 gives the claim of the volume.
	FromCatalog4Name Source = "catalog-4-name"
)

// Move is one volume whose new version would mount another claim than the one
// that holds its data.
type Move struct {
	// Namespace and StatefulSet name the rendered StatefulSet.
	Namespace, StatefulSet string
	// Instance and Component are the module instance and the component of the
	// StatefulSet, as its labels say.
	Instance, Component string
	// Volume is the volume name in the new version.
	Volume string
	// Today is the claim that holds the data.
	Today string
	// New is the claim the new version would mount for its first copy. It
	// would start empty unless NewExists or NewUnread is set.
	New string
	// NewExists is set when New is a claim that exists beside the one the
	// running StatefulSet uses. Nothing says what is on it.
	NewExists bool
	// NewUnread is set when New could not be read, so whether it exists is not
	// known.
	NewUnread bool
	// Source says why Today is taken to hold the data.
	Source Source
	// MissingRight is set when Today or New could not be read: the right the
	// frontend lacks, as [Input.Unreadable] gave it. The move then rests on
	// the live StatefulSet alone.
	MissingRight string
}

// Input is what [Moves] judges. The fields are read and never changed.
type Input struct {
	// Rendered are the objects of the new version, each namespaced one with
	// its namespace, as it is applied: live objects are matched by namespace
	// and name, so an object without one matches nothing and is not refused.
	Rendered []*unstructured.Unstructured
	// StatefulSets are the live StatefulSets the frontend found for the
	// rendered ones, matched by namespace and name.
	StatefulSets []*unstructured.Unstructured
	// Claims are the live PersistentVolumeClaims the frontend read: those of
	// the instance and those [ClaimNames] lists that exist.
	Claims []*unstructured.Unstructured
	// Unreadable holds the claims the API server forbade the frontend to
	// read, each with the right that is missing, such as "get
	// persistentvolumeclaims in namespace shop". A claim that is neither here
	// nor in Claims does not exist.
	Unreadable map[types.NamespacedName]string
}

// Moves returns the volumes of the render whose data the new version would
// leave behind, ordered by namespace, StatefulSet and volume. An empty result
// means the apply may go on.
//
// For each rendered StatefulSet and each volume of it that gets its disk from
// a claim, it compares the claim the first copy would mount with the claim
// that holds the data today. So it judges a change from a named claim to a
// claim template and the change back alike.
//
// With a live StatefulSet, there is a move when the claim it uses exists and
// the new version would mount another one, also when that other claim exists:
// the running StatefulSet shows where the data is, and another claim can be
// an empty or old disk that an earlier apply left. With no live StatefulSet,
// there is a move only when the claim of today exists and the new claim does
// not, because an old disk and a copy of it can both be there on purpose.
//
// The claim of today is the one the live StatefulSet uses for the volume.
// With no live StatefulSet it is, in this order, a claim with the name a
// claim template gives the first copy, a claim with the catalog 4 name and no
// volume label, or a claim of the same instance, component and volume. The
// claim of another copy of a claim template never counts.
//
// There is no move for a volume the live StatefulSet does not have, for the
// claim the StatefulSet uses already, or for a claim the new version names
// and does not render, which the module author manages by hand. A new claim
// that is being deleted does not exist. When a claim could not be read, there
// is a move only when the live StatefulSet shows the change of claim.
func Moves(in Input) []Move {
	claims := map[types.NamespacedName]*unstructured.Unstructured{}
	for _, c := range in.Claims {
		if c != nil {
			claims[nameOf(c)] = c
		}
	}
	var moves []Move
	for _, w := range workloads(in.Rendered, in.StatefulSets) {
		for _, v := range w.volumes {
			if m, ok := w.move(v, claims, in.Unreadable); ok {
				moves = append(moves, m)
			}
		}
	}
	slices.SortFunc(moves, func(a, b Move) int {
		return cmp.Or(
			cmp.Compare(a.Namespace, b.Namespace),
			cmp.Compare(a.StatefulSet, b.StatefulSet),
			cmp.Compare(a.Volume, b.Volume),
		)
	})
	return moves
}

// ClaimNames lists the claims a frontend reads by name before [Moves], in
// order and without duplicates: for each volume of a rendered StatefulSet
// that gets its disk from a claim, the claim the new version would mount and
// the claim that could hold the data today. statefulSets are the live ones,
// as in [Input.StatefulSets].
func ClaimNames(rendered, statefulSets []*unstructured.Unstructured) []types.NamespacedName {
	seen := map[types.NamespacedName]bool{}
	for _, w := range workloads(rendered, statefulSets) {
		add := func(name string) {
			if name != "" {
				seen[types.NamespacedName{Namespace: w.namespace, Name: name}] = true
			}
		}
		for _, v := range w.volumes {
			add(v.claim)
			if w.live != nil {
				add(w.liveClaim(v.name))
				continue
			}
			add(templateClaim(v.name, w.name, w.start))
			add(w.catalog4Name(v.name))
		}
	}
	return slices.SortedFunc(maps.Keys(seen), func(a, b types.NamespacedName) int {
		return cmp.Or(cmp.Compare(a.Namespace, b.Namespace), cmp.Compare(a.Name, b.Name))
	})
}

// volume is one volume of the new version that gets its disk from a claim.
type volume struct {
	name string
	// claim is the claim the first copy would mount.
	claim string
}

// workload is one rendered StatefulSet with its live state.
type workload struct {
	namespace, name, instance, component string
	// start is the ordinal of the first copy.
	start   int64
	volumes []volume
	live    *unstructured.Unstructured
}

// workloads reads the rendered StatefulSets. A volume that mounts a claim the
// render does not bring is left out: the module author manages that claim.
func workloads(rendered, statefulSets []*unstructured.Unstructured) []workload {
	brought := map[types.NamespacedName]bool{}
	for _, o := range rendered {
		if o != nil && o.GroupVersionKind().Group == "" && o.GetKind() == "PersistentVolumeClaim" {
			brought[nameOf(o)] = true
		}
	}
	live := map[types.NamespacedName]*unstructured.Unstructured{}
	for _, s := range statefulSets {
		if s != nil {
			live[nameOf(s)] = s
		}
	}
	var out []workload
	for _, o := range rendered {
		if o == nil || o.GroupVersionKind().Group != "apps" || o.GetKind() != "StatefulSet" {
			continue
		}
		l := o.GetLabels()
		w := workload{
			namespace: o.GetNamespace(),
			name:      o.GetName(),
			instance:  l[labels.ModuleInstanceName],
			component: cmp.Or(l[labels.Name], l[labels.ComponentName]),
			start:     startOrdinal(o),
			live:      live[nameOf(o)],
		}
		templated := map[string]bool{}
		for _, name := range claimTemplates(o) {
			templated[name] = true
			w.volumes = append(w.volumes, volume{name: name, claim: templateClaim(name, w.name, w.start)})
		}
		for name, claim := range namedClaims(o) {
			// A claim template takes the place of a pod volume of its name.
			if !templated[name] && brought[types.NamespacedName{Namespace: w.namespace, Name: claim}] {
				w.volumes = append(w.volumes, volume{name: name, claim: claim})
			}
		}
		slices.SortFunc(w.volumes, func(a, b volume) int { return cmp.Compare(a.name, b.name) })
		out = append(out, w)
	}
	return out
}

// move judges one volume.
func (w workload) move(v volume, claims map[types.NamespacedName]*unstructured.Unstructured, unreadable map[types.NamespacedName]string) (Move, bool) {
	newName := types.NamespacedName{Namespace: w.namespace, Name: v.claim}
	// A claim that is being deleted comes back empty.
	newExists := claims[newName] != nil && claims[newName].GetDeletionTimestamp() == nil
	newRight, newForbidden := unreadable[newName]
	m := Move{
		Namespace: w.namespace, StatefulSet: w.name,
		Instance: w.instance, Component: w.component,
		Volume: v.name, New: v.claim,
	}
	if w.live == nil {
		// Without the StatefulSet, nothing shows a change of disk when the
		// new claim exists or could not be read.
		if newExists || newForbidden {
			return Move{}, false
		}
		m.Today, m.Source = w.leftClaim(v, claims)
		return m, m.Today != ""
	}
	m.Today, m.Source = w.liveClaim(v.name), FromStatefulSet
	if m.Today == "" || m.Today == v.claim {
		return Move{}, false
	}
	today := types.NamespacedName{Namespace: w.namespace, Name: m.Today}
	todayRight, todayForbidden := unreadable[today]
	if claims[today] == nil && !todayForbidden {
		return Move{}, false
	}
	m.NewExists = newExists
	m.NewUnread = !newExists && newForbidden
	if m.NewUnread || claims[today] == nil {
		m.MissingRight = cmp.Or(newRight, todayRight, "get persistentvolumeclaims in namespace "+w.namespace)
	}
	return m, true
}

// liveClaim is the claim the live StatefulSet uses for a volume of the new
// version, "" when it uses none. Catalog 4 can name a pod volume other than
// its claim, so a mounted claim with the catalog 4 name of the volume counts
// too.
func (w workload) liveClaim(name string) string {
	if slices.Contains(claimTemplates(w.live), name) {
		return templateClaim(name, w.live.GetName(), startOrdinal(w.live))
	}
	mounted := namedClaims(w.live)
	if claim := mounted[name]; claim != "" {
		return claim
	}
	old := w.catalog4Name(name)
	for _, claim := range mounted {
		if old != "" && claim == old {
			return claim
		}
	}
	return ""
}

// leftClaim is the claim that holds the data of a volume when no StatefulSet
// is live, among the claims that exist.
func (w workload) leftClaim(v volume, claims map[types.NamespacedName]*unstructured.Unstructured) (string, Source) {
	// ours reports whether the claim can be this instance's: a claim made by
	// hand may carry no instance label.
	ours := func(name string) (map[string]string, bool) {
		c := claims[types.NamespacedName{Namespace: w.namespace, Name: name}]
		if c == nil || name == v.claim {
			return nil, false
		}
		l := c.GetLabels()
		owner := l[labels.ModuleInstanceName]
		return l, owner == "" || owner == w.instance
	}
	first := templateClaim(v.name, w.name, w.start)
	if _, ok := ours(first); ok {
		return first, FromClaimTemplateName
	}
	old := w.catalog4Name(v.name)
	if old != "" {
		if l, ok := ours(old); ok && l[labels.VolumeName] == "" {
			return old, FromCatalog4Name
		}
	}
	if w.instance == "" || w.component == "" {
		return "", ""
	}
	// The claims of the other copies of a claim template hold their own data.
	otherCopy := regexp.MustCompile("^" + regexp.QuoteMeta(v.name+"-"+w.name+"-") + "[0-9]+$")
	found := ""
	for key, c := range claims {
		l := c.GetLabels()
		if key.Namespace != w.namespace || key.Name == v.claim || otherCopy.MatchString(key.Name) ||
			l[labels.ModuleInstanceName] != w.instance || l[labels.Name] != w.component || l[labels.VolumeName] != v.name {
			continue
		}
		// The catalog 4 claim first, else the first name.
		if key.Name == old {
			return old, FromLabels
		}
		if found == "" || key.Name < found {
			found = key.Name
		}
	}
	if found == "" {
		return "", ""
	}
	return found, FromLabels
}

// catalog4Name is the name catalog 4 gives the claim of a volume, "" when the
// labels of the StatefulSet do not say the instance and the component.
func (w workload) catalog4Name(name string) string {
	if w.instance == "" || w.component == "" {
		return ""
	}
	return w.instance + "-" + w.component + "-" + name
}

func templateClaim(name, statefulSet string, ordinal int64) string {
	return name + "-" + statefulSet + "-" + strconv.FormatInt(ordinal, 10)
}

func nameOf(o *unstructured.Unstructured) types.NamespacedName {
	return types.NamespacedName{Namespace: o.GetNamespace(), Name: o.GetName()}
}

// startOrdinal is the ordinal of the first copy of a StatefulSet. A frontend
// may hold the number as an int64 or as a float64.
func startOrdinal(o *unstructured.Unstructured) int64 {
	v, _, _ := unstructured.NestedFieldNoCopy(o.Object, "spec", "ordinals", "start")
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case float64:
		return int64(n)
	}
	return 0
}

// claimTemplates lists the names of the claim templates of a StatefulSet.
func claimTemplates(o *unstructured.Unstructured) []string {
	var out []string
	for _, t := range entries(o, "spec", "volumeClaimTemplates") {
		if name, _, _ := unstructured.NestedString(t, "metadata", "name"); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// namedClaims maps each pod volume of a StatefulSet that mounts a claim by
// name to that claim.
func namedClaims(o *unstructured.Unstructured) map[string]string {
	out := map[string]string{}
	for _, v := range entries(o, "spec", "template", "spec", "volumes") {
		name, _, _ := unstructured.NestedString(v, "name")
		claim, _, _ := unstructured.NestedString(v, "persistentVolumeClaim", "claimName")
		if name != "" && claim != "" {
			out[name] = claim
		}
	}
	return out
}

// entries reads a list of objects, without the copy of NestedSlice, which
// panics on a number a frontend holds as an int.
func entries(o *unstructured.Unstructured, fields ...string) []map[string]any {
	v, _, _ := unstructured.NestedFieldNoCopy(o.Object, fields...)
	items, _ := v.([]any)
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}
