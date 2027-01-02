package fieldowner

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/open-platform-model/library/opm/k8s/labels"
)

// Unmanaged is what to apply to an object that names fields which OPM leaves
// alone.
type Unmanaged struct {
	// Apply is the object to apply in place of the rendered one. It is the
	// rendered object itself when no field is named, and else a copy. It can
	// lack a field that another program holds, so an object that is made anew
	// is made from the rendered one.
	Apply *unstructured.Unstructured
	// Differs are the fields left alone whose value is not the one of the
	// rendered object, in the form of Kubernetes, such as .spec.replicas.
	Differs []string
	// NotFound are the lines, as they were written, that cannot be followed:
	// they name no field of either object, a position, a field that no apply
	// may set, or more than one field.
	NotFound []string
}

// KeepUnmanaged returns what to apply when the annotation
// [labels.AnnotationUnmanagedFields] names fields: in.Rendered with the value
// of in.Live in each of them. The annotation of the rendered object counts,
// and when it has none the one of the live object, unless only in.Managers hold
// it: it then came from an earlier render and goes now. Each line names one field
// in the form that the API server writes in a conflict, such as
// .spec.template.spec.containers[name="shop"].image.
//
// What another manager holds is left out instead, so that its next apply meets
// no conflict; the value stays, because that manager holds it. The managers of
// kubectl do not count as another one, except for an annotation of OPM,
// because a frontend may take over what they hold. When the managed fields do
// not say who holds a field, it gets the live value.
//
// A field that the live object lacks is left out too. When the list entry
// around it is not in the live object either, it is as rendered. An entry that
// the render drops and that only in.Managers hold goes with its named field,
// unless a line names the entry or all of its fields.
//
// A key of a Secret is meant under data and under stringData alike. Its live
// value is in data of the result, and the key is no longer in stringData.
//
// The values are those of the moment in.Live was read. Set the resource version
// of in.Live on Apply, and a write in between is answered with a conflict
// instead of being put back; then read and ask again.
//
// Call it before the other verdicts of this package, and give them Apply as
// their rendered object. Without a live object, or with one that is being
// deleted, no field is left alone. When the live object was read at another
// API version than in.Rendered has, every line is in NotFound.
func KeepUnmanaged(in Input) Unmanaged {
	out := Unmanaged{Apply: in.Rendered}
	if !in.judgeable() {
		return out
	}
	lines := unmanagedLines(in)
	if len(lines) == 0 {
		return out
	}
	if in.Live.GetAPIVersion() != in.Rendered.GetAPIVersion() {
		out.NotFound = lines
		return out
	}

	k := newKeeper(in)
	var paths [][]string
	seen := map[string]bool{}
	for _, line := range lines {
		path, ok := k.field(line)
		if !ok {
			out.NotFound = append(out.NotFound, line)
			continue
		}
		name := fieldPath(path)
		if seen[name] {
			continue
		}
		seen[name] = true
		paths = append(paths, path)
		if k.differs(path) {
			out.Differs = append(out.Differs, name)
		}
	}
	if len(paths) == 0 {
		return out
	}
	k.named = paths
	var apply any = runtime.DeepCopyJSON(k.rendered)
	for _, path := range paths {
		apply = k.keep(apply, path)
	}
	for _, f := range slices.Backward(k.filled) {
		entry, _ := at(apply, f.path).(map[string]any) //nolint:errcheck // an entry that is gone has no keys
		for _, name := range f.names {
			delete(entry, name)
		}
	}
	object, _ := apply.(map[string]any) //nolint:errcheck // a path begins with a field, so the object stays one
	if k.secret {
		restoreStringData(object, in.Rendered.Object, paths)
	}
	out.Apply = &unstructured.Unstructured{Object: object}
	return out
}

