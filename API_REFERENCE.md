# API Reference

## Tools Overview

MCP Go Gemini Server provides 7 powerful tools that leverage Google's Gemini AI:

## 1. generate_text

Generates text using Gemini AI with customizable parameters.

**Parameters:**
- `prompt` (required, string): The text prompt to generate content from
- `temperature` (optional, number): Controls randomness (0.0-1.0, default: 0.7)
- `max_tokens` (optional, number): Maximum tokens to generate

**Example:**
```json
{
  "name": "generate_text",
  "arguments": {
    "prompt": "Write a technical blog post about Go concurrency",
    "temperature": 0.8,
    "max_tokens": 500
  }
}
```

## 2. analyze_code

Analyzes, explains, or reviews code using Gemini AI.

**Parameters:**
- `code` (required, string): The source code to analyze
- `language` (required, string): Programming language (go, python, javascript, etc.)
- `task` (optional, string): Type of analysis
  - `analyze`: General analysis (default)
  - `explain`: Detailed explanation
  - `review`: Code review with suggestions
  - `optimize`: Optimization suggestions

**Example:**
```json
{
  "name": "analyze_code",
  "arguments": {
    "code": "func quickSort(arr []int) []int {\n    // implementation\n}",
    "language": "go",
    "task": "optimize"
  }
}
```

## 3. improve_text

Improves text quality using various enhancement techniques.

**Parameters:**
- `text` (required, string): The text to improve
- `task` (optional, string): Type of improvement
  - `grammar`: Fix grammar and spelling
  - `style`: Improve writing style
  - `clarity`: Make text clearer
  - `formal`: Convert to formal tone
  - `casual`: Convert to casual tone

**Example:**
```json
{
  "name": "improve_text",
  "arguments": {
    "text": "i think go is good language for backend",
    "task": "formal"
  }
}
```

## 4. translate_text

Translates text between different languages.

**Parameters:**
- `text` (required, string): Text to translate
- `source_language` (required, string): Source language
- `target_language` (required, string): Target language

**Example:**
```json
{
  "name": "translate_text",
  "arguments": {
    "text": "Go is a powerful programming language",
    "source_language": "English",
    "target_language": "Vietnamese"
  }
}
```

## 5. answer_question

Answers questions using Gemini AI, optionally with context.

**Parameters:**
- `question` (required, string): The question to answer
- `context` (optional, string): Additional context to help answer

**Example:**
```json
{
  "name": "answer_question",
  "arguments": {
    "question": "What are the benefits of using Go for microservices?",
    "context": "We are building a distributed system with high concurrency requirements"
  }
}
```

## 6. generate_code

Generates code from natural language descriptions.

**Parameters:**
- `description` (required, string): What the code should do
- `language` (required, string): Programming language
- `framework` (optional, string): Framework or library to use

**Example:**
```json
{
  "name": "generate_code",
  "arguments": {
    "description": "Create a REST API endpoint that returns user information",
    "language": "go",
    "framework": "gin"
  }
}
```

## 7. summarize_document

Summarizes documents with different levels of detail.

**Parameters:**
- `content` (required, string): Document content to summarize
- `length` (optional, string): Summary length
  - `short`: 1-2 sentences
  - `medium`: 1 paragraph (default)
  - `long`: Detailed summary

**Example:**
```json
{
  "name": "summarize_document",
  "arguments": {
    "content": "Long technical document about Go programming...",
    "length": "short"
  }
}
```

## Response Format

All tools return responses in MCP format:

**Success Response:**
```json
{
  "isError": false,
  "content": [
    {
      "type": "text",
      "text": "Generated content here..."
    }
  ]
}
```

**Error Response:**
```json
{
  "isError": true,
  "content": [
    {
      "type": "text", 
      "text": "Error message describing what went wrong"
    }
  ]
}
```

## Rate Limits

The server respects Gemini API rate limits:
- Requests per minute: Varies by API tier
- Tokens per minute: Varies by API tier
- The server handles rate limiting gracefully and returns appropriate errors

## Best Practices

### For Text Generation
- Use specific, clear prompts for better results
- Adjust temperature based on creativity needs (lower for factual, higher for creative)
- Set appropriate max_tokens to control response length

### For Code Analysis
- Provide complete, compilable code snippets when possible
- Specify the correct programming language
- Use specific task types for targeted analysis

### For Translation
- Be explicit about language names (e.g., "Vietnamese" not "VN")
- Provide context for technical terms if needed
- Consider cultural nuances for formal/informal text

### For Error Handling
- Always check the `isError` field in responses
- Implement retry logic for temporary failures
- Handle rate limiting gracefully in your client

## Configuration

### Environment Variables
- `GEMINI_API_KEY`: Required. Your Gemini API key
- `SERVER_NAME`: Optional. Custom server name
- `SERVER_VERSION`: Optional. Custom server version

### Model Configuration
The server uses `gemini-2.5-flash` model by default, which provides:
- Fast response times
- High quality text generation
- Support for multiple languages
- Code understanding capabilities
- Multimodal support (text input)
