package registration_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-platform-model/library/opm/catalog"
	"github.com/open-platform-model/library/opm/module"
	"github.com/open-platform-model/library/opm/platform"
	"github.com/open-platform-model/library/opm/registration"
)

const (
	backup   = "opmodel.dev/catalogs/opm/traits/backup@v4"
	restore  = "opmodel.dev/catalogs/opm/traits/restore@v4"
	k8up     = "opmodel.dev/catalogs/k8up@v1"
	velero   = "opmodel.dev/catalogs/velero@v2"
	coreDep  = "opmodel.dev/core@v1"
	opmDepV4 = "opmodel.dev/catalogs/opm@v4"
	opmDepV5 = "opmodel.dev/catalogs/opm@v5"
	opmDepV6 = "opmodel.dev/catalogs/opm@v6"
)

var epoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// repeats is how often a determinism test repeats one judgement: map order
// varies per call, so one call proves nothing.
const repeats = 200

func modFile(path string, deps map[string]string) []byte {
	var out strings.Builder
	fmt.Fprintf(&out, "module: %q\nlanguage: version: \"v0.17.0\"\ndeps: {\n", path)
	for _, dep := range slices.Sorted(maps.Keys(deps)) {
		fmt.Fprintf(&out, "\t%q: v: %q\n", dep, deps[dep])
	}
	out.WriteString("}\n")
	return []byte(out.String())
}

// providerCatalog is a catalog implementing the contracts with provider
// fulfilment, whose committed module file requires deps.
func providerCatalog(t *testing.T, deps map[string]string, contracts ...string) *catalog.Catalog {
	t.Helper()
	var body strings.Builder
	body.WriteString(`kind: "Catalog"
metadata: {modulePath: "` + k8up + `", version: "1.0.0", fqn: "` + k8up + `"}
#transformers: "opmodel.dev/catalogs/k8up/transformers/schedule@1.0.0": requiredTraits: {
`)
	for _, c := range contracts {
		fmt.Fprintf(&body, "\t%q: fulfilment: \"provider\"\n", c)
	}
	body.WriteString("}\n")
	v := cuecontext.New().CompileString(body.String())
	require.NoError(t, v.Err())
	cat, err := catalog.NewCatalogFromValue(v)
	require.NoError(t, err)
	const root = "/synthetic/catalog"
	cat.Source = &module.Source{Root: root, Overlay: map[string][]byte{
		filepath.Join(root, "cue.mod", "module.cue"): modFile(k8up, deps),
	}}
	return cat
}

// platformProviding is a built platform whose inventory counts the given
// providers: registry key to the contracts that entry provides.
func platformProviding(t *testing.T, byEntry map[string][]string) *platform.Platform {
	t.Helper()
	providedBy := map[string][]string{}
	for _, key := range slices.Sorted(maps.Keys(byEntry)) {
		for _, contract := range byEntry[key] {
			providedBy[contract] = append(providedBy[contract], strconv.Quote(key))
		}
	}
	var lines strings.Builder
	for _, contract := range slices.Sorted(maps.Keys(providedBy)) {
		fmt.Fprintf(&lines, "%q: [%s]\n", contract, strings.Join(providedBy[contract], ", "))
	}
	return platformFrom(t, `kind: "Platform"
type: "kubernetes"
metadata: name: "cluster"
#contracts: {
	providedBy: {`+lines.String()+`}
	definedBy: {}
	requiredBy: {}
	unfulfilled: []
	overSubscribed: []
	comparable: []
	fulfilled: true
	routable: true
	discriminated: true
}
`)
}

func platformFrom(t *testing.T, src string) *platform.Platform {
	t.Helper()
	v := cuecontext.New().CompileString(src)
	require.NoError(t, v.Err())
	p, err := platform.NewPlatformFromValue(v)
	require.NoError(t, err)
	return p
}

func claim(name string, provides ...string) registration.Claim {
	return registration.Claim{Name: name, Catalog: k8up, Version: "1.0.0", Provides: provides, Created: epoch}
}

// input is a claim that passes every rule.
func input(t *testing.T) registration.Input {
	t.Helper()
	return registration.Input{
		Claim:        claim("team-b.k8up", backup),
		Catalog:      providerCatalog(t, nil, backup),
		Platform:     platformProviding(t, nil),
		Requirements: map[string]string{coreDep: "v1.0.0"},
	}
}

