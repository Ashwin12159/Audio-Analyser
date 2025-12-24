#!/bin/bash
# Simple script to run the PCAP server

cd "$(dirname "$0")"

echo "🚀 Starting PCAP Server..."
echo "📋 Loading environment from .env"

# Check if .env exists
if [[ ! -f ".env" ]]; then
    echo "❌ .env file not found! Please create it first."
    exit 1
fi

# Load environment variables
set -a
source .env
set +a

echo "🌍 Server will run on port: ${SERVER_PORT:-8000}"
echo "🔑 SSH Key: ${SSH_KEY_PATH}"
echo ""

# Build and run the server
echo "🔧 Building server..."
if go build -o bin/pcap-server ./cmd/server/; then
    echo "✅ Build successful!"
    echo "🌐 Starting server on http://localhost:${SERVER_PORT:-8000}"
    echo "📖 Available endpoints:"
    echo "   GET  /logs?issue=<issue-name>&server=<server-id>"
    echo "   POST /logs?issue=<issue-name>&env=<environment>"
    echo ""
    echo "💡 Ctrl+C to stop the server"
    echo ""
    
    ./bin/pcap-server
else
    echo "❌ Build failed!"
    exit 1
fi
