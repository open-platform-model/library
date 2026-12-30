package fieldowner

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// TakeoverInput is what [TakeOverRefused] judges.
type TakeoverInput struct {
	Input
	// Owner is the field manager name of the apply that was refused.
	Owner string
	// Refusal is the error the API server answered the apply with. A wrapped
	// one is read too.
	Refusal error
	// From reports whether entries of a field manager may be taken, for
	// example [Kubectl]. Entries of Managers and of Owner are taken without
	// asking it. Nil allows no other manager.
	From func(manager string) bool
}

func (in TakeoverInput) mayTake(manager string) bool {
	return manager == in.Owner || in.ours(manager) || (in.From != nil && in.From(manager))
}

// Takeover is the change of ownership after which a refused apply goes
// through.
type Takeover struct {
	// Patch is a JSON merge patch of the live object. It sets
	// metadata.managedFields and nothing else, and it holds only for the
	// object that was read: a write in between gives a conflict.
	Patch []byte
	// Fields are what the patch takes, for a message.
	Fields []TakenField
}

// TakenField is one list entry, or one field of it, that a takeover takes from a field manager.
type TakenField struct {
	// Manager is the field manager that held the entry.
	Manager string
	// Field is the path of what was held, list keys in brackets, such as
	// .spec.ports[port=80,protocol="TCP"].
	Field string
}

// TakeOverRefused returns the patch after which a refused apply of in.Rendered
// goes through, and what it takes from whom. It answers a refusal for a list
// entry that the render replaced while another field manager still holds the
// old one, so that the apply cannot remove it:
//
//   - two entries with one value, such as two ports of one name or, for a
//     Service, of one node port;
//   - two ports of a Service without a name;
//   - an entry that names something the render dropped, such as a mount of a
//     volume;
//   - an entry with two fields of which one is allowed, such as the value and
//     the source of a variable, two sources of a volume or two kinds of a
//     probe. Then only the field that is not rendered is taken.
//
// The patch moves it into the Apply entry of in.Owner, and the next apply then
// removes it. Everything else a manager holds stays with it.
//
// It returns false when the takeover would not help: a cause of the refusal
// has another reason, the render makes the same mistake itself, or a manager
// that may not be taken from holds the entry too. To name that manager in a
// message, call it again with a From that allows every manager. It also
// returns false when the ownership cannot be read or was written at another
// API version.
//
// Pass every error that the API server answered with, and not only that of an
// invalid object: a node port that is there twice is an internal error.
//
// The frontend sends the patch as a JSON merge patch, asks the API server for
// a dry run again, and applies. On a conflict it reads the object again and
// repeats the dry run. The patch changes no value: when the second dry run is
// refused, the object runs on as it was.
func TakeOverRefused(in TakeoverInput) (Takeover, bool) {
	causes := refusalCauses(in.Refusal)
	if len(causes) == 0 || !in.judgeable() || in.Live.GetResourceVersion() == "" ||
		in.Live.GetAPIVersion() != in.Rendered.GetAPIVersion() {
		return Takeover{}, false
	}
	all, ok := entries(in.Live)
	if !ok {
		return Takeover{}, false
	}
	managed := in.Live.GetManagedFields()
	owner := slices.IndexFunc(all, func(e entry) bool {
		return e.manager == in.Owner && e.applied && e.subresource == ""
	})
	if owner >= 0 && managed[owner].APIVersion != in.Rendered.GetAPIVersion() {
		return Takeover{}, false
	}
	paths, ok := in.inTheWay(causes, all, owner)
	if !ok {
		return Takeover{}, false
	}

	var out Takeover
	moved := map[string]any{}
	from := -1
	for _, path := range paths {
		taken := false
		for i, e := range all {
			if i == owner || !holds(e.fields, path) {
				continue
			}
			if e.subresource != "" || managed[i].APIVersion != in.Rendered.GetAPIVersion() || !in.mayTake(e.manager) {
				return Takeover{}, false
			}
			merge(moved, cut(e.fields, path))
			out.Fields = append(out.Fields, TakenField{Manager: e.manager, Field: fieldPath(path)})
			taken = true
			if from < 0 {
				from = i
			}
		}
		if !taken {
			return Takeover{}, false
		}
	}

	if owner < 0 {
		// The time is the one of the write that is taken over, so that the
		// same input gives the same patch.
		managed = append(managed, metav1.ManagedFieldsEntry{
			Manager:    in.Owner,
			Operation:  metav1.ManagedFieldsOperationApply,
			APIVersion: in.Rendered.GetAPIVersion(),
			Time:       managed[from].Time,
			FieldsType: "FieldsV1",
		})
		all = append(all, entry{fields: map[string]any{}})
		owner = len(all) - 1
	}
	merge(all[owner].fields, moved)

	kept := make([]metav1.ManagedFieldsEntry, 0, len(managed))
	for i := range managed {
		if len(all[i].fields) == 0 {
			continue
		}
		fields, err := json.Marshal(all[i].fields)
		if err != nil {
			return Takeover{}, false
		}
		managed[i].FieldsV1 = &metav1.FieldsV1{}
		if err := json.Unmarshal(fields, managed[i].FieldsV1); err != nil {
			return Takeover{}, false
		}
		kept = append(kept, managed[i])
	}
	patch, err := json.Marshal(map[string]any{"metadata": map[string]any{
		"resourceVersion": in.Live.GetResourceVersion(),
		"uid":             in.Live.GetUID(),
		"managedFields":   kept,
	}})
	if err != nil {
		return Takeover{}, false
	}
	out.Patch = patch
	return out, true
}