func judge(t *testing.T, in registration.Input) registration.Verdict {
	t.Helper()
	v, err := registration.Judge(in)
	require.NoError(t, err)
	return v
}

var accepted = registration.Verdict{Accepted: true}

func refused(reason registration.Reason, message string) registration.Verdict {
	return registration.Verdict{Reason: reason, Message: message}
}

func TestJudge_Accepted(t *testing.T) {
	assert.Equal(t, accepted, judge(t, input(t)))
}

func TestJudge_ProvidesMismatch(t *testing.T) {
	in := input(t)
	in.Catalog = providerCatalog(t, nil, restore, backup)
	want := refused(registration.ReasonProvidesMismatch,
		"Claim lists provider contracts ["+backup+"] but the catalog implements ["+backup+", "+restore+
			"]; acceptance requires them to match exactly")
	assert.Equal(t, want, judge(t, in))

	got, isRefused := registration.ProvidesRefusal(in.Claim, in.Catalog)
	assert.True(t, isRefused)
	assert.Equal(t, want, got)

	// Order is not part of the comparison, and the claim is not reordered.
	listed := claim("team-b.k8up", restore, backup)
	_, isRefused = registration.ProvidesRefusal(listed, in.Catalog)
	assert.False(t, isRefused)
	assert.Equal(t, []string{restore, backup}, listed.Provides)
}

func TestJudge_ProvidesUnderivable(t *testing.T) {
	v := cuecontext.New().CompileString(`kind: "Catalog"
metadata: {modulePath: "` + k8up + `", version: "1.0.0"}
provides: "nope"`)
	require.NoError(t, v.Err())
	cat, err := catalog.NewCatalogFromValue(v)
	require.NoError(t, err)

	got, isRefused := registration.ProvidesRefusal(claim("a"), cat)
	require.True(t, isRefused)
	assert.Equal(t, registration.ReasonProvidesMismatch, got.Reason)
	assert.Contains(t, got.Message, "Claimed catalog's provider contracts could not be derived: ")
}

func twoMajors() map[string]string {
	return map[string]string{coreDep: "v1.0.0", opmDepV4: "v4.2.0", opmDepV5: "v5.0.0"}
}

func TestJudge_BuildCompatibility(t *testing.T) {
	refusal := func(qualified, want, got, why, base string) registration.Verdict {
		return refused(registration.ReasonBuildIncompatible, fmt.Sprintf(
			"Claimed catalog requires %s at %q but the platform resolved %q: %s. "+
				"The comparison is conservative: a cue.mod requirement records what the provider was tidied "+
				"against, not what it uses, so lowering the requirement on %s is the author's fix.",
			qualified, want, got, why, base))
	}
	const newer = "a provider cannot require a newer build than the platform it runs in"
	const otherMajor = "majors are not comparable, so the requirement is refused without comparing versions"

	cases := []struct {
		name     string
		requires map[string]string
		platform map[string]string
		want     registration.Verdict
	}{
		{"newer within the major", map[string]string{coreDep: "v1.1.0"}, twoMajors(),
			refusal(coreDep, "v1.1.0", "v1.0.0", newer, "opmodel.dev/core")},
		{"another major, lower version", map[string]string{"opmodel.dev/core@v0": "v0.9.0"}, twoMajors(),
			refusal("opmodel.dev/core@v0", "v0.9.0", coreDep+" at v1.0.0", otherMajor, "opmodel.dev/core")},
		{"equal", map[string]string{coreDep: "v1.0.0"}, twoMajors(), accepted},
		{"older prerelease", map[string]string{coreDep: "v1.0.0-alpha.1"}, twoMajors(), accepted},
		{"a module the platform does not carry",
			map[string]string{"opmodel.dev/catalogs/unrelated@v1": "v1.9.0"}, twoMajors(), accepted},
		{"outside the OPM namespace", map[string]string{"cue.dev/x/k8s.io@v0": "v0.12.0"},
			map[string]string{"cue.dev/x/k8s.io@v0": "v0.11.0"}, accepted},
		{"the testing namespace is compared", map[string]string{"testing.opmodel.dev/x@v0": "v0.2.0"},
			map[string]string{"testing.opmodel.dev/x@v0": "v0.1.0"},
			refusal("testing.opmodel.dev/x@v0", "v0.2.0", "v0.1.0", newer, "testing.opmodel.dev/x")},
		{"own major beside another", map[string]string{opmDepV4: "v4.1.0"}, twoMajors(), accepted},
		{"newer than its own major", map[string]string{opmDepV5: "v5.1.0"}, twoMajors(),
			refusal(opmDepV5, "v5.1.0", "v5.0.0", newer, "opmodel.dev/catalogs/opm")},
		{"a third major names every resolved one", map[string]string{opmDepV6: "v6.0.0"}, twoMajors(),
			refusal(opmDepV6, "v6.0.0", opmDepV4+" at v4.2.0, "+opmDepV5+" at v5.0.0", otherMajor,
				"opmodel.dev/catalogs/opm")},
		{"an unversioned platform major is named by path", map[string]string{opmDepV6: "v6.0.0"},
			map[string]string{opmDepV4: "v4.2.0", opmDepV5: ""},
			refusal(opmDepV6, "v6.0.0", opmDepV4+" at v4.2.0, "+opmDepV5, otherMajor, "opmodel.dev/catalogs/opm")},
		{"no version to compare on the platform", map[string]string{coreDep: "v1.1.0"},
			map[string]string{coreDep: ""}, accepted},
		{"the first path in order is reported",
			map[string]string{coreDep: "v1.1.0", opmDepV4: "v4.9.0"}, twoMajors(),
			refusal(opmDepV4, "v4.9.0", "v4.2.0", newer, "opmodel.dev/catalogs/opm")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := input(t)
			in.Catalog = providerCatalog(t, tc.requires, backup)
			in.Requirements = tc.platform
			for range repeats {
				require.Equal(t, tc.want, judge(t, in))
			}
		})
	}
}

