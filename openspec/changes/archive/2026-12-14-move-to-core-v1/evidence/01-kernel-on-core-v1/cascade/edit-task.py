import sys, pathlib
root = pathlib.Path(sys.argv[1])
lib = root / ".tasks/cascade/lib.sh"
s = lib.read_text()
def rep(s, old, new):
    assert s.count(old) == 1, old
    return s.replace(old, new)
s = rep(s, "CORE_KEY='opmodel.dev/core@v2'", "CORE_KEY='opmodel.dev/core@v1'")
s = rep(s, '''# set_dep_v FILE KEY NEWV: rewrite only the v: inside the `"KEY": {` block of
# FILE, leaving every other byte alone. Returns 1 when the block or its v:
# line is missing. Writes through the existing inode (mode kept).
set_dep_v() {
  local f="$1" key="$2" nv="$3" out
  out=$(awk -v key="\\"$key\\": {" -v nv="$nv" '
    { t = $0; sub(/^[ \\t]+/, "", t); sub(/[ \\t]+$/, "", t) }
    t == key { inb = 1; print; next }
''', '''# set_dep_v FILE KEY NEWV [NEWKEY]: rewrite only the v: inside the `"KEY": {`
# block of FILE, leaving every other byte alone. With NEWKEY, the key of the
# block becomes NEWKEY too. Returns 1 when the block or its v: line is
# missing. Writes through the existing inode (mode kept).
set_dep_v() {
  local f="$1" key="$2" nv="$3" nk="${4:-$2}" out
  out=$(awk -v key="\\"$key\\": {" -v nk="\\"$nk\\": {" -v nv="$nv" '
    { t = $0; sub(/^[ \\t]+/, "", t); sub(/[ \\t]+$/, "", t) }
    t == key { inb = 1; i = index($0, key); print substr($0, 1, i - 1) nk substr($0, i + length(key)); next }
''')
s = rep(s, '''# loader_core: print the core version''', '''# other_core_key: print the first dependency key that names opmodel.dev/core
# at another major than CORE_KEY, read from stdin, or nothing.
other_core_key() {
  { grep -oP '^\\s*"\\Kopmodel\\.dev/core@v[0-9]+(?=":\\s*\\{\\s*$)' || [ $? -eq 1 ]; } |
    { grep -vxF "$CORE_KEY" || [ $? -eq 1 ]; } | head -n1
}

# loader_core: print the core version''')
lib.write_text(s)
c = root / ".tasks/cascade/cascade.sh"
s = c.read_text()
s = rep(s, '''# testdata module root and every render tree a walk finds. Runs on every run,
# so a lagging tree catches up; never runs cue there.
''', '''# testdata module root and every render tree a walk finds. Runs on every run,
# so a lagging tree catches up; never runs cue there. A tree that names core
# only at another major crosses to CORE_KEY here, key and version together.
''')
s = rep(s, '''  v=$(dep_v "$CORE_KEY" <"$f")
  if [ -z "$v" ] || [ "$v" = "$D" ]; then continue; fi
  if frozen "$f" "$CORE_KEY"; then continue; fi
  set_dep_v "$f" "$CORE_KEY" "$D" || die "cannot rewrite the $CORE_KEY block in $f"
''', '''  v=$(dep_v "$CORE_KEY" <"$f")
  if [ "$v" = "$D" ]; then continue; fi
  key="$CORE_KEY"
  if [ -z "$v" ]; then
    key=$(other_core_key <"$f")
    [ -n "$key" ] || continue
    if frozen "$f" "$key"; then continue; fi
  fi
  if frozen "$f" "$CORE_KEY"; then continue; fi
  set_dep_v "$f" "$key" "$D" "$CORE_KEY" || die "cannot rewrite the $key block in $f"
''')
c.write_text(s)
