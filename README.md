# viewio-go

A Go client library for [View.io](https://view.io) Assistant API with RAG (Retrieval Augmented Generation) support.

## Features

- ✅ Simple, clean API
- ✅ Streaming and non-streaming chat
- ✅ RAG support with source documents
- ✅ Multi-turn conversation support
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

- [`examples/simple/`](examples/simple/) - Full demonstration of all features

To run:

```bash
cd examples/simple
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
