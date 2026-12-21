SHELL          := /usr/bin/env bash
GO             ?= go

# Build metadata
BUILD_DIR      := bin
BIN            := $(BUILD_DIR)/trackd
IMAGE          := trackd
COMMIT         := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Platform (override as needed: GOOS=linux GOARCH=amd64 make build)
GOOS           ?= linux
GOARCH         ?= amd64

# Flags
# -mod=readonly prevents accidental edits to go.mod/sum during build
# -buildvcs=false avoids scanning .git (version and commit are injected below)
GOFLAGS        ?= -mod=readonly -trimpath -buildvcs=false
LDFLAGS        ?= -s -w -X main.Version=$(VERSION) -X main.Commit=$(COMMIT)

# Optional: use vendored deps (make USE_VENDOR=1 build)
USE_VENDOR     ?= 0
ifeq ($(USE_VENDOR),1)
  GOFLAGS += -mod=vendor
endif

# Local development
APP_CONFIG     ?= config/default_config.yaml
COMPOSE        := deploy/docker/compose.sh

.PHONY: all help clean deps tidy verify fmt vet lint test test-race cover vuln check \
        run debug-build debug-run build migrate image image-push dev-up dev-down

all: help

## ---- Development ----

fmt: ## Format code (gofumpt + goimports via golangci-lint)
	golangci-lint fmt

vet: ## Run go vet
	$(GO) vet ./...

lint: ## Run golangci-lint (see .golangci.yml)
	golangci-lint run

test: ## Run unit tests
	$(GO) test ./...

test-race: ## Run unit tests with the race detector
	$(GO) test -race ./...

cover: ## Run tests with coverage and print the total
	$(GO) test -race -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out | tail -1

vuln: ## Scan for known vulnerabilities (govulncheck)
	$(GO) run golang.org/x/vuln/cmd/govulncheck@latest ./...

check: vet lint test-race ## Everything CI runs on Go code

run: ## Run the server against local KeyDB/TimescaleDB (needs APP_KEY)
	APP_CONFIG=$(APP_CONFIG) $(GO) run . serve

dev-up: ## Start the full stack in Docker (needs deploy/docker/.env)
	$(COMPOSE) up -d

dev-down: ## Stop the Docker stack (keeps volumes)
	$(COMPOSE) down

## ---- Modules ----

deps: ## Download modules to cache (does not modify go.mod/go.sum)
	$(GO) mod download

tidy: ## Recalculate go.mod/go.sum (run intentionally, not in build)
	$(GO) mod tidy

verify: ## Verify sums and modules
	$(GO) mod verify

## ---- Build ----

clean: ## Clean the build directory and coverage output
	rm -rf $(BUILD_DIR) coverage.out
	@echo "Cleaned up $(BUILD_DIR)"

debug-build: ## Debug build (symbols, no optimizations)
	@echo "Building debug version..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 $(GO) build -gcflags="all=-N -l" -o $(BUILD_DIR)/debug .
	@echo -e "\nBuild complete: $(BUILD_DIR)/debug\n"

debug-run: debug-build ## Run Debug build
	APP_CONFIG=$(APP_CONFIG) $(BUILD_DIR)/debug serve

build: verify ## Build the release binary (make VERSION=v1.2.3 build)
	@if [ -z "$(VERSION)" ]; then \
		echo "Error: VERSION must be set."; \
		echo "Usage: make VERSION=v1.2.3 build"; \
		exit 1; \
	fi
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=0 \
	$(GO) build $(GOFLAGS) -tags prod -ldflags="$(LDFLAGS)" -o $(BIN) .
	@echo -e "\nBuild complete: $(BIN)\n"

migrate: $(BIN) ## Run database migrations
	@echo "Running migrations..."
	APP_CONFIG=$(APP_CONFIG) $(BIN) migrate

image: ## Build container image (make ARTIFACT_REPO=repo VERSION=v1.2.3 image)
	@if [ -z "$(ARTIFACT_REPO)" ] || [ -z "$(VERSION)" ]; then \
		echo "Error: ARTIFACT_REPO and VERSION must be set."; \
		echo "Usage: make ARTIFACT_REPO=repo/path VERSION=1.2.3 image"; \
		exit 1; \
	fi
	@echo "Building container image..."
	docker build -f ${PWD}/Dockerfile -t $(ARTIFACT_REPO)/$(IMAGE):$(VERSION) --build-arg VERSION=$(VERSION) ${PWD}

image-push: image ## Push container image to repository
	[ $(ARTIFACT_REPO) == "localhost" ] || docker push $(ARTIFACT_REPO)/$(IMAGE):$(VERSION)

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
	| awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-14s\033[0m %s\n", $$1, $$2}'
