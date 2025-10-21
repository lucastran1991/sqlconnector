#!/bin/bash

# SQL Connector - Status Script
# Shows the current status and logs of the application

# Configuration
APP_NAME="sqlconnector-api"
LOG_DIR="/Users/mac/studio/sqlconnector/connector/logs"

echo "================================================"
echo "  SQL Connector - Application Status"
echo "================================================"
echo ""

# Check if PM2 is installed
if ! command -v pm2 &> /dev/null; then
    echo "❌ PM2 is not installed"
    exit 1
fi

# Show PM2 status
echo "📊 PM2 Process Status:"
echo "----------------------------------------"
pm2 list
echo ""

# Check if the app is running
if pm2 list | grep -q "$APP_NAME"; then
    echo "📋 Detailed Information:"
    echo "----------------------------------------"
    pm2 describe "$APP_NAME"
    echo ""
    
    echo "📝 Recent Logs (last 20 lines):"
    echo "----------------------------------------"
    if [ -f "$LOG_DIR/sqlconnector-out.log" ]; then
        tail -n 20 "$LOG_DIR/sqlconnector-out.log"
    else
        echo "No logs available yet"
    fi
    echo ""
    
    echo "⚠️  Recent Errors (last 10 lines):"
    echo "----------------------------------------"
    if [ -f "$LOG_DIR/sqlconnector-error.log" ]; then
        ERROR_COUNT=$(wc -l < "$LOG_DIR/sqlconnector-error.log" 2>/dev/null || echo "0")
        if [ "$ERROR_COUNT" -gt 0 ]; then
            tail -n 10 "$LOG_DIR/sqlconnector-error.log"
        else
            echo "No errors logged"
        fi
    else
        echo "No error logs available"
    fi
else
    echo "⚠️  Application '$APP_NAME' is not running"
    echo ""
    echo "To start the application, use: ./start.sh"
fi

echo ""
echo "================================================"
echo "Useful commands:"
echo "  - Start: ./start.sh"
echo "  - Stop: ./stop.sh"
echo "  - Deploy: ./deploy.sh"
echo "  - Live logs: pm2 logs $APP_NAME"
echo "  - Monitor: pm2 monit"
echo "================================================"