// Kubectl reports whether manager is a field manager name that kubectl writes
// under: kubectl itself, or one of its commands, such as kubectl-edit.
func Kubectl(manager string) bool {
	return manager == "kubectl" || strings.HasPrefix(manager, "kubectl-")
}

// duplicateNodePort begins the message of the API server about a node port
// that a Service has twice. It is found after the validation, so the answer is
// an internal error without a cause.
const duplicateNodePort = "duplicate nodePort: "

// refusalCauses returns what the API server names in the refusal of an object,
// and nothing for an error that is no such refusal.
func refusalCauses(refusal error) []metav1.StatusCause {
	var status apierrors.APIStatus
	if !errors.As(refusal, &status) {
		return nil
	}
	answer := status.Status()
	if strings.HasPrefix(answer.Message, duplicateNodePort) {
		return []metav1.StatusCause{{
			Type:    metav1.CauseTypeFieldValueDuplicate,
			Message: answer.Message,
			Field:   "spec.ports[0].nodePort",
		}}
	}
	if !apierrors.IsInvalid(refusal) || answer.Details == nil {
		return nil
	}
	return answer.Details.Causes
}

// inTheWay returns the managed-fields path of each entry or field that has to
// go for the apply to be valid. What only the entry of the owner holds is never
// in the way, since the apply removes it. ok is false when a cause has no
// answer.
func (in TakeoverInput) inTheWay(causes []metav1.StatusCause, all []entry, owner int) (paths [][]string, ok bool) {
	held := map[string]any{}
	for i, e := range all {
		if i != owner {
			merge(held, runtime.DeepCopyJSON(e.fields))
		}
	}
	seen := map[string]bool{}
	// A cause names its place by an index that says nothing about the live
	// object, so the causes and the answers of one kind are counted.
	named, answered := map[string]map[string]bool{}, map[string]map[string]bool{}
	var followUps []metav1.StatusCause
	for _, cause := range causes {
		list, field := splitCause(cause.Field)
		if len(field) == 0 || (cause.Type == metav1.CauseTypeFieldValueRequired && !in.servicePortName(list, field)) {
			return nil, false
		}
		if cause.Type == metav1.CauseTypeFieldValueNotFound && slices.ContainsFunc(listsAt(in.Rendered.Object, list), func(l []any) bool {
			return slices.ContainsFunc(l, func(e any) bool { return names(cause.Message, value(e, field)) })
		}) {
			followUps = append(followUps, cause)
			continue
		}
		var found [][]string
		if !in.repeated(cause, list, field) {
			walk(site{held: held, live: in.Live.Object, rendered: in.Rendered.Object}, list, func(s site) {
				found = append(found, s.answer(cause, field)...)
			})
		}
		if len(found) == 0 {
			return nil, false
		}
		kind := string(cause.Type) + " " + causeIndex.ReplaceAllString(cause.Field, "[]")
		if named[kind] == nil {
			named[kind], answered[kind] = map[string]bool{}, map[string]bool{}
		}
		named[kind][cause.Field] = true
		for _, path := range found {
			name := fieldPath(path)
			answered[kind][name] = true
			if !seen[name] {
				seen[name] = true
				paths = append(paths, path)
			}
		}
	}
	for kind, fields := range named {
		// Of ports without a name, the answer names the rendered one too.
		if len(fields) > len(answered[kind]) && !strings.HasPrefix(kind, string(metav1.CauseTypeFieldValueRequired)) {
			return nil, false
		}
	}
	// What the render names is missing only because its own entry is invalid
	// for another cause: a volume with two sources counts as no volume.
	for _, cause := range followUps {
		if !slices.ContainsFunc(paths, func(path []string) bool { return throughNamed(path, cause.Message) }) {
			return nil, false
		}
	}
	return paths, true
}