// unmanagedLines returns the lines of the annotation that counts, without the
// empty ones.
func unmanagedLines(in Input) []string {
	mark, set := in.Rendered.GetAnnotations()[labels.AnnotationUnmanagedFields]
	if !set && !droppedByModule(in) {
		mark = in.Live.GetAnnotations()[labels.AnnotationUnmanagedFields]
	}
	var lines []string
	seen := map[string]bool{}
	for line := range strings.Lines(mark) {
		if line = strings.TrimSpace(line); line != "" && !seen[line] {
			seen[line] = true
			lines = append(lines, line)
		}
	}
	return lines
}

// droppedByModule reports whether only the OPM runtimes hold the annotation of
// the live object. It then came from an earlier version of the module, and goes
// with the apply of a render that has none.
func droppedByModule(in Input) bool {
	all, ok := entries(in.Live)
	if !ok {
		return false
	}
	held := false
	for _, e := range all {
		if !e.has("metadata", "annotations", labels.AnnotationUnmanagedFields) {
			continue
		}
		if !in.ours(e.manager) {
			return false
		}
		held = true
	}
	return held
}

// keeper holds what the lines of one object are judged by. A path in it has
// the keys of managed fields: f: for a field, k: for a list entry by its keys
// and v: for one by its value.
type keeper struct {
	live     map[string]any
	rendered map[string]any // a copy, in which a Secret has data only
	secret   bool
	custom   bool // the kind comes from a CustomResourceDefinition
	// held is what any manager holds, others what is left out of an apply.
	held, others map[string]any
	// known reports that held has everything that is held.
	known bool
	// ours is what the OPM runtimes hold, foreign what anybody else does.
	ours, foreign map[string]any
	// filled are the list keys set in k.rendered that the render leaves out.
	filled []filled
	// named are the paths of all lines.
	named [][]string
}

// filled names keys that were set in a rendered list entry to find it by.
type filled struct {
	path  []string
	names []string
}

func newKeeper(in Input) *keeper {
	gvk := in.Live.GroupVersionKind()
	k := &keeper{
		live:     in.Live.Object,
		rendered: runtime.DeepCopyJSON(in.Rendered.Object),
		secret:   gvk.Group == "" && gvk.Kind == "Secret",
		custom:   strings.Contains(gvk.Group, ".") && !strings.HasSuffix(gvk.Group, ".k8s.io"),
		held:     map[string]any{}, others: map[string]any{}, ours: map[string]any{}, foreign: map[string]any{},
	}
	if k.secret {
		storeStringData(k.rendered)
	}
	all, ok := entries(in.Live)
	k.known = ok
	managed := in.Live.GetManagedFields()
	for i, e := range all {
		if managed[i].APIVersion != in.Live.GetAPIVersion() {
			k.known = false // its paths can have other names
			continue
		}
		if stored, ok := e.fields["f:stringData"]; ok && k.secret {
			delete(e.fields, "f:stringData")
			merge(e.fields, map[string]any{"f:data": stored})
		}
		e.fields = uniform(e.fields)
		merge(k.held, runtime.DeepCopyJSON(e.fields))
		if !in.ours(e.manager) {
			merge(k.foreign, runtime.DeepCopyJSON(e.fields))
		}
		switch {
		case in.ours(e.manager):
			merge(k.ours, e.fields)
		case Kubectl(e.manager) || e.manager == beforeFirstApply:
			merge(k.others, marksOf(e.fields))
		default:
			merge(k.others, e.fields)
		}
	}
	if !k.known {
		// OPM writes no mark that the module does not set.
		rendered := in.Rendered.GetAnnotations()
		for name := range in.Live.GetAnnotations() {
			if _, set := rendered[name]; !set && strings.HasPrefix(name, markPrefix) {
				merge(k.others, markField(name))
			}
		}
	}
	return k
}

// beforeFirstApply is the manager under which the API server, or a client that
// moves to server-side apply, records the writes from before. Nobody writes
// with it, and frontends remove it.
const beforeFirstApply = "before-first-apply"

// markPrefix begins the annotations of OPM. Only the module and a user write
// them, and a frontend never takes one over.
const markPrefix = "opmodel.dev/"

