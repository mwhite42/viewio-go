# viewio-chat - Command-Line Chat Client

A simple command-line client for View.io chat assistants.

## Installation

### Build from source

```bash
cd /Volumes/mwhite42/View/code/mwhite42/demos/viewio-mcp-client
go build -o viewio-chat cmd/viewio-chat/main.go
```

### Install to PATH (optional)

```bash
go build -o ~/bin/viewio-chat cmd/viewio-chat/main.go
# Or
sudo cp viewio-chat /usr/local/bin/
```

## Configuration

Set these environment variables:

```bash
export VIEWIO_BASE_URL="http://s76:9000"
export VIEWIO_TENANT_GUID="00000000-0000-0000-0000-000000000000"
export VIEWIO_CHAT_GUID="2a6ff20e-2de2-4d94-88b8-21e029c74f7c"
```

### Make it permanent (optional)

Add to your `~/.bashrc` or `~/.zshrc`:

```bash
# View.io Configuration
export VIEWIO_BASE_URL="http://s76:9000"
export VIEWIO_TENANT_GUID="00000000-0000-0000-0000-000000000000"
export VIEWIO_CHAT_GUID="2a6ff20e-2de2-4d94-88b8-21e029c74f7c"
```

Then reload:
```bash
source ~/.bashrc  # or source ~/.zshrc
```

## Usage

```bash
viewio-chat "Your question here"
```

### Examples

```bash
# Simple question
viewio-chat "What is the capital of France?"

# Multiple words (auto-joined)
viewio-chat What is the capital of France?

# Question with special characters (use quotes)
viewio-chat "How do I configure the system?"

# Long question
viewio-chat "Can you explain the difference between planning procedures and zoning regulations?"
```

## Output

The tool outputs:
- **stdout**: The assistant's response (main answer)
- **stderr**: Source document count (if RAG is enabled)

This makes it easy to pipe the response:

```bash
# Save response to file
viewio-chat "What is zoning?" > answer.txt

# Pipe to other commands
viewio-chat "List the main points" | grep "point"

# Just get the answer (hide source count)
viewio-chat "What is 2+2?" 2>/dev/null
```

## Full Example Session

```bash
$ export VIEWIO_BASE_URL="http://s76:9000"
$ export VIEWIO_TENANT_GUID="00000000-0000-0000-0000-000000000000"
$ export VIEWIO_CHAT_GUID="2a6ff20e-2de2-4d94-88b8-21e029c74f7c"

$ ./viewio-chat "What is 2+2?"
2 + 2 = 4

[Retrieved from 20 source documents]

$ ./viewio-chat "Tell me about municipal zoning regulations"
Municipal zoning regulations are local laws that divide a city or town into different zones...

[Retrieved from 15 source documents]
```

## Using with Different Chat Assistants

You can switch between different chat assistants by changing the GUID:

```bash
# Use municipal planning assistant
export VIEWIO_CHAT_GUID="2a6ff20e-2de2-4d94-88b8-21e029c74f7c"
viewio-chat "What are the zoning rules?"

# Switch to a different assistant
export VIEWIO_CHAT_GUID="another-chat-guid-here"
viewio-chat "Different question for different assistant"
```

## Scripting Examples

### Check multiple questions

```bash
#!/bin/bash
questions=(
    "What is zoning?"
    "What are business licenses?"
    "What are planning procedures?"
)

for q in "${questions[@]}"; do
    echo "Q: $q"
    ./viewio-chat "$q" 2>/dev/null
    echo ""
    echo "---"
done
```

### Save Q&A to file

```bash
#!/bin/bash
question="$1"
echo "Q: $question" >> qa.log
./viewio-chat "$question" 2>/dev/null >> qa.log
echo "" >> qa.log
```

## Error Messages

```bash
# Missing environment variables
$ ./viewio-chat "test"
Error: VIEWIO_BASE_URL environment variable is required

# No question provided
$ ./viewio-chat
Usage: ./viewio-chat <question>

Example:
  ./viewio-chat "What is the capital of France?"

Required environment variables:
  VIEWIO_BASE_URL      - View.io base URL (e.g., http://s76:9000)
  VIEWIO_TENANT_GUID   - Tenant GUID
  VIEWIO_CHAT_GUID     - Chat assistant GUID
```

## Authentication

This tool assumes **public chats** (no authentication required).

For private chats requiring authentication, you would need to modify the code to:
1. Add `VIEWIO_AUTH_TOKEN` environment variable
2. Pass it to `viewio.NewClient()` as the 4th parameter

## Integration with Shell Aliases

Add to your `~/.bashrc` or `~/.zshrc`:

```bash
alias ask='viewio-chat'
alias planning='VIEWIO_CHAT_GUID="2a6ff20e-2de2-4d94-88b8-21e029c74f7c" viewio-chat'
```

Then use:
```bash
ask "What is zoning?"
planning "Tell me about permits"
```

## Notes

- The tool sends a single message and displays the response
- It does **not** maintain conversation history between calls
- For multi-turn conversations, use the library directly (see `examples/simple-chat/`)
- RAG source documents are retrieved automatically if the chat is RAG-enabled

## See Also

- Full library examples: `examples/simple-chat/`
- Library documentation: `internal/viewio/`
- Implementation guide: `VIEWIO_CLIENT_FINAL.md`
