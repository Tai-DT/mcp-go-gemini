package config

import (
	"fmt"
	"os"
)

// Config holds the application configuration
type Config struct {
	GeminiAPIKey string
	ServerName   string
	ServerVersion string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY environment variable is required")
	}

	return &Config{
		GeminiAPIKey:  apiKey,
		ServerName:    "MCP Go Gemini Server",
		ServerVersion: "1.0.0",
	}, nil
}