func markField(name string) map[string]any {
	return map[string]any{"f:metadata": map[string]any{"f:annotations": map[string]any{"f:" + name: map[string]any{}}}}
}

// marksOf returns the part of a field set that is about the annotations of OPM.
func marksOf(fields map[string]any) map[string]any {
	out := map[string]any{}
	annotations, _ := value(fields, []string{"f:metadata", "f:annotations"}).(map[string]any) //nolint:errcheck // nobody holds an annotation
	for key := range annotations {
		if name, ok := strings.CutPrefix(key, "f:"); ok && strings.HasPrefix(name, markPrefix) {
			merge(out, markField(name))
		}
	}
	return out
}

// storeStringData moves stringData of a Secret into data, as the API server
// does.
func storeStringData(secret map[string]any) {
	written, _ := secret["stringData"].(map[string]any) //nolint:errcheck // an absent field has no keys
	delete(secret, "stringData")
	if len(written) == 0 {
		return
	}
	data, _ := secret["data"].(map[string]any) //nolint:errcheck // as above
	if data == nil {
		data = map[string]any{}
		secret["data"] = data
	}
	for name, v := range written {
		if text, ok := v.(string); ok {
			data[name] = base64.StdEncoding.EncodeToString([]byte(text))
		}
	}
}

// restoreStringData gives the keys that no path names back to stringData, as
// they are rendered.
func restoreStringData(secret, rendered map[string]any, paths [][]string) {
	written, _ := rendered["stringData"].(map[string]any) //nolint:errcheck // an absent field has no keys
	data, _ := secret["data"].(map[string]any)            //nolint:errcheck // as above
	before, _ := rendered["data"].(map[string]any)        //nolint:errcheck // as above
	named := map[string]bool{}
	for _, p := range paths {
		if p[0] == "f:data" && len(p) == 1 {
			return
		}
		if p[0] == "f:data" {
			named[p[1]] = true
		}
	}
	rest := map[string]any{}
	for name, v := range written {
		if named["f:"+name] {
			continue
		}
		rest[name] = v
		delete(data, name)
		if v, ok := before[name]; ok {
			data[name] = v
		}
	}
	if len(rest) > 0 {
		secret["stringData"] = rest
	}
	if data != nil && len(data) == 0 && before == nil {
		delete(secret, "data")
	}
}

// field returns the path that a line names. ok is false when it names none, or
// more than one, or one that no apply may set.
func (k *keeper) field(line string) (path []string, ok bool) {
	line = strings.TrimSpace(strings.TrimPrefix(line, "- "))
	if !strings.HasPrefix(line, ".") {
		line = "." + line
	}
	if k.secret {
		if below, ok := strings.CutPrefix(line, ".stringData"); ok {
			line = ".data" + below
		}
	}
	found := k.read(line, nil, k.live, k.rendered)
	if len(found) != 1 || !applied(found[0]) {
		return nil, false
	}
	return found[0], true
}

// applied reports whether an apply may set the field at path.
func applied(path []string) bool {
	switch path[0] {
	case "f:apiVersion", "f:kind", "f:status":
		return false
	case "f:metadata":
		return len(path) > 1 && slices.Contains([]string{"f:annotations", "f:labels", "f:finalizers", "f:ownerReferences"}, path[1])
	}
	return true
}

// read returns each path that the text names below at, where live and rendered
// stand. A name with dots cannot be told from two names by the text, so the
// names that are there decide.
func (k *keeper) read(text string, at []string, live, rendered any) [][]string {
	if text == "" {
		if live == nil && rendered == nil {
			return nil
		}
		return [][]string{at}
	}
	if text[0] == '[' {
		want, after, ok := listEntry(text)
		if !ok {
			return nil
		}
		is, _ := live.([]any)       //nolint:errcheck // anything else is no list and has no entries
		ours, _ := rendered.([]any) //nolint:errcheck // as above
		key, ok := k.entry(at, want, is, ours)
		if !ok {
			return nil
		}
		return k.read(after, append(slices.Clone(at), key), entryOf(is, key), entryOf(ours, key))
	}
	text, ok := strings.CutPrefix(text, ".")
	if !ok {
		return nil
	}
	is, _ := live.(map[string]any)       //nolint:errcheck // anything else has no fields
	ours, _ := rendered.(map[string]any) //nolint:errcheck // as above
	var out [][]string
	for i := 1; i <= len(text); i++ {
		if i < len(text) && text[i] != '.' && text[i] != '[' {
			continue
		}
		name := text[:i]
		if is[name] != nil || ours[name] != nil {
			out = append(out, k.read(text[i:], append(slices.Clone(at), "f:"+name), is[name], ours[name])...)
		}
	}
	return out
}

