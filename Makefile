.PHONY: help test-go test-python test-all lint-go lint-python test-hub
help:
	@echo "make test-hub | test-go | test-python | test-all | lint-go | lint-python"

test-go:
	cd discord-agent && go build ./... && go vet ./... && go test ./...

# --- Python: python >= 3.11 + deps de discord-bot/requirements.txt + pytest. ---
test-python:
	cd discord-bot && python3 -m pytest tests/ -q

test-all: test-go test-python test-hub

lint-go:
	cd discord-agent && go vet ./... && test -z "$$(gofmt -l .)"

lint-python:
	cd discord-bot && python3 -m ruff check src/ tests/ && python3 -m ruff format --check src/ tests/

.PHONY: test-hub
test-hub:
	python3 tests/hub-contracts.py
	cd crias-hub && go mod verify && go mod tidy -diff && go vet -mod=readonly ./... && go test -race -mod=readonly ./...
	@set -eu; tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; \
	(cd crias-hub && CGO_ENABLED=0 go build -trimpath -mod=readonly -o "$$tmp/hub" ./cmd/crias-tui-next); \
	python3 tests/hub-c01-pty-test.py "$$tmp/hub" --samples 3 --idle-seconds 2
