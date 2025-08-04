#!/bin/bash

# MCP Go Gemini Server installation script

set -e

echo "🚀 Installing MCP Go Gemini Server..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or later."
    echo "Visit: https://golang.org/dl/"
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.21"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "❌ Go version $GO_VERSION is too old. Please install Go $REQUIRED_VERSION or later."
    exit 1
fi

echo "✅ Go version $GO_VERSION detected"

# Create installation directory
INSTALL_DIR="$HOME/.local/bin"
mkdir -p "$INSTALL_DIR"

# Download dependencies
echo "📦 Downloading dependencies..."
go mod tidy

# Build the binary
echo "🔨 Building binary..."
go build -o "$INSTALL_DIR/mcp-go-gemini" .

# Make executable
chmod +x "$INSTALL_DIR/mcp-go-gemini"

echo "✅ Installation completed!"
echo ""
echo "📍 Binary installed to: $INSTALL_DIR/mcp-go-gemini"
echo ""
echo "🔧 Setup instructions:"
echo "1. Get your Gemini API key from: https://aistudio.google.com/app/apikey"
echo "2. Set environment variable: export GEMINI_API_KEY='your-api-key'"
echo "3. Run the server: $INSTALL_DIR/mcp-go-gemini"
echo ""
echo "💡 To add to PATH, add this line to your ~/.bashrc or ~/.zshrc:"
echo "export PATH=\"\$PATH:$INSTALL_DIR\""