// listEntry reads the brackets that text begins with: the keys of a list entry,
// such as [name="shop"], or its value, such as [="a"]. It returns them as a key
// of managed fields, and the text behind them.
func listEntry(text string) (key, after string, ok bool) {
	keys := map[string]any{}
	for rest := text[1:]; ; {
		name, raw, found := strings.Cut(rest, "=")
		name = strings.TrimSpace(name)
		_, twice := keys[name]
		if !found || twice || strings.ContainsAny(name, `[]",`) {
			return "", "", false
		}
		v, behind, ok := literal(strings.TrimSpace(raw))
		if !ok {
			return "", "", false
		}
		behind = strings.TrimSpace(behind)
		if name == "" {
			if len(keys) > 0 || !strings.HasPrefix(behind, "]") {
				return "", "", false
			}
			return entryKey("v:", v), behind[1:], true
		}
		keys[name] = v
		switch {
		case strings.HasPrefix(behind, "]"):
			return entryKey("k:", keys), behind[1:], true
		case strings.HasPrefix(behind, ","):
			rest = behind[1:]
		default:
			return "", "", false
		}
	}
}

// literal reads the text in quotes, the number or the boolean that raw begins
// with.
func literal(raw string) (v any, after string, ok bool) {
	if strings.HasPrefix(raw, `"`) {
		quoted, err := strconv.QuotedPrefix(raw)
		if err != nil {
			return nil, "", false
		}
		text, err := strconv.Unquote(quoted)
		return text, raw[len(quoted):], err == nil
	}
	end := strings.IndexAny(raw, ",]")
	if end < 0 {
		return nil, "", false
	}
	word := strings.TrimSpace(raw[:end])
	if n, err := strconv.ParseInt(word, 10, 64); err == nil {
		return n, raw[end:], true
	}
	if json.Unmarshal([]byte(word), &v) != nil {
		return nil, "", false
	}
	switch v.(type) {
	case float64, bool:
		return v, raw[end:], true
	}
	return nil, "", false
}

// entryKey returns the key of managed fields for the keys or the value of a
// list entry.
func entryKey(kind string, v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return kind
	}
	return kind + string(raw)
}

// entry returns the key under which the entry that want names is found in both
// lists. ok is false when none of them has it, or when more than one could be
// meant.
func (k *keeper) entry(at []string, want string, live, rendered []any) (key string, ok bool) {
	is := entriesOf(live, want)
	if len(is) > 1 {
		return "", false
	}
	key = want
	if len(is) == 1 {
		if held, ok := heldKey(setAt(k.held, at), is[0]); ok {
			key = held
		}
	}
	ours := entriesOf(rendered, key)
	if len(ours) > 1 {
		return "", false
	}
	if len(ours) == 0 {
		found, ok := k.complete(at, key, rendered)
		if !ok {
			return "", false
		}
		if found {
			return key, true
		}
	}
	return key, len(is)+len(ours) > 0
}

