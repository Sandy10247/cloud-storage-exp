# cloud-storage-exp — common Go and Docker tasks
# Run `make` or `make help` to list targets.

SHELL       := /bin/sh
.DEFAULT_GOAL := help

# Load .env on every invocation and export each assignment in it
# so every recipe inherits those variables.
ifneq (,$(wildcard .env))
include .env
ENV_VARS := $(shell sed -n 's/^[[:space:]]*\([A-Za-z_][A-Za-z0-9_]*\)[[:space:]]*=.*/\1/p' .env)
ifneq (,$(ENV_VARS))
export $(ENV_VARS)
endif
endif

APP      := $(notdir $(CURDIR))
MAIN     := ./cmd/server
PKG      := ./...
OUT_DIR  := build
BIN      := $(OUT_DIR)/$(APP)
COVER    := coverage.out
VERSION  ?= dev
LDFLAGS  := -s -w -X cloud-storage-exp/internal/config.Version=$(VERSION)

IMAGE       := $(APP)
TAG         ?= $(VERSION)
DOCKER_PORT ?= 8080

# darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64
PLATFORMS := \
	darwin/amd64 \
	darwin/arm64 \
	linux/amd64 \
	linux/arm64 \
	windows/amd64

# ANSI colors (printf so this works in macOS /bin/sh)
RESET  := \033[0m
BOLD   := \033[1m
DIM    := \033[2m
RED    := \033[31m
GREEN  := \033[32m
YELLOW := \033[33m
BLUE   := \033[34m
MAGENTA := \033[35m
CYAN   := \033[36m

.PHONY: help all run build install dist \
	test race cover bench \
	fmt fmt-check vet lint check \
	tidy upgrade download verify vendor generate \
	clean env \
	docker-build docker-run docker-stop docker-logs docker-clean

##@ General

help: ## Show this help
	@printf "\n$(BOLD)$(CYAN)$(APP)$(RESET)\n"
	@printf "$(DIM)Common Go and Docker tasks$(RESET)\n"
	@printf "\nUsage: make $(CYAN)<target>$(RESET)\n"
	@awk 'BEGIN {FS = ":.*##"} \
		/^##@/ { printf "\n$(BOLD)$(MAGENTA)%s$(RESET)\n", substr($$0, 5) } \
		/^[a-zA-Z0-9_-]+:.*?##/ { printf "  $(CYAN)%-14s$(RESET) %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf "\n"

all: check build ## Format-check, vet, test, then build

env: ## Print Go toolchain and module info
	@printf "$(BOLD)$(BLUE)toolchain$(RESET)\n"
	@go version
	@printf "\n$(BOLD)$(BLUE)environment$(RESET)\n"
	@go env GOVERSION GOROOT GOPATH GO111MODULE GOOS GOARCH CGO_ENABLED
	@printf "\n$(BOLD)$(BLUE)module$(RESET)\n"
	@go list -m 2>/dev/null || printf "$(YELLOW)no go.mod in this directory$(RESET)\n"

##@ Build

run: ## Run the HTTP server
	@printf "  $(CYAN)→$(RESET) go run $(MAIN)\n"
	@go run -ldflags '$(LDFLAGS)' $(MAIN)

build: ## Build the binary into build/
	@printf "  $(CYAN)→$(RESET) building $(BOLD)$(BIN)$(RESET)\n"
	@mkdir -p $(OUT_DIR)
	@go build -trimpath -ldflags '$(LDFLAGS)' -o $(BIN) $(MAIN)
	@printf "  $(GREEN)✓$(RESET) $(BIN)\n"

install: ## Install the binary into GOPATH/bin
	@dest="$$(go env GOPATH)/bin/$(APP)"; \
	printf "  $(CYAN)→$(RESET) %s\n" "$$dest"; \
	go build -trimpath -ldflags '$(LDFLAGS)' -o "$$dest" $(MAIN)
	@printf "  $(GREEN)✓$(RESET) installed\n"

dist: ## Cross-compile common OS/arch pairs into build/
	@mkdir -p $(OUT_DIR)
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; \
		arch=$${platform#*/}; \
		ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		out="$(OUT_DIR)/$(APP)-$$os-$$arch$$ext"; \
		printf "  $(CYAN)→$(RESET) $$os/$$arch\n"; \
		GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags '$(LDFLAGS)' -o "$$out" $(MAIN) || exit 1; \
	done
	@printf "  $(GREEN)✓$(RESET) artifacts in $(OUT_DIR)/\n"

##@ Test

test: ## Run the test suite
	@printf "  $(CYAN)→$(RESET) go test $(PKG)\n"
	@go test -count=1 $(PKG)

race: ## Run tests with the race detector
	@printf "  $(CYAN)→$(RESET) go test -race $(PKG)\n"
	@go test -race -count=1 $(PKG)

cover: ## Write a coverage profile and an HTML report
	@printf "  $(CYAN)→$(RESET) go test -cover $(PKG)\n"
	@go test -count=1 -coverprofile=$(COVER) $(PKG)
	@go tool cover -func=$(COVER)
	@go tool cover -html=$(COVER) -o coverage.html
	@printf "  $(GREEN)✓$(RESET) coverage.html\n"

bench: ## Run benchmarks
	@printf "  $(CYAN)→$(RESET) go test -bench $(PKG)\n"
	@go test -bench=. -benchmem -count=1 $(PKG)

##@ Quality

fmt: ## Format Go source with gofmt
	@printf "  $(CYAN)→$(RESET) gofmt -w .\n"
	@gofmt -w .
	@printf "  $(GREEN)✓$(RESET) formatted\n"

fmt-check: ## Fail if any file is not gofmt-clean
	@printf "  $(CYAN)→$(RESET) gofmt -l .\n"
	@out=$$(gofmt -l .); \
	if [ -n "$$out" ]; then \
		printf "$(RED)%s$(RESET)\n" "$$out"; \
		printf "  $(RED)✗$(RESET) run make fmt\n"; \
		exit 1; \
	fi
	@printf "  $(GREEN)✓$(RESET) gofmt clean\n"

vet: ## Run go vet
	@printf "  $(CYAN)→$(RESET) go vet $(PKG)\n"
	@go vet $(PKG)
	@printf "  $(GREEN)✓$(RESET) vet clean\n"

lint: ## Run golangci-lint, or go vet if it is not installed
	@if command -v golangci-lint >/dev/null 2>&1; then \
		printf "  $(CYAN)→$(RESET) golangci-lint run\n"; \
		golangci-lint run $(PKG); \
		printf "  $(GREEN)✓$(RESET) lint clean\n"; \
	else \
		printf "  $(YELLOW)!$(RESET) golangci-lint not installed, using go vet\n"; \
		printf "  $(CYAN)→$(RESET) go vet $(PKG)\n"; \
		go vet $(PKG); \
		printf "  $(GREEN)✓$(RESET) vet clean\n"; \
	fi

check: fmt-check vet test ## Format-check, vet, and test

##@ Modules

tidy: ## Add missing and remove unused module requirements
	@printf "  $(CYAN)→$(RESET) go mod tidy\n"
	@go mod tidy
	@printf "  $(GREEN)✓$(RESET) tidy\n"

upgrade: ## Upgrade Go version and module dependencies, then build
	@printf "  $(CYAN)→$(RESET) go get -u ./...\n"
	@go get -u ./...
	@printf "  $(CYAN)→$(RESET) go get go@latest\n"
	@go get go@latest
	@printf "  $(CYAN)→$(RESET) go mod tidy\n"
	@go mod tidy
	@printf "  $(CYAN)→$(RESET) verify build\n"
	@$(MAKE) build

download: ## Download modules to the local cache
	@printf "  $(CYAN)→$(RESET) go mod download\n"
	@go mod download
	@printf "  $(GREEN)✓$(RESET) downloaded\n"

verify: ## Verify module checksums
	@printf "  $(CYAN)→$(RESET) go mod verify\n"
	@go mod verify
	@printf "  $(GREEN)✓$(RESET) verified\n"

vendor: ## Copy module dependencies into vendor/
	@printf "  $(CYAN)→$(RESET) go mod vendor\n"
	@go mod vendor
	@printf "  $(GREEN)✓$(RESET) vendor/\n"

generate: ## Run go generate
	@printf "  $(CYAN)→$(RESET) go generate $(PKG)\n"
	@go generate $(PKG)
	@printf "  $(GREEN)✓$(RESET) generate\n"

##@ Docker

docker-build: ## Build the scratch image
	@printf "  $(CYAN)→$(RESET) docker build $(BOLD)$(IMAGE):$(TAG)$(RESET)\n"
	@docker build --build-arg VERSION=$(VERSION) -t $(IMAGE):$(TAG) .
	@printf "  $(GREEN)✓$(RESET) $(IMAGE):$(TAG)\n"

docker-run: ## Run the container in the background
	@printf "  $(CYAN)→$(RESET) docker run $(BOLD)$(APP)$(RESET) on port $(DOCKER_PORT)\n"
	@docker rm -f $(APP) >/dev/null 2>&1 || true
	@docker run -d --name $(APP) \
		-p $(DOCKER_PORT):8080 \
		-v $(APP)-data:/data \
		$(IMAGE):$(TAG)
	@printf "  $(GREEN)✓$(RESET) http://localhost:$(DOCKER_PORT)\n"

docker-stop: ## Stop and remove the container
	@printf "  $(CYAN)→$(RESET) docker rm $(BOLD)$(APP)$(RESET)\n"
	@docker rm -f $(APP)
	@printf "  $(GREEN)✓$(RESET) stopped\n"

docker-logs: ## Follow container logs
	@docker logs -f $(APP)

docker-clean: ## Remove the image and its data volume
	@printf "  $(CYAN)→$(RESET) removing $(BOLD)$(IMAGE):$(TAG)$(RESET) and volume $(APP)-data\n"
	@docker rm -f $(APP) >/dev/null 2>&1 || true
	@docker rmi $(IMAGE):$(TAG)
	@docker volume rm $(APP)-data >/dev/null 2>&1 || true
	@printf "  $(GREEN)✓$(RESET) cleaned\n"

##@ Housekeeping

clean: ## Remove build output and coverage files
	@printf "  $(CYAN)→$(RESET) removing $(OUT_DIR)/, $(COVER), coverage.html\n"
	@rm -rf $(OUT_DIR) $(COVER) coverage.html
	@printf "  $(GREEN)✓$(RESET) clean\n"