func TestJudge_UnreadableRequirements(t *testing.T) {
	in := input(t)
	in.Catalog.Source = nil
	got := judge(t, in)
	assert.Equal(t, registration.ReasonBuildIncompatible, got.Reason)
	assert.Contains(t, got.Message, "Claimed catalog's committed requirements could not be read: ")
}

func TestJudge_DuplicateClaim(t *testing.T) {
	other := func(name string, created time.Time, edit func(*registration.Claim)) registration.Claim {
		c := claim(name, restore)
		c.Created = created
		if edit != nil {
			edit(&c)
		}
		return c
	}
	before, after := epoch.Add(-time.Hour), epoch.Add(time.Hour)
	holds := func(name string) registration.Verdict {
		return refused(registration.ReasonDuplicateClaim,
			"Claim "+name+" already holds provider catalog "+k8up+"; remove one of the two claims")
	}
	elsewhere := func(c *registration.Claim) { c.Catalog = velero }

	cases := []struct {
		name    string
		created time.Time
		others  []registration.Claim
		want    registration.Verdict
	}{
		{"an older claim holds", epoch, []registration.Claim{other("z", before, nil)}, holds("z")},
		{"a younger claim does not", epoch, []registration.Claim{other("a", after, nil)}, accepted},
		{"a tie goes to the lower name", epoch, []registration.Claim{other("a", epoch, nil)}, holds("a")},
		{"a tie the claim wins", epoch, []registration.Claim{other("z", epoch, nil)}, accepted},
		{"the oldest of several is named", epoch,
			[]registration.Claim{other("a", before, nil), other("z", before.Add(-time.Hour), nil)}, holds("z")},
		{"the claim itself is not a competitor", epoch,
			[]registration.Claim{other("team-b.k8up", before, nil)}, accepted},
		{"another catalog", epoch, []registration.Claim{other("a", before, elsewhere)}, accepted},
		{"a claim that still contributes the catalog", epoch,
			[]registration.Claim{other("a", before, func(c *registration.Claim) {
				c.Catalog = velero
				c.Contributes = &registration.Build{Catalog: k8up, Version: "0.9.0"}
			})}, holds("a")},
		{"a released claim", epoch,
			[]registration.Claim{other("a", before, func(c *registration.Claim) { c.Released = true })}, accepted},
		{"a claim not stored yet is younger", time.Time{},
			[]registration.Claim{other("z", after, nil)}, holds("z")},
		{"a stored claim is older than one not stored", epoch,
			[]registration.Claim{other("a", time.Time{}, nil)}, accepted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := input(t)
			in.Claim.Created = tc.created
			in.Others = tc.others
			assert.Equal(t, tc.want, judge(t, in))
		})
	}
}

