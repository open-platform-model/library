#!/usr/bin/env bash
# Offline tests of release-line.sh, against a throwaway origin.
set -euo pipefail

script=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/release-line.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fails=0 count=0

git init -q --bare "$work/origin"
git init -q "$work/repo"
cd "$work/repo"
git config user.name test
git config user.email test@example.com
git config commit.gpgsign false
git config tag.gpgsign false
git commit -q --allow-empty -m start
git remote add origin "$work/origin"
for t in v1.0.0 v1.0.1-beta.1 widget-v1.0.0; do git tag "$t"; done
git push -q origin HEAD:refs/heads/main HEAD:refs/heads/v0_legacy --tags
cat >release-please-config.json <<'JSON'
{"include-component-in-tag": false, "packages": {
  ".": {"package-name": "tool"},
  "modules/widget": {"component": "widget", "include-component-in-tag": true}}}
JSON

manifest() { printf '{".": "%s", "modules/widget": "%s"}\n' "$1" "$2" >.release-please-manifest.json; }

# expect <name> <exit> <text in the output> <argument>...
expect() {
  local name="$1" want="$2" text="$3" out rc=0
  shift 3
  count=$((count + 1))
  out=$(bash "$script" "$@" 2>&1) || rc=$?
  if [ "$rc" != "$want" ] || [[ $out != *"$text"* ]]; then
    fails=$((fails + 1))
    printf 'FAIL %s: exit %s (want %s), output: %s\n' "$name" "$rc" "$want" "$out"
  fi
}

manifest 1.0.1 1.0.0
expect "main releases major 1 while no branch v1 exists" 0 "" check main
git push -q origin HEAD:refs/heads/v1
expect "main may not release major 1 once v1 exists" 1 "v1.0.1 may not release from main" check main
expect "v1 releases a patch" 0 "" check v1
manifest 1.1.0 1.1.0
expect "v1 releases a minor, of both components" 0 "" check v1
manifest 1.0.0 1.0.0
expect "tagged versions are not about to release" 0 "" check main
manifest 1.0.0 1.0.1
expect "the component's own prefix is used" 1 "widget-v1.0.1 may not release from main" check main
manifest 2.0.0-beta 1.0.0
expect "main releases the next major" 0 "" check main
expect "v1 may not release the next major" 1 "releases major 1 only" check v1
manifest 1.0 1.0.0
expect "a malformed version is an error" 2 "is not a version" check main

# v1 releases 1.0.1, and main proposes the same version.
git checkout -q -b v1
git commit -q --allow-empty -m "release 1.0.1"
git tag -a -m release v1.0.1 && git push -q origin v1 v1.0.1
manifest 1.0.1 1.0.0
expect "v1 released this version itself" 0 "" check v1
git checkout -q -
expect "main may not repeat a version that v1 released" 1 "v1.0.1 is already released from another branch" check main
git tag -d v1.0.1 >/dev/null
expect "the tag need not be in the clone" 1 "already released from another branch" check main
git clone -q --depth 1 --branch v1 "file://$work/origin" "$work/shallow"
cp release-please-config.json .release-please-manifest.json "$work/shallow/"
cd "$work/shallow"
expect "a shallow clone is an error" 2 "full history" check main
cd "$work/repo"

rm .release-please-manifest.json
expect "a missing manifest is an error" 2 "" check main

expect "the highest final version is the latest" 0 true latest v1.0.1
expect "a version that is not pushed yet counts" 0 true latest v1.0.10
expect "a prerelease is never the latest" 0 false latest v1.0.1-beta.1
git tag v2.0.0-beta.1 && git tag v1.0.9 && git push -q origin --tags
expect "a newer prerelease does not take the mark" 0 true latest v1.0.10
expect "versions compare by number" 0 true latest v1.0.10
expect "an older patch is not the latest" 0 false latest v1.0.2
git tag v2.0.0 && git push -q origin --tags
expect "a patch of an older major is not the latest" 0 false latest v1.0.10
expect "another component has its own latest" 0 true latest widget-v1.0.1
expect "a branch name is not a release tag" 2 "not a release tag" latest main
git remote set-url origin "$work/none"
expect "an unreadable origin is an error" 2 "cannot list" latest v1.0.0
expect "no command is usage" 2 "usage" check

echo "release-line: $((count - fails)) of $count passed"
[ "$fails" = 0 ]
