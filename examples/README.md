# MCP Go Gemini Server Examples

Đây là một số ví dụ về cách sử dụng MCP Go Gemini Server.

## 1. Tạo văn bản

```json
{
  "method": "tools/call",
  "params": {
    "name": "generate_text",
    "arguments": {
      "prompt": "Viết một bài thơ ngắn về ngôn ngữ lập trình Go",
      "temperature": 0.7,
      "max_tokens": 200
    }
  }
}
```

## 2. Phân tích mã nguồn

```json
{
  "method": "tools/call",
  "params": {
    "name": "analyze_code",
    "arguments": {
      "code": "func fibonacci(n int) int {\n    if n <= 1 {\n        return n\n    }\n    return fibonacci(n-1) + fibonacci(n-2)\n}",
      "language": "go",
      "task": "review"
    }
  }
}
```

## 3. Cải thiện văn bản

```json
{
  "method": "tools/call",
  "params": {
    "name": "improve_text",
    "arguments": {
      "text": "tôi muốn học lập trình go vì nó nhanh và đơn giản",
      "task": "formal"
    }
  }
}
```

## 4. Dịch thuật

```json
{
  "method": "tools/call",
  "params": {
    "name": "translate_text",
    "arguments": {
      "text": "Go is a programming language developed by Google",
      "source_language": "English",
      "target_language": "Vietnamese"
    }
  }
}
```

## 5. Trả lời câu hỏi

```json
{
  "method": "tools/call",
  "params": {
    "name": "answer_question",
    "arguments": {
      "question": "Go là gì và tại sao nó phổ biến?",
      "context": "Go là ngôn ngữ lập trình được phát triển bởi Google, có tính năng concurrency mạnh mẽ"
    }
  }
}
```

## 6. Tạo mã nguồn

```json
{
  "method": "tools/call",
  "params": {
    "name": "generate_code",
    "arguments": {
      "description": "Tạo một HTTP server đơn giản với endpoint /hello",
      "language": "go",
      "framework": "net/http"
    }
  }
}
```

## 7. Tóm tắt tài liệu

```json
{
  "method": "tools/call",
  "params": {
    "name": "summarize_document",
    "arguments": {
      "content": "Go, also known as Golang, is an open source programming language developed by Google. It was designed by Robert Griesemer, Rob Pike, and Ken Thompson. Go is syntactically similar to C, but with memory safety, garbage collection, structural typing, and CSP-style concurrency.",
      "length": "short"
    }
  }
}
```

## Sử dụng với MCP Client

### Với Claude Desktop

Thêm cấu hình sau vào file `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "mcp-go-gemini": {
      "command": "/path/to/mcp-go-gemini",
      "env": {
        "GEMINI_API_KEY": "your-api-key-here"
      }
    }
  }
}
```

### Với VS Code + Cline

Cấu hình MCP server trong Cline extension:

1. Mở Command Palette (Cmd+Shift+P)
2. Chọn "Cline: Open Settings"
3. Thêm MCP server configuration

### Với MCP Client trực tiếp

```bash
# Khởi chạy server
export GEMINI_API_KEY="your-api-key"
./mcp-go-gemini

# Server sẽ giao tiếp qua stdio
```
