# viewio-go

A Go client library for [View.io](https://view.io) Assistant API with RAG (Retrieval Augmented Generation) support.

## Features

- ✅ Simple, clean API
- ✅ Streaming and non-streaming chat
- ✅ RAG support with source documents
- ✅ Multi-turn conversation support
- ✅ **Tool integration** with automatic execution loop
- ✅ Go functions and external commands as tools
- ✅ Command-line tool included
- ✅ Zero dependencies (just standard library)

## Installation

```bash
go get github.com/mwhite42/viewio-go
```

## Quick Start

### As a Library

```go
package main

import (
    "context"
    "fmt"
    "log"

    viewio "github.com/mwhite42/viewio-go"
)

func main() {
    // Create client
    client := viewio.NewClient(
        "http://your-instance:9000",        // baseURL
        "your-tenant-guid",                  // tenantGUID
        "your-chat-guid",                    // chatGUID
        "",                                   // authToken (empty for public)
    )

    // Send a message
    resp, err := client.Chat(context.Background(), []viewio.Message{
        {Role: "user", Content: "What is the capital of France?"},
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(resp.Response)
}
```

### As a Command-Line Tool

```bash
# Install the CLI
go install github.com/mwhite42/viewio-go/cmd/viewio-chat@latest

# Configure
export VIEWIO_BASE_URL="http://your-instance:9000"
export VIEWIO_TENANT_GUID="your-tenant-guid"
export VIEWIO_CHAT_GUID="your-chat-guid"

# Use it!
viewio-chat "What is 2+2?"
viewio-chat "Tell me about zoning regulations"
```

## Usage

### Non-Streaming Chat

```go
resp, err := client.Chat(ctx, []viewio.Message{
    {Role: "user", Content: "Hello!"},
})

fmt.Println(resp.Response)
fmt.Printf("Retrieved %d source documents\n", len(resp.SourceDocuments))
```

### Streaming Chat

```go
err := client.ChatStream(ctx,
    []viewio.Message{{Role: "user", Content: "Count to 5"}},
    func(token string) {
        fmt.Print(token) // Tokens arrive in real-time
    },
    func(stats viewio.StreamStats) {
        fmt.Printf("\nTokens: %d, Time: %.2fs\n",
            stats.InferenceStats.TokenCount,
            stats.InferenceStats.TotalTime)
    },
)
```

### Multi-Turn Conversations

```go
messages := []viewio.Message{
    {Role: "user", Content: "My name is Alice."},
}

// First exchange
resp, _ := client.Chat(ctx, messages)

// Add assistant response to history
messages = append(messages, viewio.Message{
    Role:    "assistant",
    Content: resp.Response,
})

// Continue conversation
messages = append(messages, viewio.Message{
    Role:    "user",
    Content: "What's my name?",
})

resp, _ = client.Chat(ctx, messages)
fmt.Println(resp.Response) // "Your name is Alice."
```

### Access RAG Source Documents

```go
resp, _ := client.Chat(ctx, messages)

for _, doc := range resp.SourceDocuments {
    fmt.Printf("Source: %s (similarity: %.3f)\n",
        doc.Source, doc.Similarity)
    fmt.Printf("Content: %s\n\n", doc.Content)
}
```

### Tool Integration (NEW!)

Enable LLMs to call Go functions or external commands using prompt engineering:

```go
// Create a tool registry
registry := viewio.NewToolRegistry()

// Register a Go function as a tool
registry.RegisterFunction(
    "get_weather",
    "Get the current weather for a city",
    map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "city": map[string]interface{}{"type": "string"},
        },
        "required": []string{"city"},
    },
    func(ctx context.Context, args map[string]interface{}) (string, error) {
        city := args["city"].(string)
        // Call weather API...
        return "Sunny, 72°F", nil
    },
)

// Register an external command as a tool
registry.RegisterCommand(
    "list_files",
    "List files in a directory",
    map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "directory": map[string]interface{}{"type": "string"},
        },
    },
    "ls",
    []string{"-la", "{{.directory}}"}, // Argument substitution
)

// Use ChatWithTools for automatic tool execution
resp, err := client.ChatWithTools(ctx,
    []viewio.Message{{Role: "user", Content: "What's the weather in SF?"}},
    registry,
    &viewio.ChatWithToolsOptions{
        MaxIterations:       10,
        ToolCallingChatGUID: "chatonly-guid", // Optional: Use separate ChatOnly assistant for faster tool calling
    },
)
```

**How it works:**
1. Tools are described in a system prompt with JSON Schema
2. LLM responds with tool calls in JSON format
3. Tools execute locally (Go functions or shell commands)
4. Results feed back to LLM automatically
5. Loop continues until LLM provides final answer

**Performance optimization (recommended):**
- Use a separate ChatOnly assistant (no RAG) for the tool calling loop
- Use your RAG-enabled assistant only for the final answer
- This is 3-5x faster and produces cleaner tool calls
- Configure via `ToolCallingChatGUID` option (see examples/tools/)

See [examples/tools/](examples/tools/) for a complete demo with dual-client pattern.

## API Reference

### Types

```go
type Client struct { ... }

type Message struct {
    Role    string // "user", "assistant", "system"
    Content string
}

type ChatResponse struct {
    Response        string
    SourceDocuments []SourceDocument
    Context         string
    CitationMap     interface{}
}

type SourceDocument struct {
    Content      string
    Source       string
    DocumentGuid string
    Similarity   float64
    Metadata     map[string]interface{}
}

type StreamStats struct {
    SourceDocuments []SourceDocument
    LLMContext      string
    InferenceStats  struct {
        TimeToFirstToken float64
        GenerationTime   float64
        TokenCount       int
        TotalTime        float64
        TokensPerSecond  float64
        Reranked         bool
    }
}

// Tool integration types
type Tool struct {
    Name        string
    Description string
    Parameters  map[string]interface{} // JSON Schema
    Function    ToolFunction           // Go function
    Command     *ToolCommand           // External command
}

type ToolCall struct {
    ID        string
    Name      string
    Arguments map[string]interface{}
}

type ToolResult struct {
    ToolCallID string
    ToolName   string
    Result     string
    Error      string
}
```

### Client Methods

```go
// Create new client
func NewClient(baseURL, tenantGUID, chatGUID, authToken string) *Client

// Non-streaming chat
func (c *Client) Chat(ctx context.Context, messages []Message) (*ChatResponse, error)

// Streaming chat
func (c *Client) ChatStream(
    ctx context.Context,
    messages []Message,
    onToken func(string),
    onStats func(StreamStats),
) error

// Chat with automatic tool execution (NEW!)
func (c *Client) ChatWithTools(
    ctx context.Context,
    messages []Message,
    registry *ToolRegistry,
    opts *ChatWithToolsOptions,
) (*ChatResponse, error)
```

### Tool Registry Methods

```go
// Create new tool registry
func NewToolRegistry() *ToolRegistry

// Register a Go function as a tool
func (r *ToolRegistry) RegisterFunction(
    name, description string,
    parameters map[string]interface{},
    fn ToolFunction,
) error

// Register an external command as a tool
func (r *ToolRegistry) RegisterCommand(
    name, description string,
    parameters map[string]interface{},
    command string,
    args []string,
) error
```

## Command-Line Tool

See [cmd/viewio-chat/README.md](cmd/viewio-chat/README.md) for full CLI documentation.

### Quick CLI Examples

```bash
# Simple question
viewio-chat "What is the capital of France?"

# Save to file
viewio-chat "Explain zoning" > answer.txt

# Pipe to other commands
viewio-chat "List the key points" | grep "point"

# Suppress source count
viewio-chat "What is 2+2?" 2>/dev/null
```

## Examples

Complete examples are in the [`examples/`](examples/) directory:

- [`examples/simple/`](examples/simple/) - Basic chat features (streaming, multi-turn, RAG)
- [`examples/tools/`](examples/tools/) - Tool integration with Go functions and external commands

To run:

```bash
# Basic example
cd examples/simple
go run main.go

# Tool integration example
cd examples/tools
go run main.go
```

## Configuration

### Environment Variables

```bash
export VIEWIO_BASE_URL="http://your-instance:9000"
export VIEWIO_TENANT_GUID="your-tenant-guid"
export VIEWIO_CHAT_GUID="your-chat-guid"
export VIEWIO_AUTH_TOKEN="your-token"  # Optional for public chats
```

### Chat Assistants

This library works with pre-configured chat assistants in View.io. Each chat assistant (identified by `chatGUID`) has:

- LLM provider and model settings
- Vector database configuration (for RAG)
- Embedding model
- RAG parameters (reranking, context, etc.)
- System prompts

Chat assistants must be created through the View.io admin interface before using this client.

## Authentication

- **Public chats**: No auth token needed, pass empty string
- **Private chats**: Pass auth token as 4th parameter to `NewClient()`

## Architecture

```
Go Client
   └─> View.io Chat Assistant (pre-configured)
       ├─> LLM (OpenAI, Anthropic, Ollama, etc.)
       └─> Vector DB (for RAG context retrieval)
```

## Requirements

- Go 1.21 or later
- Access to a View.io instance
- Pre-configured chat assistant GUID

## License

MIT License - see [LICENSE](LICENSE) file for details

## Contributing

Contributions welcome! Please feel free to submit a Pull Request.

## Support

For issues and questions:
- GitHub Issues: https://github.com/mwhite42/viewio-go/issues
- View.io Documentation: https://docs.view.io

## See Also

- [View.io Documentation](https://docs.view.io)
- [Command-Line Tool README](cmd/viewio-chat/README.md)
- [Examples](examples/)