// complete looks for a rendered entry that leaves out some of the keys, because
// the API server fills them in, and sets them. Which ones it filled in says the
// field set of the runtimes. ok is false when it does not say so.
func (k *keeper) complete(at []string, key string, rendered []any) (found, ok bool) {
	want := listKeys(key)
	for _, e := range rendered {
		entry, isObject := e.(map[string]any)
		if !isObject || want == nil || !k.fits(entry, want) {
			continue
		}
		var candidates []string
		for held := range setAt(k.ours, at) {
			if keys := listKeys(held); keys != nil && k.fits(entry, keys) {
				candidates = append(candidates, held)
			}
		}
		if len(candidates) != 1 {
			return false, false
		}
		if !same(listKeys(candidates[0]), want) {
			continue
		}
		if found {
			return false, false
		}
		f := filled{path: append(slices.Clone(at), key)}
		for name, v := range want {
			if entry[name] == nil {
				entry[name] = v
				f.names = append(f.names, name)
			}
		}
		k.filled = append(k.filled, f)
		found = true
	}
	return found, true
}

// fits reports whether the entry has no other value for any of the keys, and
// has one of them.
func (k *keeper) fits(entry, keys map[string]any) bool {
	has := false
	for name, v := range keys {
		have := entry[name]
		if name == "protocol" && !k.custom {
			have = protocol(entry)
		}
		if have == nil {
			continue
		}
		if !same(have, v) {
			return false
		}
		has = has || entry[name] != nil
	}
	return has
}

// entriesOf returns the entries of list that a key of managed fields names.
func entriesOf(list []any, key string) []any {
	var out []any
	named := matcher(key)
	for _, e := range list {
		if named(e) {
			out = append(out, e)
		}
	}
	return out
}

// entryOf returns the entry of list that key names, or nil.
func entryOf(list []any, key string) any {
	if i := indexOf(list, key); i >= 0 {
		return list[i]
	}
	return nil
}

func indexOf(list []any, key string) int {
	return slices.IndexFunc(list, matcher(key))
}

// matcher returns what tells whether a key of managed fields names an entry. A
// protocol that is not set is TCP, the only list key the API server defaults in
// its own kinds.
func matcher(key string) func(e any) bool {
	if raw, ok := strings.CutPrefix(key, "v:"); ok {
		var v any
		if json.Unmarshal([]byte(raw), &v) != nil {
			return func(any) bool { return false }
		}
		return func(e any) bool { return same(e, v) }
	}
	want := listKeys(key)
	return func(e any) bool {
		entry, _ := e.(map[string]any) //nolint:errcheck // what is no object has no keys
		for name, v := range want {
			have := entry[name]
			if name == "protocol" {
				have = protocol(e)
			}
			if !same(have, v) {
				return false
			}
		}
		return len(want) > 0
	}
}

// heldKey returns the key under which a field set has the list entry e. All keys
// of one list have the same names, so one of them tells which.
func heldKey(set map[string]any, e any) (string, bool) {
	for key := range set {
		var own string
		if names := listKeys(key); names != nil {
			for name := range names {
				if names[name] = value(e, []string{name}); name == "protocol" {
					names[name] = protocol(e)
				}
			}
			own = entryKey("k:", names)
		} else if strings.HasPrefix(key, "v:") {
			own = entryKey("v:", e)
		} else {
			continue
		}
		_, ok := set[own]
		return own, ok
	}
	return "", false
}

// uniform writes the keys of list entries in a field set as entryKey does, so
// that one can be looked up.
func uniform(set map[string]any) map[string]any {
	out := make(map[string]any, len(set))
	for key, v := range set {
		if keys := listKeys(key); keys != nil {
			key = entryKey("k:", keys)
		} else if raw, ok := strings.CutPrefix(key, "v:"); ok {
			var v any
			if json.Unmarshal([]byte(raw), &v) == nil {
				key = entryKey("v:", v)
			}
		}
		if next, ok := v.(map[string]any); ok {
			v = uniform(next)
		}
		out[key] = v
	}
	return out
}

// below returns the field set one key further down, and nil when nothing is
// held there.
func below(set map[string]any, key string) map[string]any {
	next, _ := set[key].(map[string]any) //nolint:errcheck // a field set has only field sets
	return next
}

func setAt(set map[string]any, path []string) map[string]any {
	for _, key := range path {
		set = below(set, key)
	}
	return set
}

