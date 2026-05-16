#!/bin/bash
# ============================================================
# Guarani Markets — Oracle Cloud Free Tier Setup Script
# Ubuntu 22.04 (ARM or AMD64)
# ============================================================
set -euo pipefail

APP_USER="guarani"
APP_DIR="/opt/guarani"
SERVICE_NAME="guarani-markets"
BINARY_NAME="guarani-markets"

echo "=== Guarani Markets Setup ==="

# ── System dependencies ───────────────────────────────────────
echo "[1/7] Installing system dependencies..."
sudo apt-get update -qq
sudo apt-get install -y -qq \
    gcc \
    sqlite3 \
    curl \
    wget \
    ufw

# ── Go installation ───────────────────────────────────────────
echo "[2/7] Installing Go..."
GO_VERSION="1.22.3"
ARCH=$(uname -m)
if [ "$ARCH" = "aarch64" ]; then
    GO_ARCH="arm64"
else
    GO_ARCH="amd64"
fi

wget -q "https://go.dev/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz" -O /tmp/go.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf /tmp/go.tar.gz
rm /tmp/go.tar.gz

export PATH=$PATH:/usr/local/go/bin
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc

# ── App user and directories ──────────────────────────────────
echo "[3/7] Creating app user and directories..."
sudo useradd -r -s /bin/false -d $APP_DIR $APP_USER 2>/dev/null || true
sudo mkdir -p $APP_DIR/{data,bin,logs}
sudo chown -R $APP_USER:$APP_USER $APP_DIR

# ── Build binary ──────────────────────────────────────────────
echo "[4/7] Building binary..."
cd /tmp
if [ -d "guarani-markets" ]; then
    rm -rf guarani-markets
fi

# Copy source (assumes you've uploaded it)
# In CI/CD, replace this with git clone or artifact download
cp -r ~/guarani-markets /tmp/guarani-markets 2>/dev/null || {
    echo "ERROR: Source not found at ~/guarani-markets"
    echo "Upload your source code first: scp -r ./guarani-markets user@server:~/"
    exit 1
}

cd /tmp/guarani-markets
CGO_ENABLED=1 /usr/local/go/bin/go build \
    -ldflags="-s -w" \
    -o $APP_DIR/bin/$BINARY_NAME \
    ./cmd/server

sudo chown $APP_USER:$APP_USER $APP_DIR/bin/$BINARY_NAME
sudo chmod +x $APP_DIR/bin/$BINARY_NAME

# ── Environment file ──────────────────────────────────────────
echo "[5/7] Creating environment file..."
if [ ! -f "$APP_DIR/.env" ]; then
    ADMIN_KEY=$(openssl rand -hex 32)
    sudo tee $APP_DIR/.env > /dev/null <<EOF
PORT=8080
DB_PATH=$APP_DIR/data/guarani.db
ADMIN_API_KEY=$ADMIN_KEY
CORS_ORIGINS=*
LOG_LEVEL=info
DEFAULT_FEE_BPS=650
EOF
    sudo chown $APP_USER:$APP_USER $APP_DIR/.env
    sudo chmod 600 $APP_DIR/.env
    echo ""
    echo "  *** SAVE THIS ADMIN API KEY: $ADMIN_KEY ***"
    echo ""
fi

# ── Systemd service ───────────────────────────────────────────
echo "[6/7] Creating systemd service..."
sudo tee /etc/systemd/system/$SERVICE_NAME.service > /dev/null <<EOF
[Unit]
Description=Guarani Markets Financial Core
After=network.target
StartLimitIntervalSec=0

[Service]
Type=simple
User=$APP_USER
Group=$APP_USER
WorkingDirectory=$APP_DIR
EnvironmentFile=$APP_DIR/.env
ExecStart=$APP_DIR/bin/$BINARY_NAME
Restart=always
RestartSec=5
StandardOutput=append:$APP_DIR/logs/app.log
StandardError=append:$APP_DIR/logs/error.log

# Security hardening
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ReadWritePaths=$APP_DIR/data $APP_DIR/logs

# Resource limits (Oracle Free Tier: 1 OCPU, 1 GB RAM)
MemoryMax=512M
CPUQuota=80%

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable $SERVICE_NAME
sudo systemctl start $SERVICE_NAME

# ── Firewall ──────────────────────────────────────────────────
echo "[7/7] Configuring firewall..."
sudo ufw allow 22/tcp   # SSH
sudo ufw allow 8080/tcp # App
sudo ufw --force enable

# ── Status ────────────────────────────────────────────────────
echo ""
echo "=== Setup Complete ==="
echo ""
sudo systemctl status $SERVICE_NAME --no-pager
echo ""
echo "Endpoints:"
echo "  Health: http://$(curl -s ifconfig.me):8080/api/v1/health"
echo ""
echo "Logs:"
echo "  sudo journalctl -u $SERVICE_NAME -f"
echo "  tail -f $APP_DIR/logs/app.log"
echo ""
echo "Management:"
echo "  sudo systemctl restart $SERVICE_NAME"
echo "  sudo systemctl stop $SERVICE_NAME"
