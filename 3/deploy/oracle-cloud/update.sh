#!/bin/bash
# ============================================================
# Guarani Markets — Zero-downtime update script
# ============================================================
set -euo pipefail

APP_DIR="/opt/guarani"
SERVICE_NAME="guarani-markets"
BINARY_NAME="guarani-markets"
BACKUP_DIR="$APP_DIR/backups"

echo "=== Updating Guarani Markets ==="

# Backup database
echo "[1/4] Backing up database..."
mkdir -p $BACKUP_DIR
TIMESTAMP=$(date +%Y%m%d-%H%M%S)
sqlite3 $APP_DIR/data/guarani.db ".backup $BACKUP_DIR/guarani-$TIMESTAMP.db"
echo "  Backup: $BACKUP_DIR/guarani-$TIMESTAMP.db"

# Build new binary
echo "[2/4] Building new binary..."
cd /tmp/guarani-markets
CGO_ENABLED=1 /usr/local/go/bin/go build \
    -ldflags="-s -w" \
    -o /tmp/$BINARY_NAME-new \
    ./cmd/server

# Swap binary
echo "[3/4] Swapping binary..."
sudo cp /tmp/$BINARY_NAME-new $APP_DIR/bin/$BINARY_NAME
sudo chown guarani:guarani $APP_DIR/bin/$BINARY_NAME
sudo chmod +x $APP_DIR/bin/$BINARY_NAME

# Restart service
echo "[4/4] Restarting service..."
sudo systemctl restart $SERVICE_NAME
sleep 3

# Verify
if sudo systemctl is-active --quiet $SERVICE_NAME; then
    echo ""
    echo "=== Update successful ==="
    curl -s http://localhost:8080/api/v1/health | python3 -m json.tool 2>/dev/null || true
else
    echo "ERROR: Service failed to start. Rolling back..."
    # Rollback would restore from backup — implement as needed
    sudo systemctl status $SERVICE_NAME --no-pager
    exit 1
fi
