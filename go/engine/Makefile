# Engine subproject. Self-contained on purpose: the engine is its own Go module,
# so its build and test commands live with it rather than in the root Makefile.

.PHONY: help all build test race vet fmt check run dev describe probe tidy clean \
        port-free web web-bundle web-dev web-test web-deps web-toolchain web-clean protocol protocol-check \
        lint lint-md lint-go

# A bare `make` explains itself rather than doing something unasked.
.DEFAULT_GOAL := help

SPEC ?= examples/bridge-keeper-mock.json
ADDR ?= :8080

help: ## List the targets worth knowing about
	@echo "Engine — a ChatGameLab game engine as a standalone Go module."
	@echo
	@echo "Targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z0-9_-]+:.*?## / {printf "  \033[1m%-16s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo
	@echo "Variables:"
	@echo "  SPEC=<file>      the game to run              (default: $(SPEC))"
	@echo "  ADDR=<addr>      listen address               (default: $(ADDR))"
	@echo "  ROUNDS=<n>       rounds per model, for probe  (default: $(ROUNDS))"
	@echo
	@echo "Examples:"
	@echo "  make dev                                  play against the mock platform, no key needed"
	@echo "  make dev SPEC=examples/stopped-clock.json    play against OpenAI, key from --api-key or ~/.chatgamelab/config.yaml"
	@echo "  make describe SPEC=examples/bridge-quest.json  print a genre's wiring and exit"

all: check

check: fmt lint protocol-check test race ## Everything a change must pass before it is committed

build: web-bundle ## Compile every package
	go build ./...

test: web-bundle ## Run the tests
	go test ./... -count=1

race: web-bundle ## Run the tests under the race detector, which a concurrent graph is not optional about
	go test ./... -count=1 -race

vet: web-bundle ## Report suspicious constructs
	go vet ./...

fmt: ## Format the Go sources in place
	gofmt -l -w .

lint: vet lint-md lint-go ## Run every linter: go vet, markdownlint, and brokkr

# Rules live in .markdownlint.jsonc, which editors read too, so a document that
# passes here shows no warnings there either.
MARKDOWNLINT := $(shell command -v markdownlint 2>/dev/null)

lint-md: ## Lint the Markdown documents, prose wrapped at 80
ifndef MARKDOWNLINT
	@echo "markdownlint is required to lint the documents, and was not found." >&2
	@echo "  install it: brew install markdownlint-cli"                        >&2
	@echo "          or: npm install -g markdownlint-cli"                      >&2
	@exit 1
endif
	markdownlint '**/*.md'

# brokkr's full gate reports as a warning for now; only comment length fails
# the build.
BROKKR := $(shell command -v brokkr 2>/dev/null)

lint-go: ## Run brokkr: every linter as a warning, comment length strict
ifndef BROKKR
	@echo "brokkr is required to lint the sources, and was not found." >&2
	@echo "  install it from https://github.com/flocko-motion/sindri"     >&2
	@exit 1
endif
	-@brokkr lint --tail 20
	brokkr lint comment-length

# --- Running ----------------------------------------------------------------

dev: web port-free ## Build the playback-engine, then serve it with a session ready to play
	@go run ./cmd/engineserver -addr $(ADDR) $(SPEC)

run: web-bundle port-free ## Serve a session, the playback-engine bundled but not checked
	@go run ./cmd/engineserver -addr $(ADDR) $(SPEC)

# The port is usually held by a server from the last run, so the useful thing is
# to say which one and offer to end it — rather than fail with an errno and
# leave somebody to find the process themselves.
PORT = $(lastword $(subst :, ,$(ADDR)))

port-free: ## Report whatever holds the dev port, and offer to end it
	@pids=`lsof -ti tcp:$(PORT) -sTCP:LISTEN 2>/dev/null`; \
	if [ -z "$$pids" ]; then exit 0; fi; \
	echo "Port $(PORT) is already in use by:"; \
	ps -o pid=,etime=,command= -p $$pids 2>/dev/null | cut -c1-110 | sed 's/^/  /'; \
	echo; \
	if [ ! -t 0 ]; then \
		echo "Nothing was asked, because this is not a terminal. Free it, or pass ADDR=:8081." >&2; \
		exit 1; \
	fi; \
	printf "Stop it and carry on? [y/N] "; \
	read -r reply; \
	case "$$reply" in \
		[yY]*) ;; \
		*) echo "Left running. Pass ADDR=:8081 to use another port." >&2; exit 1 ;; \
	esac; \
	kill $$pids 2>/dev/null; \
	for _ in 1 2 3 4 5 6 7 8 9 10; do \
		sleep 0.2; \
		still=`lsof -ti tcp:$(PORT) -sTCP:LISTEN 2>/dev/null`; \
		[ -z "$$still" ] && break; \
	done; \
	still=`lsof -ti tcp:$(PORT) -sTCP:LISTEN 2>/dev/null`; \
	if [ -n "$$still" ]; then \
		echo "Asked it to stop and it has not; killing outright." >&2; \
		kill -9 $$still 2>/dev/null; \
		sleep 0.3; \
	fi

