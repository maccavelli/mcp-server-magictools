# Recipes need bash (for pipefail) and grep, diff, cp and mv. On Windows
# that is Git's bash, and Git's usr/bin goes on PATH because Git bash does
# not put its coreutils there when make starts it from PowerShell. Set
# GIT_BASH if Git is installed elsewhere. Every other host uses /bin/bash.
ifeq ($(OS),Windows_NT)
  GIT_BASH ?= C:/PROGRA~1/Git/usr/bin/bash.exe
  SHELL := $(GIT_BASH)
  export PATH := $(dir $(GIT_BASH)):$(PATH)
else
  SHELL := /bin/bash
endif
.SHELLFLAGS := -eu -o pipefail -c

.PHONY: check-records markdownlint

check-records:
	python3 scripts/check_records.py --check-all

markdownlint:
	npx --yes markdownlint-cli2@0.23.2

MOD_VERSION := 1.27.5
BINARY_NAME=mcp-server-magictools
DIST_DIR=dist
GIT_VERSION=$(shell git describe --tags --match 'v[0-9]*' --always --dirty 2>/dev/null)
VERSION?=$(GIT_VERSION)
# BUILD_KIND is "release" only when a build passes it: CI's tag build and its per-push release rehearsal do (MADR
# 0005; 0045 K1). The assets keep their symbol table (no -s) so govulncheck reads them at symbol precision (0045 V6).
BUILD_KIND?=local
# Prefer the user's Go toolchain install (go install ...), then PATH.
GOPATH_BIN     := $(shell go env GOPATH)/bin
GOLANGCI_LINT  ?= $(GOPATH_BIN)/golangci-lint
FLEET_LINT_CFG := .golangci.yml

.PHONY: all build clean test race run install version build-all linux darwin-arm64 windows-amd64 help fmt vet lint smoke-gate

# Arguments for the local smoke gate, for example GATE_ARGS=--keep (0045 L15a).
GATE_ARGS ?=

all: help build-all

build: ## Compiles the Go application for the local OS/Arch
	@mkdir -p $(DIST_DIR)
	@CGO_ENABLED=0 go build -trimpath -tags netgo -ldflags "-extldflags '-static' -w -X main.RawVersion=$(VERSION) -X main.RawBuildKind=$(BUILD_KIND)" -o $(DIST_DIR)/$(BINARY_NAME)-$(shell go env GOOS)-$(shell go env GOARCH)$(if $(filter windows,$(shell go env GOOS)),.exe,) ./cmd/$(BINARY_NAME)

build-all: linux darwin-arm64 windows-amd64 ## Compiles for multiple platforms

linux: ## Compiles for Linux AMD64
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -tags netgo -ldflags "-extldflags '-static' -w -X main.RawVersion=$(VERSION) -X main.RawBuildKind=$(BUILD_KIND)" -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/$(BINARY_NAME)

darwin-arm64: ## Compiles for macOS ARM64 (Apple Silicon)
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-w -X main.RawVersion=$(VERSION) -X main.RawBuildKind=$(BUILD_KIND)" -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/$(BINARY_NAME)

windows-amd64: ## Compiles for Windows AMD64
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-w -X main.RawVersion=$(VERSION) -X main.RawBuildKind=$(BUILD_KIND)" -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/$(BINARY_NAME)

clean: ## Removes all build artifacts
	rm -rf $(DIST_DIR)

test: ## Runs all tests with verbose output (magictoolstestseam enables the pipeline test seams)
	go test -v -tags magictoolstestseam ./...
	cd fleet && GOWORK=off go test -v -tags magictoolstestseam ./...

race: ## Runs every test under the race detector (needs cgo and a C compiler; heavy: run through run-on-host or run-heavy)
	CGO_ENABLED=1 go test -race -count=1 -timeout 30m -tags magictoolstestseam ./...
	cd fleet && CGO_ENABLED=1 GOWORK=off go test -race -count=1 -timeout 30m -tags magictoolstestseam ./...

fmt: ## Formats all Go source files
	go fmt ./...
	cd fleet && GOWORK=off go fmt ./...

vet: ## Runs go vet on the project
	go vet ./...
	cd fleet && GOWORK=off go vet ./...

lint: ## Runs golangci-lint from $(go env GOPATH)/bin (override with GOLANGCI_LINT=)
	@if [ ! -x "$(GOLANGCI_LINT)" ]; then \
		echo "golangci-lint not found at $(GOLANGCI_LINT)"; \
		echo "Install: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"; \
		exit 1; \
	fi
	$(GOLANGCI_LINT) run -c $(FLEET_LINT_CFG) ./...
	cd fleet && GOWORK=off $(GOLANGCI_LINT) run -c ../$(FLEET_LINT_CFG) ./...

smoke-gate: ## Runs the local smoke gate: stops the live service, runs the smokes, restores it (0045 G1; heavy: run-heavy or run-on-host)
	python3 scripts/smoke_gate.py $(GATE_ARGS)

run: build ## Builds and executes the local binary
	@BIN_NAME=$(DIST_DIR)/$(BINARY_NAME)-$(shell go env GOOS)-$(shell go env GOARCH)$(if $(filter windows,$(shell go env GOOS)),.exe,) ; \
	$$BIN_NAME

install: build ## Copies the local binary to ~/.local/bin/
	@BIN_NAME=$(DIST_DIR)/$(BINARY_NAME)-$(shell go env GOOS)-$(shell go env GOARCH)$(if $(filter windows,$(shell go env GOOS)),.exe,) ; \
	INSTALL_PATH=$(HOME)/.local/bin/$(BINARY_NAME) ; \
	if [ -f "$$INSTALL_PATH" ]; then mv "$$INSTALL_PATH" "$$INSTALL_PATH.old"; fi ; \
	cp $$BIN_NAME $$INSTALL_PATH ; \
	rm -f "$$INSTALL_PATH.old" ; \
	echo "Installed $(BINARY_NAME) to ~/.local/bin/"

version: build ## Displays the version of the local binary
	@BIN_NAME=$(DIST_DIR)/$(BINARY_NAME)-$(shell go env GOOS)-$(shell go env GOARCH)$(if $(filter windows,$(shell go env GOOS)),.exe,) ; \
	$$BIN_NAME --version

help: ## Displays this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'