func TestJudge_ContractSubscribed(t *testing.T) {
	const restic = "opmodel.dev/catalogs/restic@v1"
	subscribed := func(contract, entry string) registration.Verdict {
		return refused(registration.ReasonContractSubscribed,
			"Contract "+contract+" is already provided by subscribed catalog "+entry+
				"; a contract has exactly one provider, so disable that subscription or withdraw this claim")
	}
	contributesVelero := registration.Claim{
		Name: "a", Catalog: velero, Contributes: &registration.Build{Catalog: velero, Version: "2.0.0"},
	}

	cases := []struct {
		name          string
		providedBy    map[string][]string
		held          []string
		subscriptions []string
		others        []registration.Claim
		want          registration.Verdict
	}{
		{name: "another entry", providedBy: map[string][]string{velero: {backup}}, want: subscribed(backup, velero)},
		{name: "the claim's own entry", providedBy: map[string][]string{k8up: {backup, restore}}, want: accepted},
		{name: "another major of the same catalog",
			providedBy: map[string][]string{"opmodel.dev/catalogs/k8up@v2": {backup}},
			want:       subscribed(backup, "opmodel.dev/catalogs/k8up@v2")},
		{name: "the first contract and entry in order",
			providedBy: map[string][]string{velero: {restore, backup}, restic: {backup}},
			want:       subscribed(backup, restic)},
		{name: "a leaving catalog", providedBy: map[string][]string{velero: {backup}},
			held: []string{velero}, want: accepted},
		{name: "a held catalog that is also subscribed", providedBy: map[string][]string{velero: {backup}},
			held: []string{velero}, subscriptions: []string{velero}, want: subscribed(backup, velero)},
		{name: "a held catalog that another claim contributes", providedBy: map[string][]string{velero: {backup}},
			held: []string{velero}, others: []registration.Claim{contributesVelero}, want: refused(registration.ReasonContractClaimed,
				"Contract "+backup+" is already provided by claim a, whose catalog the platform holds; "+
					"a contract has exactly one provider, so remove one of the two providers")},
		{name: "a held catalog of an active claim",
			providedBy: map[string][]string{velero: {backup}}, held: []string{velero},
			others: []registration.Claim{{Name: "a", Catalog: velero, Provides: []string{backup}, Active: true,
				Contributes: &registration.Build{Catalog: velero, Version: "2.0.0"}}},
			want: refused(registration.ReasonContractClaimed,
				"Contract "+backup+" is already provided by active claim a; "+
					"a contract has exactly one provider, so remove one of the two providers")},
		{name: "a subscription comes before a claim",
			providedBy: map[string][]string{velero: {backup}, restic: {restore}}, held: []string{velero},
			others: []registration.Claim{contributesVelero}, want: subscribed(restore, restic)},
		{name: "the claim's own contribution keeps nothing", providedBy: map[string][]string{velero: {backup}},
			held: []string{velero}, others: []registration.Claim{{Name: "team-b.k8up",
				Contributes: &registration.Build{Catalog: velero, Version: "2.0.0"}}}, want: accepted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := input(t)
			in.Claim = claim("team-b.k8up", restore, backup)
			in.Catalog = providerCatalog(t, nil, backup, restore)
			in.Platform = platformProviding(t, tc.providedBy)
			in.HeldCatalogs = tc.held
			in.Subscriptions = tc.subscriptions
			in.Others = tc.others
			assert.Equal(t, tc.want, judge(t, in))
		})
	}
}

func TestJudge_ContractClaimed(t *testing.T) {
	active := func(name string, provides ...string) registration.Claim {
		c := claim(name, provides...)
		c.Catalog, c.Active = velero, true
		return c
	}
	claimed := func(contract, holder string) registration.Verdict {
		return refused(registration.ReasonContractClaimed,
			"Contract "+contract+" is already provided by active claim "+holder+
				"; a contract has exactly one provider, so remove one of the two providers")
	}
	inactive := active("a", backup)
	inactive.Active = false
	released := active("a", backup)
	released.Released = true

	cases := []struct {
		name   string
		others []registration.Claim
		want   registration.Verdict
	}{
		{"an active claim holds its contract", []registration.Claim{active("a", backup)}, claimed(backup, "a")},
		{"the first holder by name, then its first contract",
			[]registration.Claim{active("z", backup), active("m", restore, backup)}, claimed(backup, "m")},
		{"an inactive claim holds nothing", []registration.Claim{inactive}, accepted},
		{"a released claim holds nothing", []registration.Claim{released}, accepted},
		{"the claim itself", []registration.Claim{active("team-b.k8up", backup)}, accepted},
		{"another contract", []registration.Claim{active("a", "other")}, accepted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := input(t)
			in.Claim = claim("team-b.k8up", restore, backup)
			in.Catalog = providerCatalog(t, nil, backup, restore)
			in.Others = tc.others
			assert.Equal(t, tc.want, judge(t, in))
		})
	}
}

