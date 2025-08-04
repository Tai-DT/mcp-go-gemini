package handlers

import (
	"context"
	"fmt"

	"mcp-go-gemini/internal/gemini"

	"github.com/mark3labs/mcp-go/mcp"
)

// Handlers contains all the MCP tool handlers
type Handlers struct {
	geminiClient *gemini.Client
}

// NewHandlers creates a new handlers instance
func NewHandlers(geminiClient *gemini.Client) *Handlers {
	return &Handlers{
		geminiClient: geminiClient,
	}
}

// HandleGenerateText handles text generation requests
func (h *Handlers) HandleGenerateText(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	prompt, err := request.RequireString("prompt")
	if err != nil {
		return mcp.NewToolResultError("prompt parameter is required"), nil
	}

	// Optional parameters
	temperature, _ := request.GetFloat("temperature")
	maxTokens, _ := request.GetInt("max_tokens")

	req := gemini.GenerateTextRequest{
		Prompt: prompt,
	}

	if temperature != nil {
		temp := float32(*temperature)
		req.Temperature = &temp
	}

	if maxTokens != nil {
		tokens := int(*maxTokens)
		req.MaxTokens = &tokens
	}

	result, err := h.geminiClient.GenerateText(ctx, req)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to generate text: %v", err)), nil
	}

	return mcp.NewToolResultText(result), nil
}

// HandleAnalyzeCode handles code analysis requests
func (h *Handlers) HandleAnalyzeCode(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	code, err := request.RequireString("code")
	if err != nil {
		return mcp.NewToolResultError("code parameter is required"), nil
	}

	language, err := request.RequireString("language")
	if err != nil {
		return mcp.NewToolResultError("language parameter is required"), nil
	}

	task, _ := request.GetString("task")
	if task == nil {
		defaultTask := "analyze"
		task = &defaultTask
	}

	req := gemini.AnalyzeCodeRequest{
		Code:     code,
		Language: language,
		Task:     *task,
	}

	result, err := h.geminiClient.AnalyzeCode(ctx, req)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to analyze code: %v", err)), nil
	}

	return mcp.NewToolResultText(result), nil
}

// HandleImproveText handles text improvement requests
func (h *Handlers) HandleImproveText(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	text, err := request.RequireString("text")
	if err != nil {
		return mcp.NewToolResultError("text parameter is required"), nil
	}

	task, _ := request.GetString("task")
	if task == nil {
		defaultTask := "improve"
		task = &defaultTask
	}

	req := gemini.ImproveTextRequest{
		Text: text,
		Task: *task,
	}

	result, err := h.geminiClient.ImproveText(ctx, req)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to improve text: %v", err)), nil
	}

	return mcp.NewToolResultText(result), nil
}

// HandleTranslateText handles translation requests
func (h *Handlers) HandleTranslateText(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	text, err := request.RequireString("text")
	if err != nil {
		return mcp.NewToolResultError("text parameter is required"), nil
	}

	sourceLang, err := request.RequireString("source_language")
	if err != nil {
		return mcp.NewToolResultError("source_language parameter is required"), nil
	}

	targetLang, err := request.RequireString("target_language")
	if err != nil {
		return mcp.NewToolResultError("target_language parameter is required"), nil
	}

	req := gemini.TranslateTextRequest{
		Text:       text,
		SourceLang: sourceLang,
		TargetLang: targetLang,
	}

	result, err := h.geminiClient.TranslateText(ctx, req)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to translate text: %v", err)), nil
	}

	return mcp.NewToolResultText(result), nil
}

// HandleAnswerQuestion handles question answering requests
func (h *Handlers) HandleAnswerQuestion(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	question, err := request.RequireString("question")
	if err != nil {
		return mcp.NewToolResultError("question parameter is required"), nil
	}

	context_text, _ := request.GetString("context")
	contextStr := ""
	if context_text != nil {
		contextStr = *context_text
	}

	req := gemini.AnswerQuestionRequest{
		Question: question,
		Context:  contextStr,
	}

	result, err := h.geminiClient.AnswerQuestion(ctx, req)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to answer question: %v", err)), nil
	}

	return mcp.NewToolResultText(result), nil
}

// HandleGenerateCode handles code generation requests
func (h *Handlers) HandleGenerateCode(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	description, err := request.RequireString("description")
	if err != nil {
		return mcp.NewToolResultError("description parameter is required"), nil
	}

	language, err := request.RequireString("language")
	if err != nil {
		return mcp.NewToolResultError("language parameter is required"), nil
	}

	framework, _ := request.GetString("framework")
	frameworkStr := ""
	if framework != nil {
		frameworkStr = *framework
	}

	req := gemini.GenerateCodeRequest{
		Description: description,
		Language:    language,
		Framework:   frameworkStr,
	}

	result, err := h.geminiClient.GenerateCode(ctx, req)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to generate code: %v", err)), nil
	}

	return mcp.NewToolResultText(result), nil
}

// HandleSummarizeDocument handles document summarization requests
func (h *Handlers) HandleSummarizeDocument(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	content, err := request.RequireString("content")
	if err != nil {
		return mcp.NewToolResultError("content parameter is required"), nil
	}

	length, _ := request.GetString("length")
	lengthStr := "medium"
	if length != nil {
		lengthStr = *length
	}

	req := gemini.SummarizeDocumentRequest{
		Content: content,
		Length:  lengthStr,
	}

	result, err := h.geminiClient.SummarizeDocument(ctx, req)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("Failed to summarize document: %v", err)), nil
	}

	return mcp.NewToolResultText(result), nil
}
