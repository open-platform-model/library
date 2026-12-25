package disks

import (
	"fmt"
	"slices"
	"strings"
)

// Message words the refusal of the moves of one apply, "" for none. It names
// for each volume the app, the volume, the claim that holds the data and the
// claim the new version would start empty, then what to do. The command that
// deletes the old claims stands last and says that the data goes with them.
func Message(moves []Move) string {
	if len(moves) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("refused: the new version would start on an empty disk while the data stays on another claim. Nothing was changed.")
	for _, m := range moves {
		app := m.Instance
		if app == "" {
			app = m.StatefulSet
		}
		fmt.Fprintf(&b, "\napp %s, volume %s of StatefulSet %s/%s: the data is on claim %s (%s), and the new version would start claim %s empty.",
			app, m.Volume, m.Namespace, m.StatefulSet, m.Today, m.Source.words(), m.New)
		if m.MissingRight != "" {
			fmt.Fprintf(&b, " OPM could not read every claim of this volume; the missing right: %s.", m.MissingRight)
		}
	}
	b.WriteString("\nTo keep the data, move the disk to the new claim first: see the docs page \"Move to catalog 5\".")
	what := "the old claim"
	if len(moves) > 1 {
		what = "the old claims"
	}
	running := slices.ContainsFunc(moves, func(m Move) bool { return m.Source == FromStatefulSet })
	if running {
		fmt.Fprintf(&b, "\nOnly when the data is not needed, stop the app and delete %s. The data goes with it:\n", what)
	} else {
		fmt.Fprintf(&b, "\nOnly when the data is not needed, delete %s. The data goes with it:\n", what)
	}
	b.WriteString(strings.Join(commands(moves), " && "))
	return b.String()
}

// words says why a claim is taken to hold the data.
func (s Source) words() string {
	switch s {
	case FromStatefulSet:
		return "the running StatefulSet uses it"
	case FromClaimTemplateName:
		return "it is the claim of the first copy"
	case FromCatalog4Name:
		return "it has the name catalog 4 gave it"
	default:
		return "it carries the labels of this volume"
	}
}

// commands are the kubectl calls that drop the old disks: in each namespace
// the running StatefulSets first, because a claim in use is not removed, then
// the claims.
func commands(moves []Move) []string {
	var namespaces []string
	sets, claims := map[string][]string{}, map[string][]string{}
	add := func(list []string, name string) []string {
		if slices.Contains(list, name) {
			return list
		}
		return append(list, name)
	}
	for _, m := range moves {
		namespaces = add(namespaces, m.Namespace)
		if m.Source == FromStatefulSet {
			sets[m.Namespace] = add(sets[m.Namespace], m.StatefulSet)
		}
		claims[m.Namespace] = add(claims[m.Namespace], m.Today)
	}
	var out []string
	for _, ns := range namespaces {
		flag := ""
		if ns != "" {
			flag = " -n " + ns
		}
		if len(sets[ns]) > 0 {
			out = append(out, "kubectl delete statefulset "+strings.Join(sets[ns], " ")+flag)
		}
		out = append(out, "kubectl delete pvc "+strings.Join(claims[ns], " ")+flag)
	}
	return out
}
