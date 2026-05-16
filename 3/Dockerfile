# ============================================================
# Guarani Markets — Production Dockerfile
# Multi-stage build: Go binary with modernc/sqlite (no CGO needed)
# Target: Oracle Cloud Free Tier (ARM64 or AMD64), Ubuntu/Alpine
# ============================================================

# ── Build stage ───────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

# No CGO needed — using modernc/sqlite (pure Go)
ENV CGO_ENABLED=0
ENV GOOS=linux

WORKDIR /build

# Cache dependencies separately from source
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build with size optimizations
RUN go build \
    -ldflags="-s -w" \
    -trimpath \
    -o /build/bin/guarani-markets \
    ./cmd/server

# ── Runtime stage ─────────────────────────────────────────────
FROM alpine:3.19

# ca-certificates: for HTTPS outbound calls
# tzdata: for correct timezone handling
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S guarani && \
    adduser -S guarani -G guarani

WORKDIR /app

# Copy binary only
COPY --from=builder /build/bin/guarani-markets .

# Data directory for SQLite WAL files
RUN mkdir -p /app/data && chown -R guarani:guarani /app

USER guarani

EXPOSE 8080

# Health check — hits the lightweight /ready endpoint
HEALTHCHECK \
    --interval=30s \
    --timeout=5s \
    --start-period=10s \
    --retries=3 \
    CMD wget -qO- http://localhost:8080/api/v1/ready || exit 1

ENV PORT=8080
ENV DB_PATH=/app/data/guarani.db

ENTRYPOINT ["/app/guarani-markets"]