// at returns what stands at path below v, or nil.
func at(v any, path []string) any {
	for _, key := range path {
		if name, ok := strings.CutPrefix(key, "f:"); ok {
			v = value(v, []string{name})
			continue
		}
		list, _ := v.([]any) //nolint:errcheck // anything else has no entries
		v = entryOf(list, key)
	}
	return v
}

// keep returns the object to apply with the field at path as the cluster has
// it, or without it when it has none there or another program holds it.
func (k *keeper) keep(apply any, path []string) any {
	if k.names(path) {
		return apply // the key of an entry is the same on both sides
	}
	live := at(k.live, path)
	if live != nil && k.dropped(path) {
		return apply
	}
	if whole := k.wholeOfOther(path); whole != nil {
		return without(apply, whole)
	}
	if live == nil {
		for i := 1; i < len(path)-1; i++ {
			if !strings.HasPrefix(path[i], "f:") && at(k.live, path[:i+1]) == nil {
				return apply // a new entry is as rendered
			}
		}
		return without(apply, path)
	}
	live = runtime.DeepCopyJSONValue(live)
	if others := setAt(k.others, path); others != nil {
		held := setAt(k.held, path)
		if !k.known {
			held = nil
		}
		last := path[len(path)-1]
		if strings.HasPrefix(last, "f:") {
			live = leave(live, others, held)
		} else {
			live = leaveEntry(live, last, others, held)
		}
	}
	if live == nil {
		return without(apply, path)
	}
	return k.with(apply, path, 0, live)
}

// names reports whether path is a key of the list entry that it is in.
func (k *keeper) names(path []string) bool {
	if len(path) < 2 {
		return false
	}
	name, ok := strings.CutPrefix(path[len(path)-1], "f:")
	_, isKey := listKeys(path[len(path)-2])[name]
	return ok && isKey
}

// dropped reports whether path is in a list entry that the render no longer
// has and that only the OPM runtimes hold, and no line names the rest of it. It
// goes as a whole: a container with nothing but its name and its image would be
// another one.
func (k *keeper) dropped(path []string) bool {
	for i := 1; i < len(path)-1; i++ {
		entry := path[:i+1]
		if strings.HasPrefix(path[i], "f:") || at(k.rendered, entry) != nil {
			continue
		}
		ours, foreign := setAt(k.ours, entry), setAt(k.foreign, entry)
		if ours == nil || !itself(ours) || (foreign != nil && itself(foreign)) {
			continue
		}
		for key := range ours {
			field := append(slices.Clone(entry), key)
			if key != "." && !k.names(field) && !slices.ContainsFunc(k.named, func(p []string) bool { return slices.Equal(p, field) }) {
				return true
			}
		}
	}
	return false
}

// wholeOfOther returns the path of the map around path that another program
// holds as a whole, such as a node selector, when the render has nothing else
// in it. Sending one key would take all of it from that program.
func (k *keeper) wholeOfOther(path []string) []string {
	if !k.known || setAt(k.held, path) != nil {
		return nil
	}
	for i := 1; i < len(path); i++ {
		around := path[:i]
		if set := setAt(k.others, around); set == nil || len(set) > 0 {
			continue
		}
		rendered := at(k.rendered, around)
		fields, isMap := rendered.(map[string]any)
		if rendered != nil && !isMap {
			return nil
		}
		for name := range fields {
			if !slices.ContainsFunc(k.named, func(p []string) bool {
				return slices.Equal(p, append(slices.Clone(around), "f:"+name))
			}) {
				return nil
			}
		}
		return around
	}
	return nil
}

