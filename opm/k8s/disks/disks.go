package disks

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"

	"github.com/open-platform-model/library/opm/k8s/labels"
)

// Source says why a claim is taken to hold the data of a volume today.
type Source string

// The sources of the claim that holds the data.
const (
	// FromStatefulSet: the live StatefulSet uses the claim. The other sources
	// name claims that carry the instance label of the workload and that no
	// live StatefulSet of its name uses for the volume.
	FromStatefulSet Source = "live-statefulset"
	// FromClaimTemplateName: the claim has the name a claim template gives the
	// claim of the first copy.
	FromClaimTemplateName Source = "claim-template-name"
	// FromLabels: the claim carries the instance, component and volume labels
	// of the volume.
	FromLabels Source = "claim-labels"
	// FromCatalog4Name: the claim has no volume label, and it has the name
	// catalog 4 gives the claim of the volume.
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
	// NewExists is set when New is a claim that exists beside Today. Nothing
	// says what is on it.
	NewExists bool
	// NewUnlabelled is set when New exists and does not carry the instance
	// label, so it can belong to another app.
	NewUnlabelled bool
	// TodayLabelled is set when Today was read and carries the instance label.
	// Only such a claim is this instance's own to delete.
	TodayLabelled bool
	// NewUnread is set when New could not be read, so whether it exists is not
	// known.
	NewUnread bool
	// Source says why Today is taken to hold the data.
	Source Source
	// MissingRight is set when Today or New could not be read: the right the
	// frontend lacks, as [Input.Unreadable] gave it.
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
	// SameRender says that the render is, byte for byte, the one last applied
	// with success for this instance, as its recorded digest tells.
	SameRender bool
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
// There is a move when the claim of today exists and the new version would
// mount another one, with or without a live StatefulSet, and also when that
// other claim exists: it can be an empty or old disk that an earlier apply
// left. A user who copied the data to the new claim takes the instance label
// from the old one.
//
// The claim of today is the one the live StatefulSet uses for the volume.
// When none is live or it lacks the volume, as after the volume was switched
// off, only a claim with the instance label counts that the new version does
// not mount for another volume: in this order one with the name a claim
// template gives the first copy, one with the catalog 4 name and no volume
// label, or one with the component and volume labels of the volume. The claim
// of another copy of the StatefulSet never counts. The volume is matched by its pod volume name and, for a claim
// the render brings, by the volume label of that claim, which catalog 4 can
// set apart.
//
// A restore of the render that was applied last, after somebody deleted the
// StatefulSet, gives no move when the claim it mounts exists: the app was
// running on that claim. [Input.SameRender] says so.
//
// There is no move for a volume that has no claim today, for the claim the
// StatefulSet uses already, or for a claim the new version names and does not
// render, which the module author manages by hand. A new claim that is being deleted does not count as existing. A claim that could not be
// read holds the data only when the live StatefulSet uses it. A new claim that
// could not be read is judged like one that exists: it lifts no move.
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
			if m, ok := w.move(v, claims, in); ok {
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
			if today := w.liveClaim(v); today != "" {
				add(today)
				continue
			}
			for _, key := range v.keys() {
				add(templateClaim(key, w.name, w.start))
				add(w.catalog4Name(key))
			}
		}
	}
	return slices.SortedFunc(maps.Keys(seen), func(a, b types.NamespacedName) int {
		return cmp.Or(cmp.Compare(a.Namespace, b.Namespace), cmp.Compare(a.Name, b.Name))
	})
}

// volume is one volume of the new version that gets its disk from a claim.
type volume struct {
	name string
	// key is the volume as the claim the render brings records it, "" for a
	// claim template.
	key string
	// claim is the claim the first copy would mount.
	claim string
}

// keys are the names the volume can have had: catalog 4 names a claim after
// the volume key and the pod volume after the volume's name.
func (v volume) keys() []string {
	if v.key == "" || v.key == v.name {
		return []string{v.name}
	}
	return []string{v.key, v.name}
}

// workload is one rendered StatefulSet with its live state.
type workload struct {
	namespace, name, instance, component string
	// start is the ordinal of the first copy.
	start   int64
	volumes []volume
	// mounted are the claims the first copy of the new version mounts.
	mounted map[string]bool
	live    *unstructured.Unstructured
}

// workloads reads the rendered StatefulSets. A volume that mounts a claim the
// render does not bring is left out: the module author manages that claim.
func workloads(rendered, statefulSets []*unstructured.Unstructured) []workload {
	brought := map[types.NamespacedName]*unstructured.Unstructured{}
	for _, o := range rendered {
		if o != nil && o.GroupVersionKind().Group == "" && o.GetKind() == "PersistentVolumeClaim" {
			brought[nameOf(o)] = o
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
			mounted:   map[string]bool{},
		}
		templated := map[string]bool{}
		for _, name := range claimTemplates(o) {
			templated[name] = true
			first := templateClaim(name, w.name, w.start)
			w.mounted[first] = true
			w.volumes = append(w.volumes, volume{name: name, claim: first})
		}
		for name, claim := range namedClaims(o) {
			// A claim template takes the place of a pod volume of its name.
			if templated[name] {
				continue
			}
			w.mounted[claim] = true
			if own := brought[types.NamespacedName{Namespace: w.namespace, Name: claim}]; own != nil {
				w.volumes = append(w.volumes, volume{name: name, key: w.keyOf(own), claim: claim})
			}
		}
		slices.SortFunc(w.volumes, func(a, b volume) int { return cmp.Compare(a.name, b.name) })
		out = append(out, w)
	}
	return out
}

