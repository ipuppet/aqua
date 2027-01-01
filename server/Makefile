# -*- Makefile -*-
# aqua web server — Build & Dev
#
# Public commands: build run gen fmt lint test check clean tools new-service help
# Scope most of them with target=<service>, e.g. make check target=iam

.DEFAULT_GOAL := help

# -----------------------------------------------------------------------------
# Config
# -----------------------------------------------------------------------------

BINARY := server
BIN_DIR ?= ./bin

# Auto-discover services with services/*/cmd (package main).
# Override: make build targets="iam admin blog"
targets ?= $(shell ./scripts/list_build_targets.sh)
ifeq ($(strip $(targets)),)
$(error no buildable services found under services/*/cmd)
endif

GOOS        ?= linux
GOARCH      ?= amd64
CGO_ENABLED ?= 0
LDFLAGS     ?= -s -w

GOPLS_VERSION ?= v0.25.0

# Optional scope: target=<service>
ifdef target
ifeq ($(filter $(target),$(targets)),)
$(error unknown target '$(target)'; known: $(targets))
endif
GO_PKG            := ./services/$(target)/...
GO_FMT_PATH       := ./services/$(target)
AQUA_CHECK_TARGET := $(target)
ifneq ($(wildcard proto/aqua/$(target)/.),)
PROTO_PATH_ARGS := --path proto/aqua/$(target)
HAS_PROTO       := 1
else
PROTO_PATH_ARGS :=
HAS_PROTO       := 0
endif
else
GO_PKG            := ./...
GO_FMT_PATH       := .
AQUA_CHECK_TARGET :=
PROTO_PATH_ARGS   :=
HAS_PROTO         := 1
endif

CHECK_SCRIPTS := $(sort $(wildcard scripts/checks/check_*.sh))
BUILD_TARGETS := $(addprefix build-,$(targets))

.PHONY: build run gen fmt lint test check clean tools new-service help print-targets
.PHONY: gen.proto gen.go fmt.go fmt.proto lint.go lint.proto lint.custom test.unit test.coverage
.PHONY: $(BUILD_TARGETS)

# -----------------------------------------------------------------------------
# Public: codegen / format / lint / test / check
# -----------------------------------------------------------------------------

gen: gen.proto gen.go

fmt: fmt.go fmt.proto

lint: lint.go lint.proto lint.custom

test: test.unit

# Full local/CI gate.
check: gen fmt lint test

# -----------------------------------------------------------------------------
# Public: build / run / clean
# -----------------------------------------------------------------------------

ifeq ($(target),)
build: $(BUILD_TARGETS)
else
build: build-$(target)
endif

run:
ifndef target
	$(error Usage: make run target=<service>)
endif
	@echo "-> running $(target)"
	@CGO_ENABLED=$(CGO_ENABLED) GODEBUG=netdns=go+2 POD_IP=127.0.0.1 \
		go run ./services/$(target)/cmd -config-dir=./config

clean:
	@rm -f "$(BIN_DIR)"/*/"$(BINARY)"

# -----------------------------------------------------------------------------
# Public: misc
# -----------------------------------------------------------------------------

new-service:
ifndef name
	$(error Usage: make new-service name=<service>)
endif
	@./scaffold/new_service.sh "$(name)"

print-targets:
	@echo $(targets)

tools:
	@echo "-> syncing module tools"
	@go mod download
	@echo "-> installing gopls $(GOPLS_VERSION)"
	@env -u GOBIN -u GOOS -u GOARCH -u CGO_ENABLED go install golang.org/x/tools/gopls@$(GOPLS_VERSION)
	@command -v buf >/dev/null 2>&1 || { echo "buf not in PATH (brew install bufbuild/buf/buf)"; exit 1; }
	@echo "-> tools ready"

help:
	@echo "aqua web server"
	@echo ""
	@echo "  target=<service> scopes gen/fmt/lint/test/check  (known: $(targets))"
	@echo ""
	@echo "  make build [target=]         build binaries"
	@echo "  make run target=             run one service on host"
	@echo "  make gen [target=]           buf generate + go generate"
	@echo "  make fmt [target=]           format Go + Proto"
	@echo "  make lint [target=]          golangci-lint + buf lint + custom checks"
	@echo "  make test [target=]          unit tests"
	@echo "  make check [target=]         gen + fmt + lint + test"
	@echo "  make new-service name=       scaffold a service"
	@echo "  make clean | tools | help"
	@echo ""
	@echo "  custom checks: scripts/checks/check_*.sh (auto-discovered)"
	@echo "  single check:  AQUA_CHECK_TARGET=iam ./scripts/checks/check_wire_build_order.sh"
	@echo "  build env:     GOOS GOARCH CGO_ENABLED LDFLAGS BIN_DIR"

# =============================================================================
# Internal
# =============================================================================

# internal — codegen
gen.proto:
ifeq ($(HAS_PROTO),0)
	@echo "-> buf generate skipped (no proto/aqua/$(target))"
else
	@echo "-> buf generate $(PROTO_PATH_ARGS)"
	@buf generate $(PROTO_PATH_ARGS)
endif

gen.go:
	@echo "-> go generate $(GO_PKG)"
	@go generate $(GO_PKG)

# internal — format
fmt.go:
	@echo "-> goimports $(GO_FMT_PATH)"
	@find $(GO_FMT_PATH) -name '*.go' \
		-not -path '*/gen/*' \
		-not -name '*_gen.go' \
		-not -name 'generated.go' \
		-exec go tool goimports -w -local github.com/ipuppet/aqua/server {} +

fmt.proto:
ifeq ($(HAS_PROTO),0)
	@echo "-> buf format skipped (no proto/aqua/$(target))"
else
	@echo "-> buf format $(PROTO_PATH_ARGS)"
	@buf format -w $(PROTO_PATH_ARGS)
endif

# internal — lint
lint.go:
	@echo "-> golangci-lint $(GO_PKG)"
	@go tool golangci-lint run $(GO_PKG)

lint.proto:
ifeq ($(HAS_PROTO),0)
	@echo "-> buf lint skipped (no proto/aqua/$(target))"
else
	@echo "-> buf lint $(PROTO_PATH_ARGS)"
	@buf lint $(PROTO_PATH_ARGS)
endif

lint.custom:
ifeq ($(strip $(CHECK_SCRIPTS)),)
	@echo "-> custom checks: none"
else
	@$(foreach s,$(CHECK_SCRIPTS), \
		echo "-> custom checks: $$(basename $(s))" && \
		AQUA_CHECK_TARGET="$(AQUA_CHECK_TARGET)" bash "$(s)" &&) true
endif

# internal — test
test.unit:
	@echo "-> go test $(GO_PKG)"
	@go test $(GO_PKG)

test.coverage:
	@echo "-> go test -cover $(GO_PKG)"
	@go test -coverprofile=coverage.out $(GO_PKG)
	@go tool cover -func=coverage.out

# internal — build one binary
$(BUILD_TARGETS): build-%:
	@mkdir -p "$(BIN_DIR)/$*"
	@echo "-> build $* $(GOOS)/$(GOARCH) CGO_ENABLED=$(CGO_ENABLED)"
	@GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=$(CGO_ENABLED) \
		go build -trimpath -ldflags '$(LDFLAGS)' -o "$(BIN_DIR)/$*/$(BINARY)" ./services/$*/cmd
