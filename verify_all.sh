#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")" && pwd)"

run_suite() {
  local name="$1" rel="$2" extra="${3:-0}"
  echo ""
  echo "=== ${name} ==="
  local dir="${ROOT}/${rel}"
  (
    cd "$dir"
    go build -o run_bin .
    export COBOL_DD_XXXXX055="${dir}/dd_xxxxx055_run.txt"
    rm -f "$COBOL_DD_XXXXX055"
    if [[ "$extra" == "1" ]]; then
      export COBOL_DD_XXXXP024="${dir}/dd_xxxxp024_run.txt"
      export COBOL_DD_XXXXX062="${dir}/dd_xxxxx062_run.txt"
      rm -f "$COBOL_DD_XXXXP024"
    fi
    ./run_bin
    grep -E "END OF TEST|TESTS WERE|TEST\(S\)" "$COBOL_DD_XXXXX055" | sed 's/^ *//'
    if [[ "$extra" == "1" && -f "$COBOL_DD_XXXXP024" ]]; then
      echo "Indexed VSAM records written: $(wc -l < "$COBOL_DD_XXXXP024")"
    fi
    rm -f run_bin
  )
}

run_suite "NC101A (Nucleus Math)"   "01_NUCLEUS_MATH/nc101a"  0
run_suite "IX101A (Indexed VSAM)"   "02_INDEXED_VSAM/ix101a"  1
run_suite "IC101A (Inter-Program)*" "03_INTER_PROGRAM/ic101a" 0
