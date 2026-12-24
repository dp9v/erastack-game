#!/bin/sh
# Usage: go-coverage.sh PROFILE MINIMUM
# Reports coverage by package, writes the total to go.txt, fails below MINIMUM percent.
set -eu
table=$(awk '
  NR > 1 {
    pkg = $1; sub(/:.*/, "", pkg); sub(/\/[^\/]*$/, "", pkg); sub(/^github.com\/[^\/]*\/[^\/]*\//, "", pkg)
    # A block is listed once per test binary; it is covered if any of them ran it.
    size[$1] = $2; of[$1] = pkg; if ($3 > 0) hit[$1] = 1
  }
  END {
    for (b in size) { all[of[b]] += size[b]; total += size[b]; if (b in hit) { ok[of[b]] += size[b]; done += size[b] } }
    if (!total) exit 1
    for (p in all) printf "| %s | %.1f%% |\n", p, 100 * ok[p] / all[p] | "sort"
    close("sort")
    printf "| **Total** | %.1f%% |\n", int(1000 * done / total) / 10
  }' "$1")
total=$(echo "$table" | sed -n 's/.*Total.* \([0-9.]*\)% |$/\1/p')
echo "$total" > go.txt
printf '### Go coverage (minimum %s%%)\n\n| Package | Statements |\n|---|---|\n%s\n\n' "$2" "$table" |
  tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"
awk -v t="$total" -v m="$2" 'BEGIN { exit !(t >= m) }' || {
  echo "::error::Go coverage is $total%, the minimum is $2%"
  exit 1
}
