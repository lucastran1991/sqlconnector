#!/bin/bash

# SQL Connector - Deploy Script
# Stops current process, builds, and restarts the application

set -e

echo "================================================"
echo "  SQL Connector - Deployment"
echo "================================================"
echo ""

# Configuration
APP_NAME="sqlconnector-api"
ROOT_DIR="/Users/mac/studio/sqlconnector"
CONNECTOR_DIR="$ROOT_DIR/connector"
BIN_DIR="$CONNECTOR_DIR/bin"
BINARY_NAME="sqlconnector"
LOG_DIR="$CONNECTOR_DIR/logs"
PORT="${PORT:-8080}"

# Check if PM2 is installed
if ! command -v pm2 &> /dev/null; then
    echo "❌ PM2 is not installed. Please install it with: npm install -g pm2"
    exit 1
fi

# Step 1: Stop current process if running
echo "Step 1: Stopping current process..."
if pm2 list | grep -q "$APP_NAME"; then
    pm2 stop "$APP_NAME" 2>/dev/null || true
    pm2 delete "$APP_NAME" 2>/dev/null || true
    echo "✅ Stopped existing process"
else
    echo "ℹ️  No existing process found"
fi
echo ""

# Step 2: Create necessary directories
echo "Step 2: Creating directories..."
mkdir -p "$BIN_DIR"
mkdir -p "$LOG_DIR"
echo "✅ Directories ready"
echo ""

# Step 3: Build the application
echo "Step 3: Building Go application..."
cd "$CONNECTOR_DIR"
go build -o "$BIN_DIR/$BINARY_NAME" ./cmd/main.go

if [ $? -eq 0 ]; then
    echo "✅ Build successful"
else
    echo "❌ Build failed"
    exit 1
fi
echo ""

# Step 4: Start with PM2
echo "Step 4: Starting application with PM2..."
cd "$CONNECTOR_DIR"
pm2 start "$BIN_DIR/$BINARY_NAME" \
    --name "$APP_NAME" \
    --cwd "$CONNECTOR_DIR" \
    --log "$LOG_DIR/sqlconnector.log" \
    --output "$LOG_DIR/sqlconnector-out.log" \
    --error "$LOG_DIR/sqlconnector-error.log" \
    --time \
    -- \
    --env PORT="$PORT"

# Save PM2 configuration
pm2 save

echo "✅ Application started"
echo ""

# Step 5: Show status
echo "Step 5: Verifying deployment..."
sleep 2
pm2 describe "$APP_NAME" | head -n 20

echo ""
echo "================================================"
echo "🎉 Deployment completed successfully!"
echo "================================================"
echo "App Name: $APP_NAME"
echo "Port: $PORT"
echo "Logs: $LOG_DIR/"
echo ""
echo "Useful commands:"
echo "  - View status: ./status.sh"
echo "  - View logs: pm2 logs $APP_NAME"
echo "  - Stop app: ./stop.sh"
echo "================================================"

