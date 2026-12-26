package disks

import (
	"fmt"
	"slices"
	"strings"

	"github.com/open-platform-model/library/opm/k8s/labels"
)

// Message words the refusal of the moves of one apply, "" for none. It names
// for each volume the app, the volume, the claim that holds the data and the
// claim the new version would mount, then what to do. Of a new claim that
// exists it says that nobody checked what is on it, and it never says to
// delete that claim. When no live StatefulSet uses the old claim and the new
// one exists or could not be read, it gives the command that takes the
// instance label from the old claim, for data the user copied. The commands
// that delete old claims stand last, one line for each claim, after saying
// that the data goes with them. There is one only for a claim that carries the
// instance label. Before the first command it says that kubectl picks its
// cluster itself.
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
		if !m.TodayLabelled {
			fmt.Fprintf(&b, " OPM gives no command that deletes claim %s: it did not find the label of this instance on it.", m.Today)
			if m.MissingRight == "" {
				fmt.Fprintf(&b, " If you delete the StatefulSet and apply again, the data stays on claim %s and "+
					"the app starts without it.", m.Today)
			}
		}
	}
	b.WriteString("\nTo keep the data, move the disk to the new claim first: see the docs page \"Move to catalog 5\".")
	if slices.ContainsFunc(moves, func(m Move) bool { return m.NewExists }) {
		b.WriteString(" A new claim that exists already is in the way of that move: check what is on it first.")
	}
	const cluster = "\nkubectl uses its own current context: check that it is this cluster before you run a command below."
	copied := commands(moves, Move.copied, func(m Move) string {
		return "kubectl label pvc " + m.Today + m.flag() + " " + labels.ModuleInstanceName + "-"
	})
	deletes := commands(moves, func(m Move) bool { return m.TodayLabelled }, func(m Move) string {
		line := "kubectl delete pvc " + m.Today + m.flag()
		if m.Source != FromStatefulSet {
			return line
		}
		// A claim in use is not removed.
		return "kubectl delete statefulset " + m.StatefulSet + m.flag() + " --ignore-not-found && " + line
	})
	if len(copied)+len(deletes) > 0 {
		b.WriteString(cluster)
	}
	if len(copied) > 0 {
		b.WriteString("\nWhen you copied the data to the new claim yourself, take the label from the old disk. Nothing is deleted:\n")
		b.WriteString(strings.Join(copied, "\n"))
	}
	if len(deletes) > 0 {
		stop := ""
		if slices.ContainsFunc(moves, func(m Move) bool { return m.TodayLabelled && m.Source == FromStatefulSet }) {
			stop = "stop the app and "
		}
		fmt.Fprintf(&b, "\nOnly when the data of a volume is not needed, %sdelete its old claim. The data goes with it. "+
			"One line for each claim:\n", stop)
		b.WriteString(strings.Join(deletes, "\n"))
	}
	return b.String()
}

// copied reports whether both disks of a stopped app are or can be there, so
// that the user may have copied the data already.
func (m Move) copied() bool {
	return m.Source != FromStatefulSet && (m.NewExists || m.NewUnread) && !m.NewUnlabelled && m.TodayLabelled
}

// flag is the namespace argument of kubectl.
func (m Move) flag() string {
	if m.Namespace == "" {
		return ""
	}
	return " -n " + m.Namespace
}

// commands are the command lines of the moves that want one, each once.
func commands(moves []Move, wanted func(Move) bool, line func(Move) string) []string {
	var out []string
	for _, m := range moves {
		if wanted(m) && !slices.Contains(out, line(m)) {
			out = append(out, line(m))
		}
	}
	return out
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
		var both string
		if m.Source == FromStatefulSet {
			both = fmt.Sprintf("the app uses claim %s today, and the new version would use claim %s, "+
				"another disk that exists already.", m.Today, m.New)
		} else {
			both = fmt.Sprintf("two disks exist. By what OPM can see, claim %s holds the data (%s), and the new version would use claim %s.",
				m.Today, m.Source.words(), m.New)
		}
		both += " Nobody checked what is on " + m.New + "."
		if m.NewUnlabelled {
			both += " It does not carry the label of this instance, so it can belong to another app."
		}
		return head + both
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
		return "the StatefulSet in the cluster uses it"
	case FromClaimTemplateName:
		return "it is the claim of the first copy"
	case FromCatalog4Name:
		return "it has the name catalog 4 gave it"
	default:
		return "it carries the labels of this volume"
	}
}
