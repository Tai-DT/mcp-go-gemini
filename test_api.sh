#!/bin/bash

# Test MCP Go Gemini Server với API key thực

echo "🧪 Testing MCP Go Gemini Server with real API"
echo "=============================================="

# Set API key
export GEMINI_API_KEY="AIzaSyC0MdgM40z_WUtT75DXtsQLCiAuo1TfOwk"

echo "✅ API Key set"

# Build nếu chưa có binary
if [ ! -f "./mcp-go-gemini" ]; then
    echo "🔨 Building MCP Go Gemini Server..."
    go build -o mcp-go-gemini .
fi

echo "🧪 Running quick API test..."

# Tạo test client đơn giản
cat > quick_test.go << 'EOF'
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"mcp-go-gemini/internal/gemini"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY not set")
	}

	fmt.Println("🔌 Connecting to Gemini API...")
	client, err := gemini.NewClient(ctx, apiKey)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	fmt.Println("✅ Connected successfully!")

	// Test text generation
	fmt.Println("🎯 Testing text generation...")
	req := gemini.GenerateTextRequest{
		Prompt: "Say hello in 3 different languages",
	}

	result, err := client.GenerateText(ctx, req)
	if err != nil {
		log.Fatalf("Failed to generate text: %v", err)
	}

	fmt.Printf("🎉 Success! Response: %s\n", result[:min(100, len(result))])
	fmt.Println("✅ API test completed successfully!")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
EOF

# Chạy test
echo "🚀 Running API test..."
go run quick_test.go

# Cleanup
rm -f quick_test.go

echo ""
echo "🎉 API test completed! Server is ready for Docker."
