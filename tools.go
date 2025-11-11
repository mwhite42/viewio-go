package viewio

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Tool represents a function/command that the LLM can call.
// Follows OpenAI function calling format.
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"` // JSON Schema

	// Executor is either a Go function or external command
	Function ToolFunction  // Go function executor
	Command  *ToolCommand  // External command executor
}

// ToolFunction is a Go function that can be called as a tool.
type ToolFunction func(ctx context.Context, arguments map[string]interface{}) (string, error)

// ToolCommand represents an external command to execute.
type ToolCommand struct {
	Command string   // Command name (e.g., "python", "curl")
	Args    []string // Template args, use {{.argname}} for substitution
}

// ToolCall represents a tool call requested by the LLM.
type ToolCall struct {
	ID        string                 `json:"id,omitempty"`        // Optional call ID for tracking
	Name      string                 `json:"name"`                // Tool name
	Arguments map[string]interface{} `json:"arguments,omitempty"` // Tool arguments
}

// ToolResult represents the result of executing a tool.
type ToolResult struct {
	ToolCallID string `json:"tool_call_id,omitempty"`
	ToolName   string `json:"tool_name"`
	Result     string `json:"result"`
	Error      string `json:"error,omitempty"`
}

// ToolRegistry manages available tools.
type ToolRegistry struct {
	tools map[string]*Tool
}

// NewToolRegistry creates a new tool registry.
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]*Tool),
	}
}

// Register adds a tool to the registry.
func (r *ToolRegistry) Register(tool *Tool) error {
	if tool.Name == "" {
		return fmt.Errorf("tool name cannot be empty")
	}
	if tool.Function == nil && tool.Command == nil {
		return fmt.Errorf("tool must have either Function or Command executor")
	}
	r.tools[tool.Name] = tool
	return nil
}

// RegisterFunction registers a Go function as a tool.
func (r *ToolRegistry) RegisterFunction(name, description string, parameters map[string]interface{}, fn ToolFunction) error {
	return r.Register(&Tool{
		Name:        name,
		Description: description,
		Parameters:  parameters,
		Function:    fn,
	})
}

// RegisterCommand registers an external command as a tool.
func (r *ToolRegistry) RegisterCommand(name, description string, parameters map[string]interface{}, command string, args []string) error {
	return r.Register(&Tool{
		Name:        name,
		Description: description,
		Parameters:  parameters,
		Command: &ToolCommand{
			Command: command,
			Args:    args,
		},
	})
}

// Get retrieves a tool by name.
func (r *ToolRegistry) Get(name string) (*Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

// List returns all registered tools.
func (r *ToolRegistry) List() []*Tool {
	tools := make([]*Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}
	return tools
}

// Execute runs a tool with the given arguments.
func (r *ToolRegistry) Execute(ctx context.Context, toolCall *ToolCall) *ToolResult {
	result := &ToolResult{
		ToolCallID: toolCall.ID,
		ToolName:   toolCall.Name,
	}

	tool, ok := r.Get(toolCall.Name)
	if !ok {
		result.Error = fmt.Sprintf("tool not found: %s", toolCall.Name)
		return result
	}

	// Execute Go function
	if tool.Function != nil {
		output, err := tool.Function(ctx, toolCall.Arguments)
		if err != nil {
			result.Error = err.Error()
		} else {
			result.Result = output
		}
		return result
	}

	// Execute external command
	if tool.Command != nil {
		output, err := executeCommand(ctx, tool.Command, toolCall.Arguments)
		if err != nil {
			result.Error = err.Error()
		} else {
			result.Result = output
		}
		return result
	}

	result.Error = "tool has no executor"
	return result
}

// executeCommand runs an external command with argument substitution.
func executeCommand(ctx context.Context, cmd *ToolCommand, arguments map[string]interface{}) (string, error) {
	// Substitute arguments in command args
	args := make([]string, len(cmd.Args))
	for i, arg := range cmd.Args {
		args[i] = substituteArgs(arg, arguments)
	}

	// Execute command
	command := exec.CommandContext(ctx, cmd.Command, args...)
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("command failed: %w: %s", err, string(output))
	}

	return string(output), nil
}

