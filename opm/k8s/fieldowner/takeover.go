package fieldowner

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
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
	// Fields are the entries the patch takes, for a message.
	Fields []TakenField
}

// TakenField is one list entry that a takeover takes from a field manager.
type TakenField struct {
	// Manager is the field manager that held the entry.
	Manager string
	// Field is the path of the entry, its list keys in brackets, such as
	// .spec.ports[port=80,protocol="TCP"].
	Field string
}

// TakeOverRefused returns the patch after which a refused apply of in.Rendered
// goes through, and what it takes from whom. It answers a refusal for a
// duplicate value in a list with keys, such as two ports of one name: the
// render replaced an entry, and another field manager still holds the old one,
// so the apply cannot remove it. The patch moves that entry into the Apply
// entry of in.Owner, and the next apply then removes it. Everything else a
// manager holds stays with it.
//
// It returns false when the takeover would not help: a cause of the refusal
// has another reason, the render itself repeats the value, or a manager that
// may not be taken from holds the entry too. To name that manager in a
// message, call it again with a From that allows every manager. It also
// returns false when the ownership cannot be read or was written at another
// API version.
//
// The frontend sends the patch as a JSON merge patch, asks the API server for
// a dry run again, and applies. On a conflict it reads the object again and
// repeats the dry run. The patch changes no value: when the second dry run is
// refused, the object runs on as it was.
func TakeOverRefused(in TakeoverInput) (Takeover, bool) {
	causes := invalidCauses(in.Refusal)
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
	paths, ok := in.inTheWay(causes, all)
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

// invalidCauses returns what the API server names in the refusal of an
// invalid object, and nothing for any other error.
func invalidCauses(refusal error) []metav1.StatusCause {
	var status apierrors.APIStatus
	if !apierrors.IsInvalid(refusal) || !errors.As(refusal, &status) || status.Status().Details == nil {
		return nil
	}
	return status.Status().Details.Causes
}

// inTheWay returns the managed-fields path of each entry that has to go for
// the apply to be valid. ok is false when a cause has no such entry.
func (in TakeoverInput) inTheWay(causes []metav1.StatusCause, all []entry) (paths [][]string, ok bool) {
	held := map[string]any{}
	for _, e := range all {
		merge(held, runtime.DeepCopyJSON(e.fields))
	}
	seen := map[string]bool{}
	for _, cause := range causes {
		if cause.Type != metav1.CauseTypeFieldValueDuplicate {
			return nil, false
		}
		list, field := splitCause(cause.Field)
		if len(field) == 0 || repeats(in.Rendered.Object, list, field) {
			return nil, false
		}
		found := colliding(held, in.Live.Object, in.Rendered.Object, list, field)
		if len(found) == 0 {
			return nil, false
		}
		for _, path := range found {
			if name := fieldPath(path); !seen[name] {
				seen[name] = true
				paths = append(paths, path)
			}
		}
	}
	return paths, true
}

// causePart is a field name or an index of the path a cause names.
var causePart = regexp.MustCompile(`[^.\[\]]+|\[[^\]]*\]`)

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

// repeats reports whether a list at path in rendered, in any entry of the
// lists above it, has the same value of field twice.
func repeats(rendered any, path, field []string) bool {
	if len(path) == 0 {
		list, _ := rendered.([]any) //nolint:errcheck // anything else is no list and repeats nothing
		for i, a := range list {
			if slices.ContainsFunc(list[i+1:], func(b any) bool { return same(value(a, field), value(b, field)) }) {
				return true
			}
		}
		return false
	}
	if path[0][0] == '[' {
		list, _ := rendered.([]any) //nolint:errcheck // as above
		return slices.ContainsFunc(list, func(e any) bool { return repeats(e, path[1:], field) })
	}
	return repeats(value(rendered, path[:1]), path[1:], field)
}

// colliding returns the managed-fields paths of the held entries of the list
// at path that rendered does not have and whose field has the value of a
// rendered entry. It looks only below entries that rendered has.
func colliding(held map[string]any, live, rendered any, path, field []string) [][]string {
	below := func(key string, found [][]string) (out [][]string) {
		for _, p := range found {
			out = append(out, append([]string{key}, p...))
		}
		return out
	}
	if len(path) > 0 && path[0][0] != '[' {
		key := "f:" + path[0]
		next, _ := held[key].(map[string]any) //nolint:errcheck // a field nobody holds has no entries
		return below(key, colliding(next, value(live, path[:1]), value(rendered, path[:1]), path[1:], field))
	}
	ours, _ := rendered.([]any) //nolint:errcheck // a list that is not rendered collides with nothing
	is, _ := live.([]any)       //nolint:errcheck // as above
	var out [][]string
	for _, key := range slices.Sorted(maps.Keys(held)) {
		mine, stands := find(ours, key), find(is, key)
		if len(path) > 0 {
			next, _ := held[key].(map[string]any) //nolint:errcheck // as above
			if mine != nil {
				out = append(out, below(key, colliding(next, stands, mine, path[1:], field))...)
			}
			continue
		}
		if mine == nil && slices.ContainsFunc(ours, func(o any) bool { return same(value(o, field), value(stands, field)) }) {
			out = append(out, []string{key})
		}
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
			if have == nil && k == "protocol" {
				have = "TCP"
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
