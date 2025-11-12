viewio-go Tools Example - Source Code Archive
=============================================

This archive contains all the source code needed to understand and use
the viewio-go tool integration system.

CONTENTS
--------

Core Library Files:
  client.go     - Main client implementation with ChatWithTools()
  types.go      - Type definitions
  tools.go      - Tool system implementation
  go.mod        - Go module definition

Documentation:
  README.md     - Project overview
  CLAUDE.md     - Development guide and project context
  TOOLS.md      - Comprehensive tool system developer guide

Example:
  examples/tools/main.go    - Working tool integration demo
  examples/tools/README.md  - Example-specific instructions

GETTING STARTED
---------------

1. Extract the archive:
   tar -xzf viewio-go-tools-example.tar.gz

2. Set up your environment variables:
   export VIEWIO_BASE_URL="http://your-instance:9000"
   export VIEWIO_TENANT_GUID="your-tenant-guid"
   export VIEWIO_CHAT_GUID="your-rag-chat-guid"
   export VIEWIO_TOOL_CALLING_CHAT_GUID="your-chatonly-guid"  # Optional but recommended

3. Run the example:
   cd examples/tools
   go run main.go

4. For verbose debugging:
   VIEWIO_VERBOSE_FULL=true go run main.go

DOCUMENTATION
-------------

Start with TOOLS.md for a complete understanding of:
- How tool integration works (prompt engineering approach)
- Dual-client optimization pattern (3-5x faster)
- Security considerations
- Complete working examples
- Best practices

REQUIREMENTS
------------

- Go 1.21 or later
- Access to a View.io instance with configured chat assistants
- No external dependencies (standard library only)

For more information, see:
- TOOLS.md - Tool system deep dive
- CLAUDE.md - Project overview
- README.md - General library documentation
