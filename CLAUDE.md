# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

**Badge Name**: viewio-go

## Overview

viewio-go is a Go client library for the View.io Assistant API with RAG (Retrieval Augmented Generation) and tool integration support. It provides streaming and non-streaming chat capabilities, local tool execution via prompt engineering, and includes a command-line tool. The library has zero external dependencies (standard library only).

## Project Structure

```
viewio-go/
├── client.go              # Main client implementation with Chat(), ChatStream(), ChatWithTools()
├── types.go               # Type definitions for Config, ChatResponse, SourceDocument
├── tools.go               # Tool integration: ToolRegistry, tool execution, prompt generation
├── cmd/viewio-chat/       # Command-line tool for single-question queries
├── examples/simple/       # Full demo showing all library features
└── examples/tools/        # Tool integration demo with Go functions and external commands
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
- **Tool**: Function/command definition with name, description, and JSON Schema parameters
- **ToolCall**: LLM's request to execute a tool with arguments
- **ToolResult**: Result of tool execution (success or error)
- **ToolRegistry**: Manager for registered tools

### Tool Integration

The library includes local tool integration using **prompt engineering** since the View.io API doesn't natively support function calling:

**How it works:**
1. Tools (Go functions or external commands) are registered in a `ToolRegistry`
2. System prompt is automatically generated describing available tools and JSON call format
3. LLM responses are parsed for tool call JSON structures
4. Detected tool calls are executed locally
5. Results are fed back to the LLM in the conversation
6. Loop continues automatically until LLM provides final answer

**Tool Types:**
- **Go functions**: `ToolFunction` - Native Go functions with context and args
- **External commands**: `ToolCommand` - Shell commands with argument substitution (`{{.param}}`)

**Key method:** `ChatWithTools(ctx, messages, registry, options)` - Automatic tool execution loop with configurable max iterations

**Performance Optimization (Dual-Client Pattern):**
- **Recommended**: Use separate ChatOnly assistant (no RAG) for tool calling loop
- Configure via `ToolCallingChatGUID` in `ChatWithToolsOptions`
- ChatOnly assistant handles tool calling iterations (fast, no vector searches)
- RAG assistant handles final answer only (rich context, full source documents)
- Benefits: 3-5x faster, cleaner JSON output, better final answers
- Falls back to single client if not configured

**Context Handoff Improvements:**
- Original user question is explicitly included in final RAG prompt to prevent context loss
- Final prompt format: "**Question:** <original question> **Tool Results:** <data>"
- `SimplifyHistory` option: Send only original question + tool results to RAG (cleaner, less token usage)
- Default mode: Send full conversation history with tool instructions removed

**Debugging Options:**
- `Verbose: true` - Shows iteration steps, tool executions, and message summaries (200 char limit)
- `VerboseFull: true` - Shows complete messages without truncation + full JSON API requests/responses
- In examples: Set `VIEWIO_VERBOSE_FULL=true` environment variable to enable full logging

**Important notes:**
- Tool execution is **local** - happens in your Go application, not server-side
- Uses OpenAI-compatible function calling JSON format for broad LLM compatibility
- Parser handles both raw JSON and markdown-wrapped JSON responses
- External commands support template substitution: `{{.argname}}` in command args
- Security: Be cautious with external commands - validate inputs to prevent injection
- System instructions for ChatOnly assistant available via `GetToolSystemInstructions()`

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

# Run basic demo
cd examples/simple && go run main.go

# Run tool integration demo
cd examples/tools && go run main.go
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

### Tool Usage Patterns

**Registering a Go function tool:**
```go
registry := viewio.NewToolRegistry()
registry.RegisterFunction("get_weather", "Get weather for a city",
    map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "city": map[string]interface{}{"type": "string"},
        },
        "required": []string{"city"},
    },
    func(ctx context.Context, args map[string]interface{}) (string, error) {
        city := args["city"].(string)
        // Call weather API or perform logic
        return "Sunny, 72°F", nil
    },
)
```

**Registering an external command:**
```go
registry.RegisterCommand("list_files", "List files in a directory",
    map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "directory": map[string]interface{}{"type": "string"},
        },
    },
    "ls",
    []string{"-la", "{{.directory}}"}, // {{.directory}} gets substituted
)
```

**Using ChatWithTools:**
```go
resp, err := client.ChatWithTools(ctx,
    []viewio.Message{{Role: "user", Content: "What's the weather in SF?"}},
    registry,
    &viewio.ChatWithToolsOptions{
        MaxIterations:       10,
        ToolCallingChatGUID: "chatonly-guid-here",  // Optional: separate ChatOnly assistant
        SimplifyHistory:     false,                  // Optional: send only question + results to RAG
        Verbose:             true,                   // Optional: detailed logging (truncated)
        VerboseFull:         false,                  // Optional: show complete messages & API payloads
    },
)
```

**Expected LLM response format:**
```json
{
  "tool_calls": [
    {
      "name": "get_weather",
      "arguments": {"city": "San Francisco"}
    }
  ]
}
```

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
3. Tool-related code goes in `tools.go` (registry, execution, parsing)
4. Update examples if adding significant functionality
5. Maintain zero external dependencies unless absolutely necessary
6. All HTTP calls must support context cancellation
7. For tool integration changes:
   - Keep prompt engineering format compatible with major LLM providers
   - Test parsing with both raw JSON and markdown-wrapped responses
   - Validate external command argument substitution for security
   - Consider iteration limits to prevent infinite loops
