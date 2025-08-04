package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"mcp-go-gemini/internal/config"
	"mcp-go-gemini/internal/gemini"
	"mcp-go-gemini/internal/handlers"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("Shutdown signal received")
		cancel()
	}()

	// Initialize Gemini client
	geminiClient, err := gemini.NewClient(ctx, cfg.GeminiAPIKey)
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}
	defer geminiClient.Close()

	// Create handlers
	h := handlers.NewHandlers(geminiClient)

	// Create MCP server
	s := server.NewMCPServer(
		cfg.ServerName,
		cfg.ServerVersion,
		server.WithRecovery(),
	)

	// Register tools
	registerTools(s, h)

	// Start the server
	log.Printf("Starting %s v%s", cfg.ServerName, cfg.ServerVersion)
	log.Println("Server is ready to accept connections via stdio")
	
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func registerTools(s *server.MCPServer, h *handlers.Handlers) {
	// 1. Generate Text Tool
	generateTextTool := mcp.NewTool("generate_text",
		mcp.WithDescription("Generate text using Gemini AI model"),
		mcp.WithString("prompt",
			mcp.Required(),
			mcp.Description("The text prompt to generate content from"),
		),
		mcp.WithNumber("temperature",
			mcp.Description("Temperature for text generation (0.0 to 1.0, default: 0.7)"),
		),
		mcp.WithNumber("max_tokens",
			mcp.Description("Maximum number of tokens to generate"),
		),
	)
	s.AddTool(generateTextTool, h.HandleGenerateText)

	// 2. Analyze Code Tool
	analyzeCodeTool := mcp.NewTool("analyze_code",
		mcp.WithDescription("Analyze, explain, or review code using Gemini AI"),
		mcp.WithString("code",
			mcp.Required(),
			mcp.Description("The source code to analyze"),
		),
		mcp.WithString("language",
			mcp.Required(),
			mcp.Description("Programming language of the code (e.g., go, python, javascript)"),
		),
		mcp.WithString("task",
			mcp.Description("Type of analysis: analyze, explain, review, optimize"),
			mcp.Enum("analyze", "explain", "review", "optimize"),
		),
	)
	s.AddTool(analyzeCodeTool, h.HandleAnalyzeCode)

	// 3. Improve Text Tool
	improveTextTool := mcp.NewTool("improve_text",
		mcp.WithDescription("Improve text quality using Gemini AI"),
		mcp.WithString("text",
			mcp.Required(),
			mcp.Description("The text to improve"),
		),
		mcp.WithString("task",
			mcp.Description("Type of improvement: grammar, style, clarity, formal, casual"),
			mcp.Enum("grammar", "style", "clarity", "formal", "casual"),
		),
	)
	s.AddTool(improveTextTool, h.HandleImproveText)

	// 4. Translate Text Tool
	translateTextTool := mcp.NewTool("translate_text",
		mcp.WithDescription("Translate text between languages using Gemini AI"),
		mcp.WithString("text",
			mcp.Required(),
			mcp.Description("The text to translate"),
		),
		mcp.WithString("source_language",
			mcp.Required(),
			mcp.Description("Source language (e.g., English, Vietnamese, Spanish)"),
		),
		mcp.WithString("target_language",
			mcp.Required(),
			mcp.Description("Target language (e.g., English, Vietnamese, Spanish)"),
		),
	)
	s.AddTool(translateTextTool, h.HandleTranslateText)

	// 5. Answer Question Tool
	answerQuestionTool := mcp.NewTool("answer_question",
		mcp.WithDescription("Answer questions using Gemini AI"),
		mcp.WithString("question",
			mcp.Required(),
			mcp.Description("The question to answer"),
		),
		mcp.WithString("context",
			mcp.Description("Additional context to help answer the question"),
		),
	)
	s.AddTool(answerQuestionTool, h.HandleAnswerQuestion)

	// 6. Generate Code Tool
	generateCodeTool := mcp.NewTool("generate_code",
		mcp.WithDescription("Generate code using Gemini AI"),
		mcp.WithString("description",
			mcp.Required(),
			mcp.Description("Description of what the code should do"),
		),
		mcp.WithString("language",
			mcp.Required(),
			mcp.Description("Programming language (e.g., go, python, javascript)"),
		),
		mcp.WithString("framework",
			mcp.Description("Framework or library to use (optional)"),
		),
	)
	s.AddTool(generateCodeTool, h.HandleGenerateCode)

	// 7. Summarize Document Tool
	summarizeDocumentTool := mcp.NewTool("summarize_document",
		mcp.WithDescription("Summarize documents using Gemini AI"),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("The document content to summarize"),
		),
		mcp.WithString("length",
			mcp.Description("Length of summary: short, medium, long"),
			mcp.Enum("short", "medium", "long"),
		),
	)
	s.AddTool(summarizeDocumentTool, h.HandleSummarizeDocument)

	log.Println("Registered 7 tools:")
	log.Println("  - generate_text: Generate text using Gemini AI")
	log.Println("  - analyze_code: Analyze, explain, or review code")
	log.Println("  - improve_text: Improve text quality")
	log.Println("  - translate_text: Translate text between languages")
	log.Println("  - answer_question: Answer questions with AI")
	log.Println("  - generate_code: Generate code from descriptions")
	log.Println("  - summarize_document: Summarize documents")
}