// leave returns what of the live value v is applied: not what others hold, and
// not what nobody holds, such as a default, when held says so. It is nil when
// nothing is left.
func leave(v any, others, held map[string]any) any {
	if len(others) == 0 {
		return nil
	}
	switch v := v.(type) {
	case map[string]any:
		if len(v) == 0 {
			return v
		}
		for name, child := range v {
			key := "f:" + name
			if set := below(others, key); set != nil {
				child = leave(child, set, below(held, key))
			} else if len(held) > 0 && below(held, key) == nil {
				child = nil
			}
			if v[name] = child; child == nil {
				delete(v, name)
			}
		}
		if len(v) == 0 {
			return nil
		}
		return v
	case []any:
		if len(v) == 0 {
			return v
		}
		var out []any
		for _, e := range v {
			if key, ok := heldKey(others, e); ok {
				e = leaveEntry(e, key, below(others, key), below(held, key))
			}
			if e != nil {
				out = append(out, e)
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	}
	return v
}

// leaveEntry is leave for a list entry, which keeps its keys as long as
// something of it is applied.
func leaveEntry(e any, key string, others, held map[string]any) any {
	if len(others) == 0 {
		return nil
	}
	keys := map[string]any{}
	for name := range listKeys(key) {
		if v := value(e, []string{name}); v != nil {
			keys[name] = v
		}
	}
	left, _ := leave(e, others, held).(map[string]any) //nolint:errcheck // nothing is left
	rest := false
	for name := range left {
		_, isKey := keys[name]
		rest = rest || !isKey
	}
	if !rest && itself(others) {
		return nil
	}
	if left == nil {
		left = map[string]any{}
	}
	maps.Copy(left, keys)
	return left
}

// with returns node with v at path[i:], and creates what is missing above it.
func (k *keeper) with(node any, path []string, i int, v any) any {
	if i == len(path) {
		return v
	}
	if name, ok := strings.CutPrefix(path[i], "f:"); ok {
		fields, _ := node.(map[string]any) //nolint:errcheck // what is no object is replaced, as it is in the cluster
		if fields == nil {
			fields = map[string]any{}
		}
		fields[name] = k.with(fields[name], path, i+1, v)
		return fields
	}
	list, _ := node.([]any) //nolint:errcheck // as above
	index := indexOf(list, path[i])
	if index < 0 {
		index = k.place(list, path[:i+1])
		list = slices.Insert(list, index, k.newEntry(path[:i+1]))
	}
	list[index] = k.with(list[index], path, i+1, v)
	return list
}

// place returns where in list the live entry at path belongs: behind the entry
// that it follows in the cluster, or else before the one that follows it. The
// order counts, such as the one of init containers.
func (k *keeper) place(list []any, path []string) int {
	live, _ := at(k.live, path[:len(path)-1]).([]any) //nolint:errcheck // without a live list there is no order
	index := indexOf(live, path[len(path)-1])
	set := setAt(k.held, path[:len(path)-1])
	in := func(e any) int {
		if key, ok := heldKey(set, e); ok {
			return indexOf(list, key)
		}
		return slices.IndexFunc(list, func(o any) bool { return same(o, e) })
	}
	for i := index - 1; i >= 0; i-- {
		if j := in(live[i]); j >= 0 {
			return j + 1
		}
	}
	for i := index + 1; i > 0 && i < len(live); i++ {
		if j := in(live[i]); j >= 0 {
			return j
		}
	}
	return len(list)
}

// newEntry returns the entry that the render does not have, with its keys
// only. Where no field set says which the keys are, it is the whole live entry.
func (k *keeper) newEntry(path []string) any {
	last := path[len(path)-1]
	if keys := listKeys(last); keys != nil && below(setAt(k.held, path[:len(path)-1]), last) != nil {
		return keys
	}
	return runtime.DeepCopyJSONValue(at(k.live, path))
}

// without returns node without what stands at path. A list goes away with its
// last entry, since an empty one would be a field of its own.
func without(node any, path []string) any {
	key := path[0]
	if name, ok := strings.CutPrefix(key, "f:"); ok {
		fields, _ := node.(map[string]any) //nolint:errcheck // nothing stands below anything else
		if _, set := fields[name]; !set {
			return node
		}
		if len(path) == 1 {
			delete(fields, name)
			return node
		}
		if fields[name] = without(fields[name], path[1:]); fields[name] == nil {
			delete(fields, name)
		}
		return node
	}
	list, _ := node.([]any) //nolint:errcheck // as above
	i := indexOf(list, key)
	if i < 0 {
		return node
	}
	if len(path) > 1 {
		list[i] = without(list[i], path[1:])
		return list
	}
	if list = slices.Delete(list, i, i+1); len(list) == 0 {
		return nil
	}
	return list
}

// differs reports whether the live value at path is not the rendered one.
func (k *keeper) differs(path []string) bool {
	held := k.held
	if !k.known {
		held = map[string]any{}
	}
	quantity := false
	for _, key := range path {
		held = heldBelow(held, key)
		quantity = quantity || quantities[key]
	}
	rendered, live := at(k.rendered, path), at(k.live, path)
	if last := path[len(path)-1]; strings.HasPrefix(last, "k:") {
		return entryDiffers(rendered, live, last, held)
	}
	return differs(rendered, live, held, quantity)
}

// quantities are the fields whose values are amounts, which can be written in
// several ways.
var quantities = map[string]bool{"f:limits": true, "f:requests": true, "f:sizeLimit": true, "f:hard": true, "f:capacity": true}

// heldBelow is below for a field set that stands for all that is below it when
// it is empty.
func heldBelow(held map[string]any, key string) map[string]any {
	if held != nil && len(held) == 0 {
		return held
	}
	return below(held, key)
}

// differs compares a rendered and a live value. held is the field set there:
// nil when nobody holds anything, and empty when all of it is held.
func differs(rendered, live any, held map[string]any, quantity bool) bool {
	if live == nil {
		return !empty(rendered)
	}
	if rendered == nil {
		return held != nil
	}
	switch r := rendered.(type) {
	case map[string]any:
		l, ok := live.(map[string]any)
		if !ok {
			return true
		}
		for name := range r {
			if differs(r[name], l[name], heldBelow(held, "f:"+name), quantity || quantities["f:"+name]) {
				return true
			}
		}
		for name := range l {
			if r[name] == nil && differs(nil, l[name], heldBelow(held, "f:"+name), false) {
				return true
			}
		}
		return false
	case []any:
		l, ok := live.([]any)
		return !ok || listDiffers(r, l, held)
	}
	return !same(rendered, live) && (!quantity || !sameAmount(rendered, live))
}

func listDiffers(rendered, live []any, held map[string]any) bool {
	keyed := false
	for key := range held {
		if key == "." || strings.HasPrefix(key, "f:") {
			continue
		}
		keyed = true
		if entryDiffers(entryOf(rendered, key), entryOf(live, key), key, below(held, key)) {
			return true
		}
	}
	if keyed {
		return slices.ContainsFunc(rendered, func(e any) bool {
			_, ok := heldKey(held, e)
			return !ok
		})
	}
	if len(rendered) != len(live) {
		return true
	}
	for i := range rendered {
		if differs(rendered[i], live[i], map[string]any{}, false) {
			return true
		}
	}
	return false
}

// entryDiffers compares a list entry without its keys, by which it was found.
func entryDiffers(rendered, live any, key string, held map[string]any) bool {
	if rendered == nil || live == nil {
		return (rendered != nil) != (live != nil)
	}
	r, isObject := rendered.(map[string]any)
	l, alsoObject := live.(map[string]any)
	if !isObject || !alsoObject {
		return !same(rendered, live)
	}
	r, l = maps.Clone(r), maps.Clone(l)
	for name := range listKeys(key) {
		delete(r, name)
		delete(l, name)
	}
	return differs(r, l, held, false)
}

// empty reports whether the API server stores a rendered value as nothing.
func empty(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case map[string]any:
		return len(v) == 0
	case []any:
		return len(v) == 0
	}
	return false
}

func sameAmount(a, b any) bool {
	x, errX := resource.ParseQuantity(fmt.Sprint(a))
	y, errY := resource.ParseQuantity(fmt.Sprint(b))
	return errX == nil && errY == nil && x.Cmp(y) == 0
}