// servicePortName reports whether field in list is the name of a Service port,
// which is required only beside another port. Every other required value can be
// one that the render lacks itself.
func (in TakeoverInput) servicePortName(list, field []string) bool {
	gvk := in.Rendered.GroupVersionKind()
	return gvk.Group == "" && gvk.Kind == "Service" && slices.Equal(list, []string{"spec", "ports"}) && slices.Equal(field, []string{"name"})
}

// repeated reports whether the render makes the mistake of the cause itself: a
// list of it has one value twice, or two entries without a required one.
func (in TakeoverInput) repeated(cause metav1.StatusCause, list, field []string) bool {
	return slices.ContainsFunc(listsAt(in.Rendered.Object, list), func(l []any) bool {
		for i, a := range l {
			if slices.ContainsFunc(l[i+1:], func(b any) bool {
				switch cause.Type {
				case metav1.CauseTypeFieldValueDuplicate:
					return duplicates(a, b, field)
				case metav1.CauseTypeFieldValueRequired:
					return value(a, field) == nil && value(b, field) == nil
				}
				return false
			}) {
				return true
			}
		}
		return false
	})
}

// duplicates reports whether two entries of a list may not both have their
// value of field. Two ports may share a node port or a host port when their
// protocols or their host addresses differ.
func duplicates(a, b any, field []string) bool {
	if (field[0] == "nodePort" || field[0] == "hostPort") && (!same(protocol(a), protocol(b)) || !same(hostIP(a), hostIP(b))) {
		return false
	}
	return same(value(a, field), value(b, field))
}

// hostIP returns the host address of a port entry, which is empty when not set.
func hostIP(port any) any {
	if ip := value(port, []string{"hostIP"}); ip != nil {
		return ip
	}
	return ""
}

// protocol returns the protocol of a port entry, which is TCP when not set.
func protocol(port any) any {
	if p := value(port, []string{"protocol"}); p != nil {
		return p
	}
	return "TCP"
}

// throughNamed reports whether path goes through a list entry with a key value
// that the message quotes.
func throughNamed(path []string, message string) bool {
	return slices.ContainsFunc(path, func(p string) bool {
		for _, v := range listKeys(p) {
			if names(message, v) {
				return true
			}
		}
		return false
	})
}

// names reports whether the message quotes the text v.
func names(message string, v any) bool {
	text, ok := v.(string)
	return ok && strings.Contains(message, strconv.Quote(text))
}

// causePart is a field name or an index of the path a cause names.
var causePart = regexp.MustCompile(`[^.\[\]]+|\[[^\]]*\]`)

// causeIndex is an index in the path a cause names.
var causeIndex = regexp.MustCompile(`\[[^\]]*\]`)

