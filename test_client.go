package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"mcp-go-gemini/internal/config"
	"mcp-go-gemini/internal/gemini"
	"mcp-go-gemini/internal/handlers"

	"github.com/mark3labs/mcp-go/mcp"
)

// Simple client to test MCP server functionality
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	ctx := context.Background()

	// Initialize Gemini client
	geminiClient, err := gemini.NewClient(ctx, cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}
	defer geminiClient.Close()

	// Create handlers
	h := handlers.NewHandlers(geminiClient)

	// Test different tools
	testCases := []struct {
		name    string
		handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
		request mcp.CallToolRequest
	}{
		{
			name:    "Generate Text",
			handler: h.HandleGenerateText,
			request: mcp.CallToolRequest{
				Arguments: map[string]interface{}{
					"prompt": "Write a haiku about programming in Go",
				},
			},
		},
		{
			name:    "Analyze Code",
			handler: h.HandleAnalyzeCode,
			request: mcp.CallToolRequest{
				Arguments: map[string]interface{}{
					"code":     "func fibonacci(n int) int {\n    if n <= 1 {\n        return n\n    }\n    return fibonacci(n-1) + fibonacci(n-2)\n}",
					"language": "go",
					"task":     "review",
				},
			},
		},
		{
			name:    "Translate Text",
			handler: h.HandleTranslateText,
			request: mcp.CallToolRequest{
				Arguments: map[string]interface{}{
					"text":            "Hello, how are you?",
					"source_language": "English",
					"target_language": "Vietnamese",
				},
			},
		},
	}

	fmt.Println("🧪 Testing MCP Go Gemini Server Tools")
	fmt.Println("====================================")

	for i, test := range testCases {
		fmt.Printf("\n%d. Testing %s...\n", i+1, test.name)
		fmt.Printf("   Request: %s\n", formatRequest(test.request))

		result, err := test.handler(ctx, test.request)
		if err != nil {
			fmt.Printf("   ❌ Error: %v\n", err)
			continue
		}

		if result.IsError {
			fmt.Printf("   ❌ Tool Error: %s\n", result.Content[0].Text)
			continue
		}

		fmt.Printf("   ✅ Success: %s\n", truncateText(result.Content[0].Text, 100))
	}

	fmt.Println("\n🎉 Testing completed!")
}

func formatRequest(req mcp.CallToolRequest) string {
	data, _ := json.Marshal(req.Arguments)
	return string(data)
}

func truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen] + "..."
}