describe: web-bundle ## Print a genre's wiring and exit
	@go run ./cmd/engineserver -describe $(SPEC)

# Real calls on the keys in ~/.chatgamelab/config.yaml, so it costs money and
# is never part of `make test`.
ROUNDS ?= 10

probe: ## Measure how reliably each story model answers a structured turn (real keys, costs money)
	@go run ./cmd/probe -rounds $(ROUNDS)

# --- Protocol ---------------------------------------------------------------
# The session protocol is a WebSocket, which OpenAPI cannot describe, so the
# contract that matters is the event message. It is generated from the Go types
# that define it rather than mirrored by hand. The generator compiles the
# engine, which embeds the bundle, so the bundle is built first, from the
# protocol as it stands; `web` bundles again once it is regenerated.

protocol: web-bundle ## Regenerate the TypeScript view of the wire protocol
	go run ./cmd/gen-protocol

protocol-check: web-bundle ## Fail if the generated protocol is stale
	@go run ./cmd/gen-protocol -check

# --- Playback-engine --------------------------------------------------------
# Sources live in frontend/engine, with the frontend's packages, and build into
# web/dist, which Go embeds. dist is gitignored build output, so every target
# that compiles Go builds it first; schemaf's own commands do the same through
# build:go in frontend/package.json.

FRONTEND := ../../frontend
NODE := $(shell command -v node 2>/dev/null)
NPM  := $(shell command -v npm 2>/dev/null)

web: protocol web-deps ## Typecheck, test and bundle the playback-engine into web/dist
	@cd $(FRONTEND) && npm run engine:typecheck && npm run engine:test && npm run build:go

web-bundle: web-deps ## Bundle the playback-engine into web/dist, nothing else
	@cd $(FRONTEND) && npm run --silent build:go

web-test: protocol web-deps ## Run the playback-engine's own tests
	@cd $(FRONTEND) && npm run engine:test

web-dev: protocol web-deps ## Bundle the playback-engine unminified, for reading a stack trace
	@cd $(FRONTEND) && DEV=1 npm run build:go

# npm writes node_modules/.package-lock.json on every install, so a lockfile
# newer than it has changed since.
web-deps: web-toolchain
	@cd $(FRONTEND) && [ node_modules/.package-lock.json -nt package-lock.json ] || npm ci

web-toolchain:
ifndef NODE
	@echo "node is required to build the playback-engine, and was not found." >&2
	@echo "  install Node 22 or newer: https://nodejs.org/"                   >&2
	@exit 1
endif
ifndef NPM
	@echo "npm is required to build the playback-engine, and was not found."  >&2
	@echo "  it normally ships with Node: https://nodejs.org/"                >&2
	@exit 1
endif
	@:

# --- Housekeeping -----------------------------------------------------------

tidy: ## Tidy the module's dependencies
	go mod tidy

web-clean: ## Remove the playback-engine's build output and compiled tests
	rm -rf web/dist $(FRONTEND)/engine/.test

clean: ## Clear the Go build and test caches
	go clean -cache -testcache ./...
