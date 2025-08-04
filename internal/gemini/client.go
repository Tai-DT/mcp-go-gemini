package gemini

import (
	"context"
	"fmt"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// Client wraps the Gemini API client
type Client struct {
	client *genai.Client
}

// NewClient creates a new Gemini client
func NewClient(ctx context.Context, apiKey string) (*Client, error) {
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &Client{
		client: client,
	}, nil
}

// Close closes the Gemini client
func (c *Client) Close() error {
	return c.client.Close()
}

// GenerateTextRequest represents a text generation request
type GenerateTextRequest struct {
	Prompt      string
	Temperature *float32
	MaxTokens   *int
}

// GenerateText generates text using Gemini
func (c *Client) GenerateText(ctx context.Context, req GenerateTextRequest) (string, error) {
	model := c.client.GenerativeModel("gemini-2.5-flash")
	
	// Configure generation parameters
	if req.Temperature != nil {
		model.SetTemperature(*req.Temperature)
	}
	if req.MaxTokens != nil {
		model.SetMaxOutputTokens(int32(*req.MaxTokens))
	}

	resp, err := model.GenerateContent(ctx, genai.Text(req.Prompt))
	if err != nil {
		return "", fmt.Errorf("failed to generate text: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no response candidates")
	}

	candidate := resp.Candidates[0]
	if candidate.Content == nil || len(candidate.Content.Parts) == 0 {
		return "", fmt.Errorf("no content parts in response")
	}

	// Extract text from the first part
	if textPart, ok := candidate.Content.Parts[0].(genai.Text); ok {
		return string(textPart), nil
	}

	return "", fmt.Errorf("unexpected content type in response")
}

// AnalyzeCodeRequest represents a code analysis request
type AnalyzeCodeRequest struct {
	Code     string
	Language string
	Task     string // "analyze", "explain", "review", "optimize"
}

// AnalyzeCode analyzes code using Gemini
func (c *Client) AnalyzeCode(ctx context.Context, req AnalyzeCodeRequest) (string, error) {
	var prompt string
	switch req.Task {
	case "analyze":
		prompt = fmt.Sprintf("Analyze this %s code and explain what it does:\n\n```%s\n%s\n```", req.Language, req.Language, req.Code)
	case "explain":
		prompt = fmt.Sprintf("Explain this %s code in detail, including its logic and purpose:\n\n```%s\n%s\n```", req.Language, req.Language, req.Code)
	case "review":
		prompt = fmt.Sprintf("Review this %s code and suggest improvements, identify potential bugs, and comment on best practices:\n\n```%s\n%s\n```", req.Language, req.Language, req.Code)
	case "optimize":
		prompt = fmt.Sprintf("Suggest optimizations for this %s code:\n\n```%s\n%s\n```", req.Language, req.Language, req.Code)
	default:
		prompt = fmt.Sprintf("Analyze this %s code:\n\n```%s\n%s\n```", req.Language, req.Language, req.Code)
	}

	return c.GenerateText(ctx, GenerateTextRequest{
		Prompt: prompt,
	})
}

// TranslateTextRequest represents a translation request
type TranslateTextRequest struct {
	Text       string
	SourceLang string
	TargetLang string
}

// TranslateText translates text using Gemini
func (c *Client) TranslateText(ctx context.Context, req TranslateTextRequest) (string, error) {
	prompt := fmt.Sprintf("Translate the following text from %s to %s:\n\n%s", req.SourceLang, req.TargetLang, req.Text)
	
	return c.GenerateText(ctx, GenerateTextRequest{
		Prompt: prompt,
	})
}

// ImproveTextRequest represents a text improvement request
type ImproveTextRequest struct {
	Text string
	Task string // "grammar", "style", "clarity", "formal", "casual"
}

// ImproveText improves text using Gemini
func (c *Client) ImproveText(ctx context.Context, req ImproveTextRequest) (string, error) {
	var prompt string
	switch req.Task {
	case "grammar":
		prompt = fmt.Sprintf("Fix grammar and spelling errors in this text:\n\n%s", req.Text)
	case "style":
		prompt = fmt.Sprintf("Improve the writing style of this text:\n\n%s", req.Text)
	case "clarity":
		prompt = fmt.Sprintf("Rewrite this text to make it clearer and more understandable:\n\n%s", req.Text)
	case "formal":
		prompt = fmt.Sprintf("Rewrite this text in a formal tone:\n\n%s", req.Text)
	case "casual":
		prompt = fmt.Sprintf("Rewrite this text in a casual, friendly tone:\n\n%s", req.Text)
	default:
		prompt = fmt.Sprintf("Improve this text:\n\n%s", req.Text)
	}

	return c.GenerateText(ctx, GenerateTextRequest{
		Prompt: prompt,
	})
}

// AnswerQuestionRequest represents a question answering request
type AnswerQuestionRequest struct {
	Question string
	Context  string
}

// AnswerQuestion answers questions using Gemini
func (c *Client) AnswerQuestion(ctx context.Context, req AnswerQuestionRequest) (string, error) {
	var prompt string
	if req.Context != "" {
		prompt = fmt.Sprintf("Based on the following context, answer this question:\n\nContext: %s\n\nQuestion: %s", req.Context, req.Question)
	} else {
		prompt = fmt.Sprintf("Answer this question: %s", req.Question)
	}

	return c.GenerateText(ctx, GenerateTextRequest{
		Prompt: prompt,
	})
}

// GenerateCodeRequest represents a code generation request
type GenerateCodeRequest struct {
	Description string
	Language    string
	Framework   string
}

// GenerateCode generates code using Gemini
func (c *Client) GenerateCode(ctx context.Context, req GenerateCodeRequest) (string, error) {
	var prompt string
	if req.Framework != "" {
		prompt = fmt.Sprintf("Generate %s code using %s framework for the following requirement:\n\n%s", req.Language, req.Framework, req.Description)
	} else {
		prompt = fmt.Sprintf("Generate %s code for the following requirement:\n\n%s", req.Language, req.Description)
	}

	return c.GenerateText(ctx, GenerateTextRequest{
		Prompt: prompt,
	})
}

// SummarizeDocumentRequest represents a document summarization request
type SummarizeDocumentRequest struct {
	Content string
	Length  string // "short", "medium", "long"
}

// SummarizeDocument summarizes documents using Gemini
func (c *Client) SummarizeDocument(ctx context.Context, req SummarizeDocumentRequest) (string, error) {
	var prompt string
	switch req.Length {
	case "short":
		prompt = fmt.Sprintf("Provide a brief summary (1-2 sentences) of this document:\n\n%s", req.Content)
	case "medium":
		prompt = fmt.Sprintf("Provide a medium-length summary (1 paragraph) of this document:\n\n%s", req.Content)
	case "long":
		prompt = fmt.Sprintf("Provide a detailed summary of this document:\n\n%s", req.Content)
	default:
		prompt = fmt.Sprintf("Summarize this document:\n\n%s", req.Content)
	}

	return c.GenerateText(ctx, GenerateTextRequest{
		Prompt: prompt,
	})
}