// substituteArgs replaces {{.argname}} placeholders with actual values.
func substituteArgs(template string, arguments map[string]interface{}) string {
	result := template
	for key, value := range arguments {
		placeholder := fmt.Sprintf("{{.%s}}", key)
		valueStr := fmt.Sprintf("%v", value)
		result = strings.ReplaceAll(result, placeholder, valueStr)
	}
	return result
}

// GetToolSystemInstructions returns ONLY the tool usage instructions without tool listings.
// Use this to configure your ChatOnly assistant's system prompt in View.io.
// Then register tools dynamically in your code with RegisterFunction/RegisterCommand.
func GetToolSystemInstructions() string {
	var prompt strings.Builder
	prompt.WriteString("# Tool Usage Instructions\n\n")
	prompt.WriteString("You are a tool-calling assistant. Your job is to determine when tools should be used and call them with the correct parameters.\n\n")

	prompt.WriteString("## How to Use Tools\n\n")
	prompt.WriteString("When you need to use a tool to answer a question:\n")
	prompt.WriteString("1. Respond with ONLY a JSON object (no additional text or explanation)\n")
	prompt.WriteString("2. Use this exact format:\n\n")
	prompt.WriteString("```json\n")
	prompt.WriteString("{\n")
	prompt.WriteString(`  "tool_calls": [`)
	prompt.WriteString("\n")
	prompt.WriteString(`    {`)
	prompt.WriteString("\n")
	prompt.WriteString(`      "name": "tool_name",`)
	prompt.WriteString("\n")
	prompt.WriteString(`      "arguments": {"param1": "value1", "param2": "value2"}`)
	prompt.WriteString("\n")
	prompt.WriteString(`    }`)
	prompt.WriteString("\n")
	prompt.WriteString(`  ]`)
	prompt.WriteString("\n")
	prompt.WriteString("}\n")
	prompt.WriteString("```\n\n")
	prompt.WriteString("3. You can call multiple tools in one response by including multiple objects in the tool_calls array\n")
	prompt.WriteString("4. After you call tools, you will receive the results\n")
	prompt.WriteString("5. Continue calling tools until you have all the information needed\n")
	prompt.WriteString("6. When you have all information, respond with a simple confirmation that tools have been executed\n\n")
	prompt.WriteString("## Important Guidelines\n\n")
	prompt.WriteString("- Use tools when you need real-time data, external information, or to perform actions\n")
	prompt.WriteString("- When calling tools, output ONLY the JSON object (no markdown, no explanation)\n")
	prompt.WriteString("- You can call multiple tools at once if needed\n")
	prompt.WriteString("- After receiving tool results, you may call more tools if needed, or indicate completion\n")
	prompt.WriteString("- Focus on tool calling - a separate assistant will provide the final answer to the user\n")

	return prompt.String()
}

