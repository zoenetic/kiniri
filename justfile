# justfile mirror of the Makefile, for users who prefer `just`.

default: dev

# Run web + harness together.
dev:
    #!/usr/bin/env bash
    set -euo pipefail
    trap 'kill 0' INT TERM EXIT
    (cd services/harness && go run . serve) &
    (cd apps/web && pnpm dev) &
    wait

dev-web:
    cd apps/web && pnpm dev

dev-harness:
    cd services/harness && go run . serve

build:
    cd services/harness && go build -o bin/harness .
    cd apps/web && pnpm build

test:
    cd services/harness && go test ./...
    cd apps/web && pnpm test --if-present

install:
    pnpm install
    cd services/harness && go mod tidy

clean:
    rm -rf apps/web/.next apps/web/node_modules node_modules
    rm -rf services/harness/bin services/harness/data
