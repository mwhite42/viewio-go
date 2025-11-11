# Tool Integration Example

This example demonstrates how to use the tool integration feature in viewio-go. The library uses prompt engineering to enable tool calling even when the underlying LLM API doesn't natively support it.

## How It Works

1. **Tool Registration**: Register tools (Go functions or external commands) with descriptions and parameter schemas
2. **Prompt Engineering**: The library automatically generates a system prompt describing available tools
3. **Tool Detection**: LLM responses are parsed for JSON tool call requests
4. **Automatic Execution**: Tools are executed locally and results fed back to the LLM
5. **Iterative Loop**: Process continues until the LLM provides a final answer

## Features Demonstrated

### Go Function Tools
- `get_weather`: Simulates a weather API call
- `calculate`: Performs simple calculations

### External Command Tools
- `get_current_time`: Runs the `date` command
- `list_files`: Runs `ls -la` with directory substitution

## Running the Example

```bash
# Set up environment
export VIEWIO_BASE_URL="http://your-instance:9000"
export VIEWIO_TENANT_GUID="your-tenant-guid"
export VIEWIO_CHAT_GUID="your-chat-guid"  # RAG-enabled assistant for final answers

# Optional but HIGHLY RECOMMENDED: ChatOnly assistant for fast tool calling
export VIEWIO_TOOL_CALLING_CHAT_GUID="your-chatonly-guid"

# Run the example
cd examples/tools
go run main.go
```

### Performance Optimization: Dual-Client Pattern

For best performance, use TWO separate assistants:

1. **Tool Calling Assistant** (ChatOnly - NO vector database)
   - Fast, clean JSON responses
   - No RAG overhead during tool execution loop
   - Configure with system instructions below

2. **Final Answer Assistant** (RAG-enabled)
   - Uses vector database for rich, contextual final answers
   - Only called once after all tools complete

This architecture:
- **3-5x faster** tool execution (no vector searches)
- **Cleaner tool calls** (no RAG context pollution)
- **Better final answers** (RAG with full tool results)

If you don't provide `VIEWIO_TOOL_CALLING_CHAT_GUID`, the library falls back to using the same assistant for both (slower but still works).

### Configuring the ChatOnly Tool Calling Assistant

In View.io, create a ChatOnly assistant (NO vector database) with this system prompt:

```
# Tool Usage Instructions

You are a tool-calling assistant. Your job is to determine when tools should be used and call them with the correct parameters.

## How to Use Tools

When you need to use a tool to answer a question:
1. Respond with ONLY a JSON object (no additional text or explanation)
2. Use this exact format:

```json
{
  "tool_calls": [
    {
      "name": "tool_name",
      "arguments": {"param1": "value1", "param2": "value2"}
    }
  ]
}
```

3. You can call multiple tools in one response by including multiple objects in the tool_calls array
4. After you call tools, you will receive the results
5. Continue calling tools until you have all the information needed
6. When you have all information, respond with a simple confirmation that tools have been executed

## Important Guidelines

- Use tools when you need real-time data, external information, or to perform actions
- When calling tools, output ONLY the JSON object (no markdown, no explanation)
- You can call multiple tools at once if needed
- After receiving tool results, you may call more tools if needed, or indicate completion
- Focus on tool calling - a separate assistant will provide the final answer to the user
```

You can also get this text programmatically:
```go
instructions := viewio.GetToolSystemInstructions()
fmt.Println(instructions)
```

## Expected Behavior

The example sends queries that require tool usage:
1. "What's the weather like in San Francisco?" - Should call `get_weather`
2. "What time is it right now?" - Should call `get_current_time`
3. "What's the weather in New York and what time is it?" - Should call multiple tools

The LLM will:
1. Recognize it needs to use tools
2. Respond with JSON tool call requests
3. Receive tool execution results
4. Provide a final natural language answer

## Tool Call Format

The LLM is instructed to respond with this JSON format when it needs to call tools:

```json
{
  "tool_calls": [
    {
      "name": "tool_name",
      "arguments": {
        "param1": "value1"
      }
    }
  ]
}
```

## Registering Your Own Tools

### Go Function Tool

```go
registry.RegisterFunction(
    "my_tool",
    "Description of what the tool does",
    map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "param1": map[string]interface{}{
                "type": "string",
                "description": "Parameter description",
            },
        },
        "required": []string{"param1"},
    },
    func(ctx context.Context, args map[string]interface{}) (string, error) {
        param1 := args["param1"].(string)
        // Your logic here
        return "result", nil
    },
)
```

### External Command Tool

```go
registry.RegisterCommand(
    "run_script",
    "Run a Python script",
    map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "script_path": map[string]interface{}{
                "type": "string",
            },
        },
    },
    "python",
    []string{"{{.script_path}}"},
)
```

Use `{{.param_name}}` syntax for argument substitution in command args.

## Configuration Options

```go
resp, err := client.ChatWithTools(ctx, messages, registry,
    &viewio.ChatWithToolsOptions{
        MaxIterations: 10, // Maximum tool execution loops
    },
)
```

## Notes

- The LLM must be capable of following instructions to output JSON
- Tool execution happens locally in your Go application
- External commands must be available in your system PATH
- Be cautious with external commands - validate inputs to prevent command injection
- The automatic loop prevents infinite tool calling via `MaxIterations`

## Troubleshooting

**LLM doesn't call tools**: The model may need clearer instructions. Try adding an explicit user message like "Use the available tools to answer this question."

**JSON parsing errors**: The LLM may be wrapping the JSON in markdown code blocks. The parser handles this, but you can improve prompts for cleaner output.

**Tool execution fails**: Check that external commands are in PATH and have proper permissions.

**Exceeds max iterations**: The LLM may be stuck in a loop. Reduce `MaxIterations` or improve tool descriptions to help the LLM understand when to stop.
