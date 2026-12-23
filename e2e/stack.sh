#!/bin/sh
# Starts (up) or removes (down) two complete setups with empty databases:
#   :8190  normal lifetimes
#   :8191  rooms and private sets that live for a few seconds
set -eu
cd "$(dirname "$0")/.."

compose() {
  project=$1 port=$2
  shift 2
  HTTP_PORT=127.0.0.1:$port HTTPS_PORT=127.0.0.1:1$port VERSION=e2e ENV_FILE=e2e/$project.env \
    docker compose -p "erastack-e2e-$project" --env-file "e2e/$project.env" "$@"
}

down() {
  compose main 8190 down -v --remove-orphans &
  compose short 8191 down -v --remove-orphans &
  wait
}

case "$1" in
up)
  [ -n "${SKIP_BUILD:-}" ] || docker build -q -t ghcr.io/dp9v/erastack-game:e2e .
  down
  compose main 8190 up -d --no-build --wait & main=$!
  compose short 8191 up -d --no-build --wait
  wait $main
  ;;
down) down ;;
logs) compose main 8190 logs server; compose short 8191 logs server ;;
esac
