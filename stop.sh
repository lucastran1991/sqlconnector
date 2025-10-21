#!/bin/bash

# SQL Connector - Stop Script
# Stops and removes the application from PM2

set -e

echo "================================================"
echo "  SQL Connector - Stopping Application"
echo "================================================"
echo ""

# Configuration
APP_NAME="sqlconnector-api"

# Check if PM2 is installed
if ! command -v pm2 &> /dev/null; then
    echo "❌ PM2 is not installed"
    exit 1
fi

# Check if the app is running
if ! pm2 list | grep -q "$APP_NAME"; then
    echo "⚠️  Application '$APP_NAME' is not running"
    exit 0
fi

# Stop the application
echo "🛑 Stopping application..."
pm2 stop "$APP_NAME"

# Delete from PM2 process list
echo "🗑️  Removing from PM2 process list..."
pm2 delete "$APP_NAME"

# Save PM2 configuration
pm2 save

echo ""
echo "================================================"
echo "✅ Application stopped successfully!"
echo "================================================"
echo ""
echo "To start the application again, use: ./start.sh"
echo "================================================"

