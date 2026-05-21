.PHONY: dev dev-web dev-harness build build-web build-harness test test-web test-harness install clean

# Run web + harness concurrently. Ctrl-C kills both.
dev:
	@echo ">> starting harness + web (Ctrl-C to stop)"
	@trap 'kill 0' INT TERM EXIT; \
	  $(MAKE) -s dev-harness & \
	  $(MAKE) -s dev-web & \
	  wait

dev-harness:
	cd services/harness && go run . serve

dev-web:
	cd apps/web && pnpm dev

build: build-harness build-web

build-harness:
	cd services/harness && go build -o bin/harness .

build-web:
	cd apps/web && pnpm build

test: test-harness test-web

test-harness:
	cd services/harness && go test ./...

test-web:
	cd apps/web && pnpm test --if-present

install:
	pnpm install
	cd services/harness && go mod tidy

clean:
	rm -rf apps/web/.next apps/web/node_modules node_modules
	rm -rf services/harness/bin services/harness/data