// GenerateToolPrompt creates a system prompt describing available tools.
// This includes both the instructions AND the specific tools registered.
func (r *ToolRegistry) GenerateToolPrompt() string {
	tools := r.List()
	if len(tools) == 0 {
		return ""
	}

	var prompt strings.Builder
	prompt.WriteString("# Tool Usage Instructions\n\n")
	prompt.WriteString("You have access to the following tools to help answer user questions:\n\n")

	for _, tool := range tools {
		prompt.WriteString(fmt.Sprintf("## %s\n", tool.Name))
		prompt.WriteString(fmt.Sprintf("%s\n\n", tool.Description))

		// Format parameters
		if tool.Parameters != nil {
			paramsJSON, _ := json.MarshalIndent(tool.Parameters, "", "  ")
			prompt.WriteString(fmt.Sprintf("Parameters:\n```json\n%s\n```\n\n", string(paramsJSON)))
		}
	}

	prompt.WriteString("## How to Use Tools\n\n")
	prompt.WriteString("When you need to use a tool to answer a question:\n")
	prompt.WriteString("1. Respond with ONLY a JSON object (no additional text or explanation)\n")
	prompt.WriteString("2. Use this exact format:\n\n")
	prompt.WriteString("```json\n")
	prompt.WriteString("{\n")
	prompt.WriteString(`  "tool_calls": [`)
	prompt.WriteString("\n")
	prompt.WriteString(`    {`)
	prompt.WriteString("\n")
	prompt.WriteString(`      "name": "tool_name",`)
	prompt.WriteString("\n")
	prompt.WriteString(`      "arguments": {"param1": "value1", "param2": "value2"}`)
	prompt.WriteString("\n")
	prompt.WriteString(`    }`)
	prompt.WriteString("\n")
	prompt.WriteString(`  ]`)
	prompt.WriteString("\n")
	prompt.WriteString("}\n")
	prompt.WriteString("```\n\n")
	prompt.WriteString("3. You can call multiple tools in one response by including multiple objects in the tool_calls array\n")
	prompt.WriteString("4. After you call tools, you will receive the results\n")
	prompt.WriteString("5. Use the tool results to provide a final, natural language answer to the user\n\n")
	prompt.WriteString("## Important Guidelines\n\n")
	prompt.WriteString("- Use tools when you need real-time data, external information, or to perform actions\n")
	prompt.WriteString("- When calling tools, output ONLY the JSON object (no markdown, no explanation)\n")
	prompt.WriteString("- After receiving tool results, provide a clear, helpful answer based on those results\n")
	prompt.WriteString("- If you can answer without tools (e.g., general knowledge questions), respond directly\n")
	prompt.WriteString("- Choose the most appropriate tool(s) for the task\n")

	return prompt.String()
}

// ParseToolCalls attempts to extract tool calls from LLM response.
// Returns tool calls if found, or nil if this is a regular response.
func ParseToolCalls(response string) ([]ToolCall, error) {
	// Try to find JSON in the response
	// Look for {"tool_calls": [...]} pattern
	var result struct {
		ToolCalls []ToolCall `json:"tool_calls"`
	}

	// Try direct parse first
	if err := json.Unmarshal([]byte(response), &result); err == nil {
		if len(result.ToolCalls) > 0 {
			return result.ToolCalls, nil
		}
	}

	// Try to extract JSON from markdown code blocks
	if strings.Contains(response, "```json") || strings.Contains(response, "```") {
		start := strings.Index(response, "```json")
		if start == -1 {
			start = strings.Index(response, "```")
		}
		if start != -1 {
			start = strings.Index(response[start:], "\n") + start + 1
			end := strings.Index(response[start:], "```")
			if end != -1 {
				jsonStr := response[start : start+end]
				if err := json.Unmarshal([]byte(jsonStr), &result); err == nil {
					if len(result.ToolCalls) > 0 {
						return result.ToolCalls, nil
					}
				}
			}
		}
	}

	// No tool calls found - this is a regular response
	return nil, nil
}

// FormatToolResults formats tool results for sending back to the LLM.
func FormatToolResults(results []*ToolResult) string {
	var msg strings.Builder
	msg.WriteString("Tool execution results:\n\n")

	for i, result := range results {
		msg.WriteString(fmt.Sprintf("[Tool Result %d]\n", i+1))
		msg.WriteString(fmt.Sprintf("Tool Name: %s\n", result.ToolName))
		if result.Error != "" {
			msg.WriteString(fmt.Sprintf("Status: ERROR\n"))
			msg.WriteString(fmt.Sprintf("Error Message: %s\n", result.Error))
		} else {
			msg.WriteString(fmt.Sprintf("Status: SUCCESS\n"))
			msg.WriteString(fmt.Sprintf("Data: %s\n", result.Result))
		}
		msg.WriteString("\n")
	}

	return msg.String()
}