// splitCause splits the field of a cause at its last index: the path of the
// list, and the field inside its entry. Indexes in the list path stay as
// elements that begin with a bracket.
func splitCause(field string) (list, inside []string) {
	path := causePart.FindAllString(field, -1)
	for i := len(path) - 1; i > 0; i-- {
		if path[i][0] == '[' {
			return path[:i], path[i+1:]
		}
	}
	return nil, nil
}

// listsAt returns the lists at path in v, in every entry of the lists above.
func listsAt(v any, path []string) [][]any {
	list, _ := v.([]any) //nolint:errcheck // anything else is no list and has no entries
	if len(path) == 0 {
		return [][]any{list}
	}
	if path[0][0] != '[' {
		return listsAt(value(v, path[:1]), path[1:])
	}
	var out [][]any
	for _, e := range list {
		out = append(out, listsAt(e, path[1:])...)
	}
	return out
}

// site is one place of an object: what stands there in the live and in the
// rendered object, and the field set that managers hold there.
type site struct {
	at             []string
	held           map[string]any
	live, rendered any
}

// child is the site one managed-fields key further down.
func (s site) child(key string, live, rendered any) site {
	held, _ := s.held[key].(map[string]any) //nolint:errcheck // nobody holds anything there
	return site{at: append(slices.Clone(s.at), key), held: held, live: live, rendered: rendered}
}

// entries returns the held entries of the list that s is, in order. The
// rendered or live value of one that is absent there is nil.
func (s site) entries() []site {
	ours, _ := s.rendered.([]any) //nolint:errcheck // a list that is not there has no entries
	is, _ := s.live.([]any)       //nolint:errcheck // as above
	var out []site
	for _, key := range slices.Sorted(maps.Keys(s.held)) {
		if listKeys(key) != nil {
			out = append(out, s.child(key, find(is, key), find(ours, key)))
		}
	}
	return out
}

// walk calls visit for each list at path, below entries that are rendered.
func walk(s site, path []string, visit func(site)) {
	if len(path) == 0 {
		visit(s)
		return
	}
	if path[0][0] != '[' {
		walk(s.child("f:"+path[0], value(s.live, path[:1]), value(s.rendered, path[:1])), path[1:], visit)
		return
	}
	for _, e := range s.entries() {
		if e.rendered != nil {
			walk(e, path[1:], visit)
		}
	}
}

// answer returns the paths of what is in the way in the list s, for a cause
// that names field in one of its entries.
func (s site) answer(cause metav1.StatusCause, field []string) [][]string {
	var out [][]string
	for _, e := range s.entries() {
		stands := value(e.live, field)
		switch cause.Type {
		case metav1.CauseTypeFieldValueDuplicate:
			ours, _ := s.rendered.([]any) //nolint:errcheck // a list that is not rendered collides with nothing
			if e.rendered == nil && slices.ContainsFunc(ours, func(o any) bool { return duplicates(o, e.live, field) }) {
				out = append(out, e.at)
			}
		case metav1.CauseTypeFieldValueRequired:
			if e.rendered == nil && e.live != nil && stands == nil {
				out = append(out, e.at)
			}
		case metav1.CauseTypeFieldValueNotFound:
			if e.rendered == nil && names(cause.Message, stands) {
				out = append(out, e.at)
			}
		case metav1.CauseTypeFieldValueInvalid, metav1.CauseTypeForbidden:
			if e.rendered != nil {
				out = append(out, e.excluded(cause.Message, field)...)
			}
		}
	}
	return out
}

// otherField is the field that the API server names as the one that excludes
// the refused one, such as value for the valueFrom of a variable.
var otherField = regexp.MustCompile("`([A-Za-z]+)`")

