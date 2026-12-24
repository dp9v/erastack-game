#!/bin/sh
# Runs the checks of .github/workflows/ci.yml in containers; only Docker is needed.
# Usage: scripts/test.sh [go|web|e2e|audit|all]
set -eu
cd "$(dirname "$0")/.."

# The source is mounted read-only; modules and build results are kept in volumes.
in_go() {
  docker run --rm -v "$PWD:/src:ro" -w /src -e GOFLAGS=-buildvcs=false \
    -v erastack-test-modules:/go/pkg/mod -v erastack-test-build:/root/.cache/go-build \
    golang:1.27 sh -euc "$1"
}

go_tests() {
  in_go '
    test -z "$(gofmt -l cmd internal web/embed.go | tee /dev/stderr)"
    go vet ./...
    # The race detector needs 4 KB memory pages; a Raspberry Pi 5 has 16 KB.
    race=-race
    [ "$(getconf PAGESIZE)" = 4096 ] || { race=; echo "NOTE: no race detector on this machine, CI runs it" >&2; }
    go test $race -covermode=atomic -coverpkg=./cmd/...,./internal/... -coverprofile=/tmp/coverage.out ./...
    cd /tmp && /src/.github/scripts/go-coverage.sh /tmp/coverage.out 75'
}

web_tests() {
  docker build -q --target web-source -t erastack-web-test .
  docker run --rm erastack-web-test sh -euc 'npm run build && npm run coverage'
}

# Reports of failed tests are left in e2e/test-results/docker.
e2e_tests() {
  # The browsers in the image must match the installed Playwright version.
  version=$(grep -A1 '"node_modules/@playwright/test"' e2e/package-lock.json | sed -n 's/.*"version": "\(.*\)".*/\1/p')
  mkdir -p e2e/test-results
  trap './e2e/stack.sh down' EXIT
  trap 'exit 130' INT TERM
  ./e2e/stack.sh up
  # The host network gives the tests the same localhost addresses as in CI.
  docker run --rm --init --ipc=host --network=host --user "$(id -u):$(id -g)" -e HOME=/tmp \
    -v "$PWD/e2e:/e2e:ro" -v "$PWD/e2e/test-results:/results" \
    "mcr.microsoft.com/playwright:v$version-noble" sh -euc '
      mkdir /tmp/e2e && cd /tmp/e2e
      cp -r /e2e/package.json /e2e/package-lock.json /e2e/playwright.config.ts /e2e/tests .
      npm ci --no-fund --no-audit
      npx playwright test --output=/results/docker' || {
    ./e2e/stack.sh logs
    return 1
  }
}

audit() {
  in_go '
    go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
    go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...'
  for dir in web e2e; do
    docker run --rm -v "$PWD/$dir/package.json:/app/package.json:ro" \
      -v "$PWD/$dir/package-lock.json:/app/package-lock.json:ro" -w /app \
      node:24-alpine npm audit --audit-level=high
  done
}

case "${1:-all}" in
go) go_tests ;;
web) web_tests ;;
e2e) e2e_tests ;;
audit) audit ;;
all) go_tests; web_tests; audit; e2e_tests ;;
*) echo "Usage: $0 [go|web|e2e|audit|all]" >&2; exit 2 ;;
esac
