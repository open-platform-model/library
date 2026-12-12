#!/usr/bin/env bash
# workflows-scan-test.sh: offline tests of the workflow scan, its install and
# its config (task workflows:scan:test). Run it from anywhere; it works from
# the repo root.
#
# The scan cases run `task workflows:scan DIR=<tree>` on the fixture trees in
# .tasks/workflows-scan/testdata/, one tree for each rule and each exception.
# Each tree holds one fault only, so a case cannot go red for another audit.
# A tree inside the repo is scanned under the repo's .github/zizmor.yml, and
# a scan of the repo root does not read these trees.
#
#   unpinned-uses          actions/checkout at a tag: refused
#   dangerous-triggers     pull_request_target in a file not named
#                          cascade-gates.yml: refused
#   dependabot-cooldown    a gomod entry with no cooldown: refused
#   docs-kit-at-tag        a call of docs-kit's publish.yml at a release tag:
#                          accepted
#   cascade-gates-trigger  pull_request_target in cascade-gates.yml: accepted
#
# One more scan case runs `task workflows:scan` with no DIR: the repository
# itself has no finding.
#
# The version case puts testdata/stand-ins/zizmor (version 0.0.1) first on
# PATH. The install cases put testdata/stand-ins/curl first on PATH; it hands
# over an archive this script packs, so nothing is downloaded. The file cases
# read .github/workflows/, .github/zizmor.yml, .github/dependabot.yml and
# Taskfile.yml with mikefarah yq. They read the check task from its cmds and
# never run it, since `task check` runs this script.
#
# Needs task, mikefarah yq v4 and the pinned scanner (zizmor) on PATH, and
# sha256sum and tar. No network, no token.
#
# Exit 0 when every case passes, 1 when a case fails, 2 when a tool is missing.
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(cd "$here/.." && pwd)
cd "$root"
data=.tasks/workflows-scan/testdata

for tool in task yq zizmor sha256sum tar; do
  command -v "$tool" >/dev/null || { echo "workflows-scan-test: $tool is required on PATH" >&2; exit 2; }
done
grep -q mikefarah <<<"$(yq --version 2>/dev/null)" || { echo "workflows-scan-test: mikefarah yq v4 is required" >&2; exit 2; }

