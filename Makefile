# Makefile — build/run/test shortcuts for the real-time-forum project.
#
# Run `make` or `make help` for the full target list.

# Configuration — override any of these on the command line, e.g.
#   make run PORT=9090
#   make docker DOCKER_TAG=dev
BINARY        ?= server
CMD_PATH      ?= ./cmd/server
PORT          ?= 8080
DB_PATH       ?= ./forum.db
DOCKER_IMAGE  ?= real-time-forum
DOCKER_TAG    ?= latest
DOCKER_NAME   ?= real-time-forum
COVERAGE      ?= coverage.txt
COVERAGE_HTML ?= coverage.html

# Every target is a command, not a file, so none of them should be skipped
# because a same-named file happens to exist.
.PHONY: help all build run dev seed \
        test test-go test-js test-race test-cover cover cover-html \
        fmt fmt-check vet lint check tidy clean \
        docker docker-build docker-run docker-stop docker-clean

# `make` with no arguments prints help rather than silently building.
.DEFAULT_GOAL := help

## help: list every available target
help:
	@echo "Real-time forum — available targets:"
	@echo ""
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  make /'
	@echo ""
	@echo "Configuration (override on the command line):"
	@echo "  BINARY=$(BINARY)  PORT=$(PORT)  DB_PATH=$(DB_PATH)"
	@echo "  DOCKER_IMAGE=$(DOCKER_IMAGE):$(DOCKER_TAG)  DOCKER_NAME=$(DOCKER_NAME)"

## all: run the full quality gate, then build the binary
all: check
	$(MAKE) build

## build: compile the server binary
build:
	go build -o $(BINARY) $(CMD_PATH)

## run: start the server from the repository root
run:
	PORT=$(PORT) DB_PATH="$(DB_PATH)" go run $(CMD_PATH)

## dev: run with SECURE_COOKIES off, stated explicitly for local HTTP
dev:
	PORT=$(PORT) DB_PATH="$(DB_PATH)" SECURE_COOKIES=false go run $(CMD_PATH)

## seed: populate the database with demo data
seed:
	DB_PATH="$(DB_PATH)" go run ./cmd/seed

## test: run the full Go and JavaScript test suites
test: test-go test-js

## test-go: run Go tests with race detection and coverage
test-go:
	go test ./... -race -cover

## test-js: run the JavaScript test suite
test-js:
	npx --no vitest run

## test-race: run the Go suite with the race detector
test-race:
	go test ./... -race

## test-cover: run the Go suite with verbose coverage and race detection
test-cover:
	go test ./... -v -cover -race

## cover: generate Go and JavaScript coverage reports
cover: cover-html
	npx --no vitest run --coverage

## cover-html: generate Go coverage reports
cover-html:
	go test ./... -race -coverprofile=$(COVERAGE)
	go tool cover -func=$(COVERAGE)
	go tool cover -html=$(COVERAGE) -o $(COVERAGE_HTML)
	@echo "Go coverage report written to $(COVERAGE_HTML)"

## fmt: format every Go file in place
fmt:
	go fmt ./...

## fmt-check: fail if any Go file is unformatted
fmt-check:
	@unformatted=$$(gofmt -l .) || exit 1; \
	if [ -n "$$unformatted" ]; then \
		echo "These files are not gofmt-clean:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	@echo "gofmt: clean"

## vet: run the Go static analyzer
vet:
	go vet ./...

## lint: check Go and JavaScript formatting and static analysis
lint: fmt-check vet
	npx --no eslint .
	npx --no -- prettier --check web package.json package-lock.json vitest.config.js eslint.config.js .prettierrc

## check: run all lint checks and test suites
check: lint test

## tidy: prune and verify Go modules (run only once the code imports all four dependencies)
tidy:
	go mod tidy
	go mod verify

## clean: remove build artifacts, coverage reports and the local database
clean:
	rm -f $(BINARY) $(COVERAGE) $(COVERAGE_HTML)
	rm -rf coverage
	rm -f "$(DB_PATH)" "$(DB_PATH)-wal" "$(DB_PATH)-shm"
	go clean

## docker: build the image and run the container
docker: docker-build
	$(MAKE) docker-run

## docker-build: build the container image
docker-build:
	@if [ ! -f Dockerfile ]; then \
		echo "Dockerfile not found at the repository root."; \
		exit 1; \
	fi
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

## docker-run: start the container, replacing any previous one of the same name
docker-run:
	-docker rm -f $(DOCKER_NAME) 2>/dev/null
	docker run -d --name $(DOCKER_NAME) -p $(PORT):8080 $(DOCKER_IMAGE):$(DOCKER_TAG)
	@echo "Container $(DOCKER_NAME) listening on http://localhost:$(PORT)"

## docker-stop: stop and remove the running container
docker-stop:
	-docker rm -f $(DOCKER_NAME)

## docker-clean: remove the container and its image
docker-clean: docker-stop
	-docker rmi $(DOCKER_IMAGE):$(DOCKER_TAG)