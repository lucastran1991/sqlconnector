#!/bin/bash

# SQL Connector - Start Script
# Builds and starts the backend using PM2

set -e

echo "================================================"
echo "  SQL Connector - Starting Application"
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

# Create necessary directories
echo "📁 Creating directories..."
mkdir -p "$BIN_DIR"
mkdir -p "$LOG_DIR"

# Build the Go application
echo "🔨 Building Go application..."
cd "$CONNECTOR_DIR"
go build -o "$BIN_DIR/$BINARY_NAME" ./cmd/main.go

if [ $? -eq 0 ]; then
    echo "✅ Build successful"
else
    echo "❌ Build failed"
    exit 1
fi

# Check if PM2 is installed
if ! command -v pm2 &> /dev/null; then
    echo "❌ PM2 is not installed. Please install it with: npm install -g pm2"
    exit 1
fi

# Check if the app is already running
if pm2 list | grep -q "$APP_NAME"; then
    echo "⚠️  Application '$APP_NAME' is already running"
    echo "To restart, use: ./deploy.sh"
    echo "To stop, use: ./stop.sh"
    exit 1
fi

# Start the application with PM2
echo "🚀 Starting application with PM2..."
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

echo ""
echo "================================================"
echo "✨ Application started successfully!"
echo "================================================"
echo "App Name: $APP_NAME"
echo "Port: $PORT"
echo "Logs: $LOG_DIR/"
echo ""
echo "Useful commands:"
echo "  - View status: ./status.sh"
echo "  - View logs: pm2 logs $APP_NAME"
echo "  - Stop app: ./stop.sh"
echo "  - Deploy updates: ./deploy.sh"
echo "================================================"

