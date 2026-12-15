.PHONY: generate-api up down test coverage cov mock

generate-api:
	@./scripts/generate.sh

up:
	docker compose up --build -d

down:
	docker compose down

test:
	go test -count=1 ./...

coverage:
	@set -eu; profile=$$(mktemp "$${TMPDIR:-/tmp}/film-coverage.XXXXXX"); trap 'rm -f "$$profile"' EXIT; \
	go test -count=1 -covermode=atomic -coverpkg=./... -coverprofile="$$profile" ./...; \
	report=$$(go tool cover -func="$$profile"); printf '%s\n' "$$report"; \
	printf '%s\n' "$$report" | awk '/^total:/ {sub(/%/, "", $$3); ok = ($$3 + 0 >= 85)} END {if (!ok) {print "Coverage must reach 85%" > "/dev/stderr"; exit 1}}'

cov: coverage

mock:
	mockery