tmp=$(mktemp -d "${TMPDIR:-/tmp}/workflows-scan-test.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

fails=0
pass() { printf 'PASS %s\n' "$1"; }
fail() { printf 'FAIL %s: %s\n' "$1" "$2"; fails=$((fails + 1)); }
# tail_of <text>: the last lines of a command's output, for a FAIL line.
tail_of() { printf '%s\n' "$1" | tail -n 5 | tr '\n' '|' | sed 's/|$//'; }
# plain <text>: the text with terminal colour and link sequences removed.
plain() { printf '%s\n' "$1" | sed -E $'s/\x1b\\[[0-9;]*[A-Za-z]//g; s/\x1b\\]8;[^\x1b\x07]*(\x1b\\\\|\x07)//g'; }

# --- the scan on the fixture trees --------------------------------------------

# scan <tree> [env...]: runs `task workflows:scan DIR=<tree>`; sets rc and out.
scan() {
  local tree=$1
  shift
  rc=0
  out=$(env "$@" task workflows:scan DIR="$tree" 2>&1) || rc=$?
  out=$(plain "$out")
}

# audits: the audit names of the findings in $out, sorted, on one line.
audits() {
  { grep -oE '^[a-z]+\[[a-z0-9-]+\]:' <<<"$out" || true; } |
    sed -E 's/^[a-z]+\[([a-z0-9-]+)\]:$/\1/' | sort -u | tr '\n' ' ' | sed 's/ $//'
}

# refused <case> <tree> <audit> <file>: the scan fails, its only audit is
# <audit>, and its output names <file>.
refused() {
  local name=$1 tree=$2 audit=$3 file=$4
  scan "$tree"
  if [ "$rc" -eq 0 ]; then
    fail "$name" "want the task to fail, it passed: $(tail_of "$out")"
  elif ! grep -qF "[$audit]" <<<"$out"; then
    fail "$name" "want the audit [$audit] in the output, got exit $rc: $(tail_of "$out")"
  elif [ "$(audits)" != "$audit" ]; then
    fail "$name" "want only the audit $audit, got [$(audits)]"
  elif ! grep -qF "$file" <<<"$out"; then
    fail "$name" "want the output to name $file: $(tail_of "$out")"
  else
    pass "$name"
  fi
}

# accepted <case> <tree>: the scan passes.
accepted() {
  local name=$1 tree=$2
  scan "$tree"
  if [ "$rc" -eq 0 ]; then
    pass "$name"
  else
    fail "$name" "want the task to pass, got exit $rc: $(tail_of "$out")"
  fi
}

refused "an action pinned by a tag is refused" \
  "$data/unpinned-uses" unpinned-uses .github/workflows/checkout-by-tag.yml
refused "a dangerous trigger is refused" \
  "$data/dangerous-triggers" dangerous-triggers .github/workflows/title-on-target.yml
refused "a Dependabot entry with no cooldown is refused" \
  "$data/dependabot-cooldown" dependabot-cooldown .github/dependabot.yml
accepted "the docs-kit workflow at a release tag is accepted" "$data/docs-kit-at-tag"
accepted "the cascade gates trigger is accepted" "$data/cascade-gates-trigger"

# The scan of the repository itself: `task workflows:scan` with no DIR, as
# the required job and `task check` run it.
name="the repository has no finding"
rc=0
out=$(task workflows:scan 2>&1) || rc=$?
out=$(plain "$out")
if [ "$rc" -eq 0 ]; then
  pass "$name"
else
  where=$({ grep -oE -- '--> [^ ]+' <<<"$out" || true; } | sed 's/^--> //' | tr '\n' ' ' | sed 's/ $//')
  fail "$name" "want the task to pass, got exit $rc with the audits [$(audits)] at [$where]: $(tail_of "$out")"
fi

# --- the scan with a scanner of another version -------------------------------

mkdir "$tmp/old-scanner"
cp "$data/stand-ins/zizmor" "$tmp/old-scanner/zizmor"
chmod +x "$tmp/old-scanner/zizmor"
: >"$tmp/old-scanner.log"
scan "$data/docs-kit-at-tag" PATH="$tmp/old-scanner:$PATH" STANDIN_LOG="$tmp/old-scanner.log"
name="the scanner on PATH at another version is refused before the scan"
if [ "$rc" -eq 0 ]; then
  fail "$name" "want the task to fail, it passed: $(tail_of "$out")"
elif ! grep -qF 'task workflows:scan:install' <<<"$out"; then
  fail "$name" "want the message to name task workflows:scan:install, got exit $rc: $(tail_of "$out")"
elif [ -s "$tmp/old-scanner.log" ]; then
  fail "$name" "the task scanned before it refused: $(tail_of "$(cat "$tmp/old-scanner.log")")"
else
  pass "$name"
fi

# --- the install, with a stand-in for the download ----------------------------

mkdir "$tmp/curl" "$tmp/pack"
cp "$data/stand-ins/curl" "$tmp/curl/curl"
chmod +x "$tmp/curl/curl"
printf '#!/bin/sh\necho "the scanner of the prepared archive"\n' >"$tmp/pack/zizmor"
chmod +x "$tmp/pack/zizmor"
tar -czf "$tmp/prepared.tar.gz" -C "$tmp/pack" zizmor
prepared_sha=$(sha256sum "$tmp/prepared.tar.gz" | cut -d' ' -f1)

# run_install <label> [var=value...]: runs `task workflows:scan:install
# DIR=$tmp/<label>/bin` with the curl stand-in first on PATH; sets rc, out and
# dir, and leaves the stand-in's log in $tmp/<label>.log.
run_install() {
  local label=$1
  shift
  dir="$tmp/$label/bin"
  : >"$tmp/$label.log"
  rc=0
  out=$(env PATH="$tmp/curl:$PATH" STANDIN_ARCHIVE="$tmp/prepared.tar.gz" STANDIN_LOG="$tmp/$label.log" \
    task workflows:scan:install DIR="$dir" "$@" 2>&1) || rc=$?
}

# The sha256 of the prepared archive takes the place of the pin for this call.
run_install match ZIZMOR_SHA256="$prepared_sha"
name="an archive that matches the pin installs the scanner"
if [ "$rc" -ne 0 ]; then
  fail "$name" "want the task to pass, got exit $rc: $(tail_of "$out")"
elif [ ! -x "$dir/zizmor" ]; then
  fail "$name" "want an executable $dir/zizmor, the folder holds: $(find "$dir" -mindepth 1 -maxdepth 1 -printf '%f ' 2>/dev/null)"
elif ! cmp -s "$tmp/pack/zizmor" "$dir/zizmor"; then
  fail "$name" "$dir/zizmor is not the scanner of the archive"
else
  pass "$name"
fi

# The committed pin: the prepared archive differs from the release it names.
run_install mismatch
name="an archive that does not match the pin is refused and not extracted"
if [ "$rc" -eq 0 ]; then
  fail "$name" "want the task to fail, it passed: $(tail_of "$out")"
elif ! grep -qF 'handed over the archive' "$tmp/mismatch.log"; then
  fail "$name" "the task never got the archive from the download, exit $rc: $(tail_of "$out")"
elif [ -e "$dir/zizmor" ]; then
  fail "$name" "the target folder holds a scanner binary after the refusal"
else
  pass "$name"
fi

# --- the workflow and config files --------------------------------------------

# step_after <workflow> <job> <after index> <run pattern>: prints the index of
# the first step after <after index> whose run text matches <run pattern>.
step_after() {
  A=$3 R=$4 J=$2 yq -r '.jobs[strenv(J)].steps // [] | to_entries[]
    | select(.key > env(A)) | select((.value.run // "") | test(strenv(R))) | .key' "$1" | head -n 1
}
wf=.github/workflows/test.yml
name="the required job installs the scanner and runs the scanner tests after the wiring check"
wiring=$(yq -r '.jobs.test.steps // [] | to_entries[] | select(.value.name == "Verify the cascade wiring") | .key' "$wf" | head -n 1)
if [ -z "$wiring" ]; then
  fail "$name" "$wf job test has no step \"Verify the cascade wiring\""
else
  inst=$(step_after "$wf" test "$wiring" '(^|\s)task(\s+-\S+)*\s+workflows:scan:install(\s|$)')
  if [ -z "$inst" ]; then
    fail "$name" "$wf job test has no step after \"Verify the cascade wiring\" that runs task workflows:scan:install"
  else
    tests=$(step_after "$wf" test "$inst" '(^|\s)task(\s+-\S+)*\s+workflows:scan:test(\s|$)')
    if [ -z "$tests" ]; then
      fail "$name" "$wf job test has no step after the install step that runs task workflows:scan:test"
    else
      pass "$name"
    fi
  fi
fi

# The scan of the repository is a run of `task workflows:scan` with nothing
# after it on its line: no DIR, so not the scan of another tree, and not the
# :test or :install task.
name="the required job scans the repository after the scanner tests"
scan_tests=$(step_after "$wf" test -1 '(^|\s)task(\s+-\S+)*\s+workflows:scan:test(\s|$)')
if [ -z "$scan_tests" ]; then
  fail "$name" "$wf job test has no step that runs task workflows:scan:test"
else
  repo_scan=$(step_after "$wf" test "$scan_tests" '(^|\s)task(\s+-\S+)*\s+workflows:scan[ \t]*(\n|$)')
  if [ -z "$repo_scan" ]; then
    fail "$name" "$wf job test has no step after the step that runs task workflows:scan:test that runs task workflows:scan on the repository"
  else
    pass "$name"
  fi
fi

name="the check task runs the scanner tests and the scan"
check_tasks=" $(yq -r '.tasks.check.cmds // [] | .[] | select(tag == "!!map") | .task // ""' Taskfile.yml | tr '\n' ' ')"
missing=""
for want_task in workflows:scan:test workflows:scan; do
  case "$check_tasks" in
    *" $want_task "*) ;;
    *) missing="$missing $want_task" ;;
  esac
done
if [ -z "$missing" ]; then
  pass "$name"
else
  fail "$name" "want the cmds of the check task in Taskfile.yml to hold task:$missing, it runs [$(sed 's/^ //; s/ $//' <<<"$check_tasks")]"
fi

title=.github/workflows/pr-title.yml
name="the title check has one trigger, reads pull requests only and checks out no code"
problems=()
triggers=$(yq -o=json -I=0 '.on | select(tag == "!!map") | keys' "$title")
[ "$triggers" = '["pull_request"]' ] ||
  problems+=("want the only trigger pull_request, got ${triggers:-$(yq -o=json -I=0 '.on' "$title")}")
types=$(yq -o=json -I=0 '.on.pull_request.types // [] | sort' "$title")
[ "$types" = '["edited","opened","reopened","synchronize"]' ] ||
  problems+=("want the pull_request types edited, opened, reopened and synchronize, got $types")
perms=$(yq -o=json -I=0 '.permissions' "$title")
[ "$perms" = '{"pull-requests":"read"}' ] ||
  problems+=("want the workflow permissions {\"pull-requests\":\"read\"}, got $perms")
job_perms=$(yq -r '.jobs // {} | to_entries[] | select(.value | has("permissions"))
  | select((.value.permissions | to_json(0)) != "{\"pull-requests\":\"read\"}") | .key' "$title" | tr '\n' ' ')
[ -z "$job_perms" ] || problems+=("want no wider grant in a job, the jobs ${job_perms% } hold their own")
checkouts=$(yq -r '.jobs // {} | .[].steps // [] | .[] | (.uses // "") | select(test("^[^@]*checkout"))' "$title" | tr '\n' ' ')
[ -z "$checkouts" ] || problems+=("want no checkout step, got ${checkouts% }")
if [ "${#problems[@]}" -eq 0 ]; then
  pass "$name"
else
  fail "$name" "$(IFS=';'; printf '%s' "${problems[*]}" | sed 's/;/; /g')"
fi

name="the Go module entry of Dependabot has a cooldown of 7 days"
dep=.github/dependabot.yml
gomod=$(yq -r '[.updates // [] | .[] | select(.["package-ecosystem"] == "gomod")] | length' "$dep")
if [ "$gomod" -eq 0 ]; then
  fail "$name" "$dep holds no gomod entry"
else
  off=$(yq -r '[.updates[] | select(.["package-ecosystem"] == "gomod") | select(.cooldown["default-days"] != 7)] | length' "$dep")
  days=$(yq -o=json -I=0 '[.updates[] | select(.["package-ecosystem"] == "gomod") | .cooldown["default-days"]]' "$dep")
  if [ "$off" -eq 0 ]; then
    pass "$name"
  else
    fail "$name" "want cooldown.default-days 7 on the gomod entry, got $days"
  fi
fi

cfg=.github/zizmor.yml
name="the config holds the two exceptions and no other"
want='{"dangerous-triggers":{"ignore":["cascade-gates.yml"]},"unpinned-uses":{"config":{"policies":{"open-platform-model/docs-kit/*":"ref-pin"}}}}'
if [ ! -f "$cfg" ]; then
  fail "$name" "there is no $cfg"
else
  got=$(yq -o=json -I=0 '.rules | sort_keys(..)' "$cfg" 2>&1) || got="unreadable: $got"
  if [ "$got" = "$want" ]; then
    pass "$name"
  else
    fail "$name" "want rules $want, got $got"
  fi
fi

name="no workflow carries an ignore comment of the scanner"
hits=$(grep -rnF 'zizmor: ignore' .github/workflows/ || true)
if [ -z "$hits" ]; then
  pass "$name"
else
  fail "$name" "$(tail_of "$hits")"
fi

if [ "$fails" -gt 0 ]; then
  printf 'workflows-scan-test: %d case(s) failed\n' "$fails" >&2
  exit 1
fi
echo "workflows-scan-test: all cases passed"
