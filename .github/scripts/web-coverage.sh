#!/bin/sh
# Usage: web-coverage.sh SUMMARY_JSON
# Reports frontend coverage and writes the total to web.txt. The minimum is in web/vite.config.ts.
set -eu
jq -r '.total.statements.pct' "$1" > web.txt
{
  printf '### Frontend logic coverage\n\n| File | Statements | Branches |\n|---|---|---|\n'
  jq -r 'to_entries | sort_by(.key == "total")[] |
    "| \(.key | sub(".*/src/"; "")) | \(.value.statements.pct)% | \(.value.branches.pct)% |"' "$1"
} | tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"
