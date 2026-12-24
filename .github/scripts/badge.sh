#!/bin/sh
# Usage: badge.sh LABEL PERCENT > badge.svg
set -eu
echo "$2" | grep -Eqx '[0-9]{1,3}(\.[0-9]+)?' || { echo "not a percentage: $2" >&2; exit 1; }
awk -v label="$1" -v pct="$2" 'BEGIN {
  color = pct >= 80 ? "#2f7d32" : pct >= 60 ? "#8a6100" : "#b3261e"
  l = length(label) * 7 + 12; r = 48; w = l + r
  printf "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"20\" role=\"img\" aria-label=\"%s: %.1f%%\">", w, label, pct
  printf "<clipPath id=\"c\"><rect width=\"%d\" height=\"20\" rx=\"3\"/></clipPath><g clip-path=\"url(#c)\">", w
  printf "<rect width=\"%d\" height=\"20\" fill=\"#444\"/><rect x=\"%d\" width=\"%d\" height=\"20\" fill=\"%s\"/></g>", l, l, r, color
  printf "<g fill=\"#fff\" text-anchor=\"middle\" font-family=\"Verdana,DejaVu Sans,sans-serif\" font-size=\"11\">"
  printf "<text x=\"%.1f\" y=\"14\">%s</text><text x=\"%.1f\" y=\"14\">%.1f%%</text></g></svg>\n", l / 2, label, l + r / 2, pct
}'
