.PHONY: build test test-race test-short test-coverage vet clean install-hooks generate gauntlet

# install-hooks wires the tracked hook installer at .githooks/ via
# core.hooksPath. Idempotent — re-running is a no-op. Run once after
# cloning. README quickstart calls this out as the second step after
# `go mod download`. Matches every sibling fake.
install-hooks:
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-commit
	@echo "Hooks installed: pre-commit will run gitleaks then go test."

build:
	go build -o mockingbird ./cmd/mockingbird

test:
	go test -count=1 ./...

test-race:
	go test -count=1 -race ./...

# test-short skips integration tests that need Docker (MOCKINGBIRD_ENABLE_DOCKER)
# or LLM credentials (MOCKINGBIRD_ENABLE_LLM) or the full gauntlet
# (MOCKINGBIRD_ENABLE_GAUNTLET). Use this for fast inner-loop iteration.
test-short:
	go test -count=1 -short ./...

test-coverage:
	go test -count=1 -coverprofile=cov.out -covermode=atomic ./...
	@go tool cover -func=cov.out | tail -1
	@go tool cover -html=cov.out -o coverage.html
	@echo "coverage report: coverage.html"

vet:
	go vet ./...

clean:
	rm -f mockingbird cov.out coverage.html
	rm -rf generated/

# generate is a no-op until S2 wires the OpenAPI adapter. After S2 this
# becomes the convenience target for regenerating the example fixtures.
generate: build
	@echo "generate: no-op until S2 ships the OpenAPI adapter"

# gauntlet runs the reference-API gauntlet (Petstore + GitHub subset +
# OpenAI subset). Requires MOCKINGBIRD_ENABLE_GAUNTLET=1 + Docker.
# Sustain rule: 3 consecutive clean runs gate S10 close-out.
gauntlet: build
	MOCKINGBIRD_ENABLE_GAUNTLET=1 MOCKINGBIRD_ENABLE_DOCKER=1 \
		go test -count=1 -tags=gauntlet ./examples/...
