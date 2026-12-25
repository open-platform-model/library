package disks

import (
	"fmt"
	"slices"
	"strings"
)

// Message words the refusal of the moves of one apply, "" for none. It names
// for each volume the app, the volume, the claim that holds the data and the
// claim the new version would mount, then what to do. Of a new claim that
// exists it says that nobody checked what is on it, and it never says to
// delete that claim. The command that deletes the old claims stands last and
// says that the data goes with them.
func Message(moves []Move) string {
	if len(moves) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("refused: the new version would start on another disk than the one that holds the data. Nothing was changed.")
	for _, m := range moves {
		b.WriteString("\n" + m.line())
		if m.MissingRight != "" {
			fmt.Fprintf(&b, " OPM could not read every claim of this volume; the missing right: %s.", m.MissingRight)
		}
	}
	b.WriteString("\nTo keep the data, move the disk to the new claim first: see the docs page \"Move to catalog 5\".")
	if slices.ContainsFunc(moves, func(m Move) bool { return m.NewExists }) {
		b.WriteString(" A new claim that exists already is in the way of that move: check what is on it first." +
			" Do not only delete the StatefulSet, because the app then starts on that claim.")
	}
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

// line says what one move would do.
func (m Move) line() string {
	app := m.Instance
	if app == "" {
		app = m.StatefulSet
	}
	head := fmt.Sprintf("app %s, volume %s of StatefulSet %s/%s: ", app, m.Volume, m.Namespace, m.StatefulSet)
	switch {
	case m.NewExists:
		return head + fmt.Sprintf("the app runs on claim %s today, and the new version would use claim %s, "+
			"another disk that exists already. Nobody checked what is on it.", m.Today, m.New)
	case m.NewUnread:
		return head + fmt.Sprintf("the data is on claim %s (%s), and the new version would use claim %s, "+
			"which OPM could not check.", m.Today, m.Source.words(), m.New)
	default:
		return head + fmt.Sprintf("the data is on claim %s (%s), and the new version would start claim %s empty.",
			m.Today, m.Source.words(), m.New)
	}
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