// excluded returns the paths of the held fields in the rendered entry e that
// exclude the one that is rendered, or nothing when the message does not say
// that only one is allowed. It returns nothing either when the render has none
// of them, or more than one.
func (e site) excluded(message string, field []string) [][]string {
	for _, name := range field[:len(field)-1] {
		e = e.child("f:"+name, value(e.live, []string{name}), value(e.rendered, []string{name}))
	}
	var candidates []string
	if other := otherField.FindStringSubmatch(message); other != nil {
		candidates = []string{field[len(field)-1], other[1]}
	} else if strings.Contains(message, "more than 1") {
		// The kinds of a volume or a probe are its fields that are objects.
		for _, v := range []any{e.live, e.rendered} {
			fields, _ := v.(map[string]any) //nolint:errcheck // nothing there has no fields
			for name, below := range fields {
				if _, ok := below.(map[string]any); ok {
					candidates = append(candidates, name)
				}
			}
		}
	}
	slices.Sort(candidates)
	rendered := 0
	var out [][]string
	for _, name := range slices.Compact(candidates) {
		if value(e.rendered, []string{name}) != nil {
			rendered++
		} else if _, held := e.held["f:"+name]; held {
			out = append(out, append(slices.Clone(e.at), "f:"+name))
		}
	}
	if rendered != 1 {
		return nil
	}
	return out
}

// find returns the entry of list that a managed-fields key names, or nil. A
// protocol that is not set is TCP, the only list key the API server defaults.
func find(list []any, key string) any {
	want := listKeys(key)
	if len(want) == 0 {
		return nil
	}
	for _, e := range list {
		match := true
		for k, v := range want {
			have := value(e, []string{k})
			if k == "protocol" {
				have = protocol(e)
			}
			match = match && same(have, v)
		}
		if match {
			return e
		}
	}
	return nil
}

// listKeys reads a managed-fields key of the form k:{...}, and returns nil for
// every other one.
func listKeys(key string) map[string]any {
	raw, ok := strings.CutPrefix(key, "k:")
	var keys map[string]any
	if !ok || json.Unmarshal([]byte(raw), &keys) != nil {
		return nil
	}
	return keys
}

// value returns what stands at path below v, or nil.
func value(v any, path []string) any {
	for _, name := range path {
		m, _ := v.(map[string]any) //nolint:errcheck // nothing stands below anything else
		v = m[name]
	}
	return v
}

// same compares two decoded values, whatever Go type their numbers have. An
// absent value equals nothing.
func same(a, b any) bool {
	if a == nil || b == nil {
		return false
	}
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && string(x) == string(y)
}

// holds reports whether a field set has something at path.
func holds(set map[string]any, path []string) bool {
	_, ok := value(set, path).(map[string]any)
	return ok
}

// cut removes what stands at path from the field set, and returns it as a
// field set of its own. A field above it goes too when nothing is left below
// it, since an empty one would say that the manager holds the whole field.
func cut(set map[string]any, path []string) map[string]any {
	next, ok := set[path[0]].(map[string]any)
	if !ok {
		return map[string]any{}
	}
	if len(path) == 1 {
		delete(set, path[0])
		return map[string]any{path[0]: next}
	}
	out := map[string]any{path[0]: cut(next, path[1:])}
	if len(next) == 0 {
		delete(set, path[0])
	}
	return out
}

// merge adds the field set from to the field set to. A field that is held
// itself in one of them and has fields below it in the other gets the member
// ".", which says both.
func merge(to, from map[string]any) {
	for k, v := range from {
		add, ok := v.(map[string]any)
		have, held := to[k].(map[string]any)
		if !ok || !held {
			to[k] = v
			continue
		}
		if (len(have) == 0) != (len(add) == 0) {
			have["."] = map[string]any{}
		}
		merge(have, add)
	}
}

// fieldPath words a managed-fields path for a message.
func fieldPath(path []string) string {
	var b strings.Builder
	for _, p := range path {
		keys := listKeys(p)
		if keys == nil {
			b.WriteString("." + strings.TrimPrefix(p, "f:"))
			continue
		}
		var words []string
		for _, k := range slices.Sorted(maps.Keys(keys)) {
			v, err := json.Marshal(keys[k])
			if err != nil {
				continue
			}
			words = append(words, fmt.Sprintf("%s=%s", k, v))
		}
		b.WriteString("[" + strings.Join(words, ",") + "]")
	}
	return b.String()
}
