#!/bin/bash

# Quick start script for MCP Go Gemini Server

set -e

echo "🚀 MCP Go Gemini Server Quick Start"
echo "==================================="

# Check if API key is set
if [ -z "$GEMINI_API_KEY" ]; then
    echo "❌ GEMINI_API_KEY environment variable is not set"
    echo ""
    echo "📝 To set up your API key:"
    echo "1. Get your API key from: https://aistudio.google.com/app/apikey"
    echo "2. Export it as environment variable:"
    echo "   export GEMINI_API_KEY='your-api-key-here'"
    echo ""
    echo "3. Then run this script again"
    exit 1
fi

echo "✅ GEMINI_API_KEY is set"

# Check if binary exists
if [ ! -f "./mcp-go-gemini" ]; then
    echo "🔨 Building MCP Go Gemini Server..."
    go build -o mcp-go-gemini .
    echo "✅ Build completed"
fi

echo ""
echo "🎯 Available Tools:"
echo "  • generate_text     - Generate text using Gemini AI"
echo "  • analyze_code      - Analyze, explain, or review code"
echo "  • improve_text      - Improve text quality"
echo "  • translate_text    - Translate between languages"
echo "  • answer_question   - Answer questions with AI"
echo "  • generate_code     - Generate code from descriptions"
echo "  • summarize_document - Summarize documents"
echo ""
echo "🚀 Starting MCP Go Gemini Server..."
echo "📡 Server is ready for MCP client connections via stdio"
echo ""

# Start the server
./mcp-go-gemini
