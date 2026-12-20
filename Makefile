GO ?= go
PNPM ?= pnpm
CONFIG ?= config.yaml
DESKTOP_DEV_PORT ?= 5174

CLI_VERSION ?= dev
CLI_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
CLI_BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
CLI_LDFLAGS = -X github.com/incurl/nodra-desk/internal/cli.Version=$(CLI_VERSION) -X github.com/incurl/nodra-desk/internal/cli.Commit=$(CLI_COMMIT) -X github.com/incurl/nodra-desk/internal/cli.BuildDate=$(CLI_BUILD_DATE)

.PHONY: generate bindings frontend-install frontend-build desktop-build desktop desktop-dev-build desktop-dev server-build server cli-build cli cli-install dev test fmt vet

generate:
	$(GO) run entgo.io/ent/cmd/ent generate ./ent/schema
	$(MAKE) bindings

bindings:
	wails3 generate bindings -ts -f "-tags desktop" ./cmd/desktop ./internal/transport/desktop

frontend-install:
	cd frontend && $(PNPM) install

frontend-build: bindings
	cd frontend && $(PNPM) build

desktop-build: frontend-build
	mkdir -p build
	$(GO) build -buildvcs=false -tags desktop -o build/nodra-desk ./cmd/desktop

desktop: desktop-build
	NODRA_DESK_CONFIG=$(CONFIG) ./build/nodra-desk

desktop-dev-build: bindings
	mkdir -p build
	$(GO) build -buildvcs=false -tags desktop -o build/nodra-desk-dev ./cmd/desktop

# Start desktop development with managed frontend and desktop sessions.
desktop-dev: desktop-dev-build
	@set -eu; \
	frontend_pid=; \
	desktop_pid=; \
	stop_session() { \
		sid="$$1"; \
		[ -n "$$sid" ] || return 0; \
		pkill -TERM -s "$$sid" 2>/dev/null || true; \
		sleep 1; \
		pkill -KILL -s "$$sid" 2>/dev/null || true; \
	}; \
	cleanup() { \
		trap - EXIT INT TERM; \
		stop_session "$$desktop_pid"; \
		stop_session "$$frontend_pid"; \
		if [ -n "$$desktop_pid" ]; then wait "$$desktop_pid" 2>/dev/null || true; fi; \
		if [ -n "$$frontend_pid" ]; then wait "$$frontend_pid" 2>/dev/null || true; fi; \
	}; \
	trap 'exit 130' INT; \
	trap 'exit 143' TERM; \
	trap cleanup EXIT; \
	setsid sh -c 'cd frontend && exec $(PNPM) exec vite --host 127.0.0.1 --port $(DESKTOP_DEV_PORT) --strictPort' & frontend_pid=$$!; \
	ready=0; tries=0; \
	while [ "$$tries" -lt 120 ]; do \
		if curl --fail --silent http://127.0.0.1:$(DESKTOP_DEV_PORT)/ >/dev/null; then ready=1; break; fi; \
		if ! kill -0 "$$frontend_pid" 2>/dev/null; then wait "$$frontend_pid"; exit 1; fi; \
		tries=$$((tries + 1)); sleep 0.25; \
	done; \
	if [ "$$ready" -ne 1 ]; then echo 'Desktop frontend did not become ready on port $(DESKTOP_DEV_PORT)' >&2; exit 1; fi; \
	echo 'Launching Nodra Desk desktop with frontend hot reload'; \
	setsid sh -c 'exec env FRONTEND_DEVSERVER_URL=http://127.0.0.1:$(DESKTOP_DEV_PORT) NODRA_DESK_CONFIG=$(CONFIG) WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1 ./build/nodra-desk-dev' & desktop_pid=$$!; \
	wait "$$desktop_pid"

server-build:
	mkdir -p build
	$(GO) build -buildvcs=false -o build/nodra-desk-server ./cmd/server

server: server-build
	NODRA_DESK_CONFIG=$(CONFIG) ./build/nodra-desk-server

# Build the standalone Nodra CLI.
cli-build:
	mkdir -p build
	$(GO) build -buildvcs=false -ldflags "$(CLI_LDFLAGS)" -o build/nodra ./cmd/nodra

# Build and execute the CLI. Pass arguments with CLI_ARGS, e.g. make cli CLI_ARGS="doctor".
cli: cli-build
	./build/nodra $(CLI_ARGS)

# Install the CLI into GOBIN (or GOPATH/bin).
cli-install:
	$(GO) install -buildvcs=false -ldflags "$(CLI_LDFLAGS)" ./cmd/nodra

# Start the API and frontend development servers.
dev:
	@set -eu; \
	server_pid=; \
	frontend_pid=; \
	stop_session() { \
		sid="$$1"; \
		[ -n "$$sid" ] || return 0; \
		pkill -TERM -s "$$sid" 2>/dev/null || true; \
		sleep 1; \
		pkill -KILL -s "$$sid" 2>/dev/null || true; \
	}; \
	cleanup() { \
		trap - EXIT INT TERM; \
		stop_session "$$frontend_pid"; \
		if [ -n "$$frontend_pid" ]; then wait "$$frontend_pid" 2>/dev/null || true; fi; \
		if [ -n "$$server_pid" ]; then \
			kill -TERM "$$server_pid" 2>/dev/null || true; \
			wait "$$server_pid" 2>/dev/null || true; \
		fi; \
	}; \
	trap 'exit 130' INT; \
	trap 'exit 143' TERM; \
	trap cleanup EXIT; \
	if ! curl --fail --silent http://127.0.0.1:8080/healthz >/dev/null; then \
		mkdir -p build; \
		$(GO) build -buildvcs=false -o build/nodra-desk-server ./cmd/server; \
		NODRA_DESK_CONFIG=$(CONFIG) ./build/nodra-desk-server & server_pid=$$!; \
		ready=0; tries=0; \
		while [ "$$tries" -lt 120 ]; do \
			if curl --fail --silent http://127.0.0.1:8080/healthz >/dev/null; then ready=1; break; fi; \
			if ! kill -0 "$$server_pid" 2>/dev/null; then wait "$$server_pid"; exit 1; fi; \
			tries=$$((tries + 1)); sleep 0.25; \
		done; \
		if [ "$$ready" -ne 1 ]; then echo 'API did not become ready at 127.0.0.1:8080' >&2; exit 1; fi; \
	else \
		echo 'Using API already listening at 127.0.0.1:8080'; \
	fi; \
	if curl --fail --silent http://127.0.0.1:5173/ >/dev/null; then \
		echo 'Frontend is already running at http://127.0.0.1:5173/'; \
		if [ -n "$$server_pid" ]; then wait "$$server_pid"; fi; \
		exit 0; \
	fi; \
	echo 'Starting frontend at http://127.0.0.1:5173/'; \
	setsid sh -c 'cd frontend && exec $(PNPM) dev --host 127.0.0.1' & frontend_pid=$$!; \
	wait "$$frontend_pid"

test:
	$(GO) test ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './frontend/node_modules/*')

vet:
	$(GO) vet ./...
