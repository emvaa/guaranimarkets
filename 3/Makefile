.PHONY: build run test test-race lint clean deps tidy docker-build docker-run setup

# ── Config ────────────────────────────────────────────────────
BINARY=guarani-markets
BUILD_DIR=./bin
CMD_DIR=./cmd/server
GO=go
GOFLAGS=-ldflags="-s -w"

# ── Build ─────────────────────────────────────────────────────
build:
	@echo "Building $(BINARY)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 $(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY) $(CMD_DIR)
	@echo "Binary: $(BUILD_DIR)/$(BINARY)"

build-linux:
	@echo "Building for Linux (Oracle Cloud)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY)-linux $(CMD_DIR)

# ── Run ───────────────────────────────────────────────────────
run:
	@mkdir -p data
	$(GO) run $(CMD_DIR)/main.go

run-prod: build
	@mkdir -p data
	$(BUILD_DIR)/$(BINARY)

# ── Test ──────────────────────────────────────────────────────
test:
	CGO_ENABLED=0 $(GO) test ./... -v -count=1

test-race:
	CGO_ENABLED=0 $(GO) test ./... -race -count=1

test-cover:
	CGO_ENABLED=0 $(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-amm:
	CGO_ENABLED=0 $(GO) test ./internal/amm/... -v

test-ledger:
	CGO_ENABLED=0 $(GO) test ./internal/ledger/... -v

test-bet:
	CGO_ENABLED=0 $(GO) test ./internal/bet/... -v

test-resolution:
	CGO_ENABLED=0 $(GO) test ./internal/resolution/... -v

# ── Dependencies ──────────────────────────────────────────────
deps:
	$(GO) mod download

tidy:
	$(GO) mod tidy

# ── Lint ──────────────────────────────────────────────────────
lint:
	@which golangci-lint > /dev/null || (echo "Install golangci-lint: https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run ./...

# ── Database ──────────────────────────────────────────────────
db-reset:
	@echo "Resetting database..."
	@rm -f data/guarani.db data/guarani.db-wal data/guarani.db-shm
	@echo "Database reset. Run 'make run' to re-migrate."

db-shell:
	sqlite3 data/guarani.db

db-backup:
	@mkdir -p backups
	sqlite3 data/guarani.db ".backup backups/guarani-$(shell date +%Y%m%d-%H%M%S).db"
	@echo "Backup created in backups/"

# ── Docker ────────────────────────────────────────────────────
docker-build:
	docker build -t guarani-markets:latest .

docker-run:
	docker run -p 8080:8080 \
		-v $(PWD)/data:/app/data \
		-e ADMIN_API_KEY=$(ADMIN_API_KEY) \
		guarani-markets:latest

# ── Setup ─────────────────────────────────────────────────────
setup:
	@echo "Setting up Guarani Markets..."
	@cp -n .env.example .env || true
	@mkdir -p data
	$(GO) mod download
	@echo "Done. Edit .env and run 'make run'"

# ── Clean ─────────────────────────────────────────────────────
clean:
	@rm -rf $(BUILD_DIR) coverage.out coverage.html
	@echo "Cleaned"
