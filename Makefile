.PHONY: help build run test test-fast lint fmt fmt-check guard-test ci clean

# The race detector needs cgo; some machines default it off.
RACE_ENV := CGO_ENABLED=1

# The version stamped into main.version (`lazymoshi --version`): the git
# describe of the checkout, or dev outside a git checkout.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# The default target: list the targets with their one-line descriptions
# (the `## ` comment after each target name).
.DEFAULT_GOAL := help
help: ## Show this list of targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  \033[36m%-17s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build bin/lazymoshi
	go build -ldflags "-X main.version=$(VERSION)" -o bin/lazymoshi ./cmd/lazymoshi

run: build ## Build, then launch the TUI
	./bin/lazymoshi

# The release/lane gate's test step.
test: ## Run the unit tests with the race detector
	$(RACE_ENV) go test ./... -race -count=1

# Quick per-commit check: no race detector. Pass PKG to narrow it,
# e.g. `make test-fast PKG=./internal/gui/...`.
PKG ?= ./...
test-fast: ## Run the unit tests without -race (PKG=./internal/gui/... narrows it)
	go test $(PKG) -count=1

lint: ## Run go vet
	go vet ./...

fmt: ## Format the code with gofmt
	gofmt -s -w .

fmt-check: ## Fail if any file needs gofmt
	@files="$$(gofmt -l .)"; if [ -n "$$files" ]; then echo "Files needing gofmt:"; echo "$$files"; exit 1; fi

guard-test: ## Check the agent Bash guard (scripts/guard-bash.sh) blocks moshi writes
	@scripts/guard-bash_test.sh

# The full gate: gofmt check, vet, guard cases, race tests, build.
ci: fmt-check lint guard-test test build ## The full gate: fmt-check, vet, guard, race tests, build

clean: ## Remove bin/
	rm -rf bin/
