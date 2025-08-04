# Installation Guide

## System Requirements

- Go 1.21 or later
- Internet connection for Gemini API
- Gemini API key from Google AI Studio

## Quick Installation

### 1. Clone or Download

```bash
git clone <repository-url>
cd mcp-go-gemini
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Get Gemini API Key

1. Visit [Google AI Studio](https://aistudio.google.com/app/apikey)
2. Create a new API key
3. Copy the key

### 4. Set Environment Variable

```bash
# On macOS/Linux
export GEMINI_API_KEY="your-api-key-here"

# On Windows
set GEMINI_API_KEY=your-api-key-here
```

### 5. Build and Run

```bash
# Build
go build -o mcp-go-gemini .

# Or use the quick start script
./start.sh
```

## Using with MCP Clients

### Claude Desktop

1. Locate your Claude Desktop config file:
   - **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
   - **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`

2. Add the server configuration:

```json
{
  "mcpServers": {
    "mcp-go-gemini": {
      "command": "/full/path/to/mcp-go-gemini",
      "env": {
        "GEMINI_API_KEY": "your-gemini-api-key-here"
      }
    }
  }
}
```

3. Restart Claude Desktop

### VS Code with Cline Extension

1. Install the Cline extension
2. Open Command Palette (Cmd/Ctrl+Shift+P)
3. Run "Cline: Open Settings"
4. Add MCP server configuration

### Other MCP Clients

The server communicates via stdio, so it can work with any MCP-compatible client. Just configure the client to run the `mcp-go-gemini` binary with the appropriate environment variables.

## Verification

Test the installation with the test client:

```bash
go run test_client.go
```

This will run a series of tests to verify all tools are working correctly.

## Troubleshooting

### Common Issues

1. **"GEMINI_API_KEY environment variable is required"**
   - Make sure you've set the environment variable correctly
   - Verify the API key is valid

2. **"Failed to create Gemini client"**
   - Check your internet connection
   - Verify the API key is correct and active

3. **Build errors**
   - Ensure Go 1.21+ is installed
   - Run `go mod tidy` to update dependencies

4. **Permission denied when running**
   - Make sure the binary has execute permissions: `chmod +x mcp-go-gemini`

### Getting Help

If you encounter issues:

1. Check the logs for detailed error messages
2. Verify your API key at [Google AI Studio](https://aistudio.google.com/)
3. Ensure all dependencies are properly installed
4. Try the test client to isolate issues

## Security Notes

- Keep your API key secure and never commit it to version control
- Use environment variables or secure configuration management
- The server only accepts connections via stdio for security
- All API calls are made over HTTPS to Google's servers
