package main

import (
	"context"
	"log"
	"testing"

	"mcp-go-gemini/internal/config"
	"mcp-go-gemini/internal/gemini"
	"mcp-go-gemini/internal/handlers"

	"github.com/mark3labs/mcp-go/mcp"
)

// TestTools tests basic functionality of all tools
func TestTools(t *testing.T) {
	// Skip if no API key is available
	cfg, err := config.Load()
	if err != nil {
		t.Skip("Skipping integration tests: GEMINI_API_KEY not set")
	}

	ctx := context.Background()

	// Create Gemini client
	geminiClient, err := gemini.NewClient(ctx, cfg.GeminiAPIKey)
	if err != nil {
		t.Fatalf("Failed to create Gemini client: %v", err)
	}
	defer geminiClient.Close()

	// Create handlers
	h := handlers.NewHandlers(geminiClient)

	// Test GenerateText
	t.Run("GenerateText", func(t *testing.T) {
		req := mcp.CallToolRequest{
			Arguments: map[string]interface{}{
				"prompt": "Write a short poem about Go programming language",
			},
		}

		result, err := h.HandleGenerateText(ctx, req)
		if err != nil {
			t.Errorf("HandleGenerateText failed: %v", err)
		}

		if result == nil {
			t.Error("Expected result, got nil")
		}

		log.Printf("GenerateText result: %+v", result)
	})

	// Test AnalyzeCode
	t.Run("AnalyzeCode", func(t *testing.T) {
		req := mcp.CallToolRequest{
			Arguments: map[string]interface{}{
				"code":     "func main() { fmt.Println(\"Hello, World!\") }",
				"language": "go",
				"task":     "explain",
			},
		}

		result, err := h.HandleAnalyzeCode(ctx, req)
		if err != nil {
			t.Errorf("HandleAnalyzeCode failed: %v", err)
		}

		if result == nil {
			t.Error("Expected result, got nil")
		}

		log.Printf("AnalyzeCode result: %+v", result)
	})

	// Test TranslateText
	t.Run("TranslateText", func(t *testing.T) {
		req := mcp.CallToolRequest{
			Arguments: map[string]interface{}{
				"text":            "Hello, world!",
				"source_language": "English",
				"target_language": "Vietnamese",
			},
		}

		result, err := h.HandleTranslateText(ctx, req)
		if err != nil {
			t.Errorf("HandleTranslateText failed: %v", err)
		}

		if result == nil {
			t.Error("Expected result, got nil")
		}

		log.Printf("TranslateText result: %+v", result)
	})
}

// BenchmarkGenerateText benchmarks the text generation
func BenchmarkGenerateText(b *testing.B) {
	cfg, err := config.Load()
	if err != nil {
		b.Skip("Skipping benchmark: GEMINI_API_KEY not set")
	}

	ctx := context.Background()
	geminiClient, err := gemini.NewClient(ctx, cfg.GeminiAPIKey)
	if err != nil {
		b.Fatalf("Failed to create Gemini client: %v", err)
	}
	defer geminiClient.Close()

	h := handlers.NewHandlers(geminiClient)

	req := mcp.CallToolRequest{
		Arguments: map[string]interface{}{
			"prompt": "Generate a short greeting",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := h.HandleGenerateText(ctx, req)
		if err != nil {
			b.Errorf("HandleGenerateText failed: %v", err)
		}
	}
}
