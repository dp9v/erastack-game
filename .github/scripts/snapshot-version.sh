#!/bin/sh
# Reads release tags, one per line, and prints two lines:
#   version=  the next snapshot: the highest vX.Y.Z with the patch increased,
#             or 0.0.1-SNAPSHOT without releases
#   release=  that X.Y.Z, or empty without releases
set -eu
last=$(grep -Ex 'v[0-9]+\.[0-9]+\.[0-9]+' | sort -V | tail -n 1)
last=${last#v}
base=${last:-0.0.0}
echo "version=${base%.*}.$((${base##*.} + 1))-SNAPSHOT"
echo "release=$last"
