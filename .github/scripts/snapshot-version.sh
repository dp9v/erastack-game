#!/bin/sh
# Reads release tags, one per line, and prints the next snapshot version:
# the highest vX.Y.Z with the patch increased, or 0.0.1-SNAPSHOT without releases.
set -eu
last=$(grep -Ex 'v[0-9]+\.[0-9]+\.[0-9]+' | sort -V | tail -n 1)
last=${last:-v0.0.0}
last=${last#v}
echo "${last%.*}.$((${last##*.} + 1))-SNAPSHOT"