// keyOf is the volume key of a claim the render brings: its volume label, else
// its name without the catalog 4 prefix, else "".
func (w workload) keyOf(claim *unstructured.Unstructured) string {
	if key := claim.GetLabels()[labels.VolumeName]; key != "" {
		return key
	}
	prefix := w.catalog4Name("")
	if key, found := strings.CutPrefix(claim.GetName(), prefix); found && prefix != "" {
		return key
	}
	return ""
}

// labelled reports whether the claim carries the instance label of the
// workload.
func (w workload) labelled(claim *unstructured.Unstructured) bool {
	return claim != nil && w.instance != "" && claim.GetLabels()[labels.ModuleInstanceName] == w.instance
}

// move judges one volume.
func (w workload) move(v volume, claims map[types.NamespacedName]*unstructured.Unstructured, in Input) (Move, bool) {
	newName := types.NamespacedName{Namespace: w.namespace, Name: v.claim}
	// A claim that is being deleted comes back empty.
	newExists := claims[newName] != nil && claims[newName].GetDeletionTimestamp() == nil
	newRight, newForbidden := in.Unreadable[newName]
	m := Move{
		Namespace: w.namespace, StatefulSet: w.name,
		Instance: w.instance, Component: w.component,
		Volume: v.name, New: v.claim,
		NewExists:     newExists,
		NewUnlabelled: newExists && !w.labelled(claims[newName]),
		NewUnread:     !newExists && newForbidden,
	}
	if m.Today, m.Source = w.liveClaim(v), FromStatefulSet; m.Today == "" {
		if in.SameRender && newExists {
			return Move{}, false
		}
		m.Today, m.Source = w.leftClaim(v, claims)
		m.TodayLabelled = m.Today != ""
		if m.NewUnread {
			m.MissingRight = cmp.Or(newRight, readRight(w.namespace))
		}
		return m, m.Today != ""
	}
	if m.Today == v.claim {
		return Move{}, false
	}
	today := types.NamespacedName{Namespace: w.namespace, Name: m.Today}
	todayRight, todayForbidden := in.Unreadable[today]
	if claims[today] == nil && !todayForbidden {
		return Move{}, false
	}
	m.TodayLabelled = w.labelled(claims[today])
	if m.NewUnread || claims[today] == nil {
		m.MissingRight = cmp.Or(newRight, todayRight, readRight(w.namespace))
	}
	return m, true
}

// liveClaim is the claim the live StatefulSet uses for a volume of the new
// version, "" when it uses none or no StatefulSet is live. Catalog 4 can name
// a pod volume other than its claim, so a mounted claim with the catalog 4
// name of the volume counts too.
func (w workload) liveClaim(v volume) string {
	if w.live == nil {
		return ""
	}
	templates := claimTemplates(w.live)
	for _, key := range v.keys() {
		if slices.Contains(templates, key) {
			return templateClaim(key, w.live.GetName(), startOrdinal(w.live))
		}
	}
	mounted := namedClaims(w.live)
	if claim := mounted[v.name]; claim != "" {
		return claim
	}
	for _, key := range v.keys() {
		old := w.catalog4Name(key)
		for _, claim := range mounted {
			if old != "" && claim == old {
				return claim
			}
		}
	}
	return mounted[v.keys()[0]]
}

// leftClaim is the claim that holds the data of a volume when no live
// StatefulSet uses one for it, among the claims of the instance that exist. A
// claim the new version mounts, for whatever volume, is not left behind.
func (w workload) leftClaim(v volume, claims map[types.NamespacedName]*unstructured.Unstructured) (string, Source) {
	// ours is the labels of a claim of this instance and component that the
	// new version would not mount. A claim without the instance label is not
	// proved to be OPM's, and never counts.
	ours := func(name string) (map[string]string, bool) {
		c := claims[types.NamespacedName{Namespace: w.namespace, Name: name}]
		if w.mounted[name] || !w.labelled(c) {
			return nil, false
		}
		l := c.GetLabels()
		return l, l[labels.Name] == "" || l[labels.Name] == w.component
	}
	for _, key := range v.keys() {
		first := templateClaim(key, w.name, w.start)
		if _, ok := ours(first); ok {
			return first, FromClaimTemplateName
		}
		if old := w.catalog4Name(key); old != "" {
			if l, ok := ours(old); ok && l[labels.VolumeName] == "" {
				return old, FromCatalog4Name
			}
		}
	}
	if w.instance == "" || w.component == "" {
		return "", ""
	}
	for _, key := range v.keys() {
		// The claims of the other copies of a claim template hold their own
		// data.
		otherCopy := regexp.MustCompile("^" + regexp.QuoteMeta(key+"-"+w.name+"-") + "[0-9]+$")
		old, found := w.catalog4Name(key), ""
		for name, c := range claims {
			l := c.GetLabels()
			if name.Namespace != w.namespace || w.mounted[name.Name] || otherCopy.MatchString(name.Name) ||
				!w.labelled(c) || l[labels.Name] != w.component || l[labels.VolumeName] != key {
				continue
			}
			// The catalog 4 claim first, else the first name.
			if name.Name == old {
				return old, FromLabels
			}
			if found == "" || name.Name < found {
				found = name.Name
			}
		}
		if found != "" {
			return found, FromLabels
		}
	}
	return "", ""
}

// catalog4Name is the name catalog 4 gives the claim of a volume, "" when the
// labels of the StatefulSet do not say the instance and the component.
func (w workload) catalog4Name(name string) string {
	if w.instance == "" || w.component == "" {
		return ""
	}
	return w.instance + "-" + w.component + "-" + name
}

// readRight is the right a frontend lacks when it names none itself.
func readRight(namespace string) string {
	return "get persistentvolumeclaims in namespace " + namespace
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
