#!/bin/sh
# Runs every case and compares its standard output and exit code with expected/NAME.txt.
#   sh run.sh              compiles the COBOL sources with GnuCOBOL 3.2 (checks the expected files)
#   sh run.sh --bin DIR    runs the programs DIR/C01TARGETS, DIR/C02CONTINUE, ... (the generated Go, built)
#   sh run.sh [--bin DIR] C05THRU C07SETTRUE    only these cases
here=$(cd "$(dirname "$0")" && pwd)
bin=
if [ "${1:-}" = --bin ]; then bin=$(cd "$2" && pwd) || exit 2; shift 2; fi
[ $# -gt 0 ] || set -- $(cd "$here" && ls ./*.cbl | sed 's#^\./##; s#\.cbl$##')
tmp=$(mktemp -d) || exit 2
trap 'rm -rf "$tmp"' EXIT
failed=0
for n in "$@"; do
  w=$tmp/$n
  mkdir -p "$w"
  if [ -n "$bin" ]; then
    p=$bin/$n
    [ -x "$p" ] || p=$p.exe
  else
    p=$w/$n
    cobc -x -std=ibm -fsign=EBCDIC -o "$p" "$here/$n.cbl" || { echo "FAIL $n (does not compile)"; failed=1; continue; }
  fi
  (cd "$w" && "$p" > "$w/stdout" 2> "$w/stderr"; echo $? > "$w/rc")
  # GnuCOBOL ends with 1 where the program calls a missing program; any other code but 0 is as good.
  rc=$(cat "$w/rc")
  [ "$rc" = 0 ] || rc=nonzero
  { cat "$w/stdout"; if [ -f "$w/c16.dat" ]; then echo "file c16.dat: $(cat "$w/c16.dat")"; fi; echo "exit code: $rc"; } | tr -d '\r' > "$w/actual"
  if [ "${UPDATE:-}" = 1 ]; then cp "$w/actual" "$here/expected/$n.txt"; fi
  if diff "$here/expected/$n.txt" "$w/actual" > "$w/diff"; then echo "ok   $n"; else echo "FAIL $n (< expected, > actual)"; cat "$w/diff"; failed=1; fi
done
exit $failed