// The rules run in one order, so a claim that fails several reports the first.
func TestJudge_Order(t *testing.T) {
	older := claim("a", backup)
	older.Created = epoch.Add(-time.Hour)
	older.Active = true

	in := input(t)
	in.Catalog = providerCatalog(t, map[string]string{coreDep: "v1.1.0"}, restore)
	in.Others = []registration.Claim{older}
	in.Platform = platformProviding(t, map[string][]string{velero: {backup}})
	assert.Equal(t, registration.ReasonProvidesMismatch, judge(t, in).Reason)

	in.Catalog = providerCatalog(t, map[string]string{coreDep: "v1.1.0"}, backup)
	assert.Equal(t, registration.ReasonBuildIncompatible, judge(t, in).Reason)

	in.Catalog = providerCatalog(t, nil, backup)
	assert.Equal(t, registration.ReasonDuplicateClaim, judge(t, in).Reason)

	in.Others[0].Catalog = "opmodel.dev/catalogs/restic@v1"
	assert.Equal(t, registration.ReasonContractSubscribed, judge(t, in).Reason)

	in.Platform = platformProviding(t, nil)
	assert.Equal(t, registration.ReasonContractClaimed, judge(t, in).Reason)
}

func TestJudge_NoVerdict(t *testing.T) {
	noCount := `kind: "Platform"
type: "kubernetes"
metadata: name: "cluster"
#contracts: {definedBy: {}}`

	cases := []struct {
		name string
		edit func(*registration.Input)
		want string
	}{
		{"no catalog", func(in *registration.Input) { in.Catalog = nil }, "no catalog"},
		{"no requirements", func(in *registration.Input) { in.Requirements = nil },
			"The generated platform's resolution could not be read: "},
		{"no platform", func(in *registration.Input) { in.Platform = nil },
			"The generated platform's contract providers could not be read: no platform has been built"},
		{"unreadable providers", func(in *registration.Input) { in.Platform = platformFrom(t, noCount) },
			"The generated platform's contract providers could not be read: "},
		{"a platform version that is no version", func(in *registration.Input) {
			in.Catalog = providerCatalog(t, map[string]string{coreDep: "v1.0.0"}, backup)
			in.Requirements = map[string]string{coreDep: "latest"}
		}, `invalid version "latest"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := input(t)
			tc.edit(&in)
			got, err := registration.Judge(in)
			require.ErrorContains(t, err, tc.want)
			assert.Equal(t, registration.Verdict{}, got)
		})
	}

	// A refusal of an earlier rule needs no platform.
	in := input(t)
	in.Platform = nil
	older := claim("a")
	older.Created = epoch.Add(-time.Hour)
	in.Others = []registration.Claim{older}
	assert.Equal(t, registration.ReasonDuplicateClaim, judge(t, in).Reason)
}

func TestPlatformRequirements(t *testing.T) {
	dir := t.TempDir()
	_, err := registration.PlatformRequirements(dir)
	require.ErrorContains(t, err, "reading generated platform cue.mod/module.cue: ")

	require.NoError(t, os.MkdirAll(filepath.Join(dir, "cue.mod"), 0o750))
	path := filepath.Join(dir, "cue.mod", "module.cue")
	require.NoError(t, os.WriteFile(path, modFile("opmodel.dev/platforms/cluster@v0", twoMajors()), 0o600))
	got, err := registration.PlatformRequirements(dir)
	require.NoError(t, err)
	assert.Equal(t, twoMajors(), got)

	require.NoError(t, os.WriteFile(path, []byte("module: ["), 0o600))
	_, err = registration.PlatformRequirements(dir)
	require.ErrorContains(t, err, "parsing generated platform cue.mod/module.cue: ")
}
