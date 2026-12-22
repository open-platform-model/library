#!/usr/bin/env bash
# Keeps each release branch on its own major, and says which release is the
# latest one.
#
#   release-line.sh check <branch>
#     Refuses a version that <branch> may not release. A version of
#     .release-please-manifest.json whose tag is in the history of HEAD is
#     released and passes. A version whose tag is elsewhere is refused: another
#     branch released it. A version with no tag is about to be released: a
#     release pull request writes it, and release-please tags it after the
#     merge.
#       branch v<N>    only versions of major N
#       another branch only a major that no branch v<major> of origin holds
#     Needs the full history of HEAD (fetch-depth: 0 in a workflow).
#     Exit 0: every version is allowed. Exit 1: refused.
#
#   release-line.sh latest <tag>
#     Prints true when <tag> is a final version and no final version of the
#     same tag prefix is higher, else false. A release of an older major thus
#     never takes "latest" from a newer one, and a prerelease never takes it.
#
# Reads the tags and branches of origin with git, and no token. Run it from
# the root of the checkout. Exit 2: usage, or a file or remote it cannot read.
set -euo pipefail

die() { echo "release-line: $*" >&2; exit 2; }

readonly VERSION_RE='^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$'

remote_refs() { git ls-remote --refs origin "$1" || die "cannot list $1 of origin"; }

# tag_commit <tag>: the commit of the tag on origin, or nothing. An annotated
# tag lists its commit last, as <tag>^{}.
tag_commit() {
  local refs
  refs=$(git ls-remote origin "refs/tags/$1" "refs/tags/$1^{}") || die "cannot list refs/tags/$1 of origin"
  tail -n1 <<<"$refs" | cut -f1
}

# versions: "<tag prefix> <version>" for each manifest entry. The prefix
# follows release-please: the component goes into the tag unless the package,
# else the root, sets include-component-in-tag to false.
versions() {
  jq -r --slurpfile cfg release-please-config.json '
    $cfg[0] as $c | to_entries[] | . as $e | ($c.packages[$e.key] // {}) as $p
    | (if $p | has("include-component-in-tag") then $p["include-component-in-tag"]
       elif $c | has("include-component-in-tag") then $c["include-component-in-tag"]
       else true end) as $inc
    | ($p.component // $p["package-name"] // "") as $name
    | (if $inc and $name != "" then $name + "-" else "" end) + "v " + $e.value
  ' .release-please-manifest.json || die "cannot read the release-please files"
}

check() {
  local branch="$1" list tags heads prefix version major commit bad=0
  [ -n "$branch" ] || die "check needs a branch"
  [ "$(git rev-parse --is-shallow-repository)" = false ] || die "check needs the full history of HEAD: this clone is shallow"
  list=$(versions)
  [ -n "$list" ] || die ".release-please-manifest.json names no version"
  tags=$(remote_refs 'refs/tags/*' | cut -f2)
  heads=$(remote_refs 'refs/heads/v*' | cut -f2)
  while read -r prefix version; do
    [[ $version =~ $VERSION_RE ]] || die "\`$version\` in the manifest is not a version"
    if grep -qxF "refs/tags/$prefix$version" <<<"$tags"; then
      commit=$(tag_commit "$prefix$version")
      # A commit that the full history does not hold is an error of git here,
      # and means the same: not released from this branch.
      if git merge-base --is-ancestor "$commit" HEAD 2>/dev/null; then continue; fi
      echo "::error::$prefix$version is already released from another branch, so $branch may not release it."
      bad=1
      continue
    fi
    major="${version%%.*}"
    if [[ $branch =~ ^v[0-9]+$ ]]; then
      if [ "v$major" = "$branch" ]; then continue; fi
      echo "::error::$prefix$version may not release from $branch: this branch releases major ${branch#v} only. A breaking change belongs on main."
    elif grep -qxF "refs/heads/v$major" <<<"$heads"; then
      echo "::error::$prefix$version may not release from $branch: major $major releases from the branch v$major. $branch releases again with its first breaking change."
    else
      continue
    fi
    bad=1
  done <<<"$list"
  return "$bad"
}

latest() {
  local tag="$1" prefix version tags top
  [[ $tag =~ ^(.*v)([0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?)$ ]] || die "\`$tag\` is not a release tag"
  prefix="${BASH_REMATCH[1]}" version="${BASH_REMATCH[2]}"
  if [[ $version == *-* ]]; then echo false; return 0; fi
  # The tag itself takes part, so the answer holds before it is pushed too.
  tags=$(remote_refs "refs/tags/$prefix*" | cut -f2)
  top=$({ echo "${tags//refs\/tags\/$prefix/}"; echo "$version"; } \
    | grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -n1)
  if [ "$top" = "$version" ]; then echo true; else echo false; fi
}

[ $# = 2 ] || die "usage: release-line.sh check <branch> | latest <tag>"
case "$1" in
  check) check "$2" ;;
  latest) latest "$2" ;;
  *) die "unknown command \`$1\`" ;;
esac
