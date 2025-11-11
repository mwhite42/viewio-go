# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

**Badge Name**: viewio-go

## Overview

viewio-go is a Go client library for the View.io Assistant API with RAG (Retrieval Augmented Generation) support. It provides both streaming and non-streaming chat capabilities and includes a command-line tool. The library has zero external dependencies (standard library only).

## Project Structure

```
viewio-go/
├── client.go              # Main client implementation with Chat() and ChatStream()
├── types.go               # Type definitions for Config, ChatResponse, SourceDocument
├── cmd/viewio-chat/       # Command-line tool for single-question queries
└── examples/simple/       # Full demo showing all library features
```

## Core Architecture

### Client Design

The library is centered around the `Client` struct which handles communication with View.io chat assistants:

- **Pre-configured assistants**: The client connects to existing chat assistants (identified by chatGUID) that are configured server-side with LLM settings, vector databases, and RAG parameters
- **Dual mode**: Supports both streaming (SSE) and non-streaming (JSON) responses
- **Stateless by default**: The client doesn't maintain conversation history; callers must pass full message history for multi-turn conversations
- **RAG support**: Automatically retrieves and returns source documents when the chat assistant has RAG enabled

### API Endpoint Pattern

All requests go to: `{baseURL}/Assistant/v1.0/tenants/{tenantGUID}/assistant/chat/{chatGUID}`

Note: The `/Assistant/` path uses capital 'A' - this is correct and matches the actual API.

### Message Flow

1. **Non-streaming** (`Chat()`):
   - POST with `stream: false`
   - Single JSON response with full text + source documents

2. **Streaming** (`ChatStream()`):
   - POST with `stream: true`, Accept: text/event-stream
   - SSE stream with: tokens → `[END_OF_TEXT_STREAM]` marker → stats (includes source docs)
   - Callbacks: `onToken(string)` for each token, `onStats(StreamStats)` for final metadata

### Type System

- **Message**: Conversation message with role ("user", "assistant", "system") and content
- **ChatResponse**: Non-streaming response with text, source documents, context
- **StreamStats**: Streaming metadata including inference timing, token count, tokens/sec, reranking info
- **SourceDocument**: RAG retrieved document with content, source, similarity score, metadata
- **Config**: Assistant configuration (RAG settings, LLM provider, embeddings, reranking)

## Development Commands

### Build and Test

```bash
# Build the library (check for compilation errors)
go build .

# Build the CLI tool
go build -o viewio-chat cmd/viewio-chat/main.go

# Install CLI to PATH
go install github.com/mwhite42/viewio-go/cmd/viewio-chat@latest

# Run the example demo
cd examples/simple
go run main.go

# Check for issues
go vet ./...
go fmt ./...
```

### Testing the Library

```bash
# Set up environment for testing
export VIEWIO_BASE_URL="http://your-instance:9000"
export VIEWIO_TENANT_GUID="your-tenant-guid"
export VIEWIO_CHAT_GUID="your-chat-guid"

# Test CLI
./viewio-chat "What is 2+2?"

# Run full demo
cd examples/simple && go run main.go
```

### Working with Go Modules

```bash
# Update dependencies (none currently, stdlib only)
go mod tidy

# Verify module
go mod verify
```

## Important Implementation Details

### Multi-turn Conversations

The library doesn't maintain state. For conversation history:

```go
messages := []viewio.Message{{Role: "user", Content: "My name is Alice"}}
resp, _ := client.Chat(ctx, messages)

// Add assistant response to history
messages = append(messages, viewio.Message{
    Role: "assistant",
    Content: resp.Response,
})

// Continue conversation
messages = append(messages, viewio.Message{Role: "user", Content: "What's my name?"})
resp, _ = client.Chat(ctx, messages)
```

### Streaming Parsing

The SSE parser in `ChatStream()` handles three data types:
1. `{"token": "..."}` - Individual tokens during generation
2. `[END_OF_TEXT_STREAM]` - Marker indicating text generation complete
3. Stats object - Final metadata with source documents and inference timing

### Error Handling

- HTTP non-200 responses return error with status code and body
- Network errors, JSON parsing errors, and context cancellation all propagate as Go errors
- The CLI tool exits with non-zero status on errors

### Authentication

- Public chats: Pass empty string as authToken
- Private chats: Pass token which gets set as `x-token` header

## CLI Tool (cmd/viewio-chat)

Single-purpose tool for one-off questions:
- Reads config from environment variables (VIEWIO_BASE_URL, VIEWIO_TENANT_GUID, VIEWIO_CHAT_GUID)
- Joins all command-line args as the question
- Prints response to stdout, source count to stderr (for easy piping)
- Does not maintain conversation history between invocations

## Code Style

- Uses standard Go conventions (gofmt, golint-compliant)
- Exported types and functions have doc comments
- Field names in JSON structs match API exactly (some use PascalCase like "SourceDocuments")
- Context-aware: All API calls accept `context.Context` for cancellation/timeouts
- Zero dependencies: Uses only Go standard library

## Making Changes

When adding features:
1. New API calls should follow the existing pattern in `client.go`
2. New types should go in `types.go` with proper JSON tags
3. Update examples if adding significant functionality
4. Maintain zero external dependencies unless absolutely necessary
5. All HTTP calls must support context cancellation
