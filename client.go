package viewio

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Client is a View.io chat client that works with pre-configured chat assistants.
type Client struct {
	baseURL    string
	tenantGUID string
	chatGUID   string
	authToken  string // Optional, for non-public chats
	httpClient *http.Client
}

// NewClient creates a new View.io chat client.
//
// Parameters:
//   - baseURL: Base URL of the View.io instance (e.g., "http://s76:9000")
//   - tenantGUID: Tenant GUID
//   - chatGUID: Chat assistant GUID (pre-configured assistant)
//   - authToken: Optional auth token (empty string for public chats)
func NewClient(baseURL, tenantGUID, chatGUID, authToken string) *Client {
	return &Client{
		baseURL:    baseURL,
		tenantGUID: tenantGUID,
		chatGUID:   chatGUID,
		authToken:  authToken,
		httpClient: &http.Client{},
	}
}

// NewClientWithHTTPClient creates a client with a custom HTTP client.
func NewClientWithHTTPClient(baseURL, tenantGUID, chatGUID, authToken string, httpClient *http.Client) *Client {
	return &Client{
		baseURL:    baseURL,
		tenantGUID: tenantGUID,
		chatGUID:   chatGUID,
		authToken:  authToken,
		httpClient: httpClient,
	}
}

// buildURL constructs the chat endpoint URL.
func (c *Client) buildURL() string {
	// Note: /Assistant/ (capital A) is correct - matches actual API
	return fmt.Sprintf("%s/Assistant/v1.0/tenants/%s/assistant/chat/%s",
		c.baseURL, c.tenantGUID, c.chatGUID)
}

// Message represents a chat message.
type Message struct {
	Role    string `json:"role"`    // "user", "assistant", "system"
	Content string `json:"content"` // Message content
}

// ChatRequest represents a chat request.
type ChatRequest struct {
	Messages []Message `json:"messages"` // Conversation history
	Stream   bool      `json:"stream"`   // Enable streaming
}

// SourceDocument represents a retrieved document from RAG.
type SourceDocument struct {
	Content      string                 `json:"Content"`
	Source       string                 `json:"Source"`
	DocumentGuid string                 `json:"DocumentGuid"`
	Similarity   float64                `json:"Similarity"`
	Metadata     map[string]interface{} `json:"Metadata,omitempty"`
}

// ChatResponse represents a non-streaming chat response.
type ChatResponse struct {
	Response        string           `json:"response"`
	SourceDocuments []SourceDocument `json:"source_documents"`
	Context         string           `json:"context"`
	CitationMap     interface{}      `json:"citation_map"`
}

// Chat sends a non-streaming chat request and returns the complete response.
//
// Example:
//
//	resp, err := client.Chat(ctx, []viewio.Message{
//	    {Role: "user", Content: "Hello!"},
//	})
func (c *Client) Chat(ctx context.Context, messages []Message) (*ChatResponse, error) {
	req := ChatRequest{
		Messages: messages,
		Stream:   false,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.buildURL(), bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	if c.authToken != "" {
		httpReq.Header.Set("x-token", c.authToken)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}

	return &chatResp, nil
}

// StreamToken represents a single token in a streaming response.
type StreamToken struct {
	Token string `json:"token"`
}

// StreamStats represents statistics sent after streaming completes.
type StreamStats struct {
	SourceDocuments []SourceDocument `json:"SourceDocuments"`
	LLMContext      string           `json:"LLMContext"`
	InferenceStats  struct {
		TimeToFirstToken float64 `json:"TimeToFirstToken"`
		GenerationTime   float64 `json:"GenerationTime"`
		TokenCount       int     `json:"TokenCount"`
		TotalTime        float64 `json:"TotalTime"`
		TokensPerSecond  float64 `json:"TokensPerSecond"`
		Reranked         bool    `json:"Reranked"`
	} `json:"InferenceStats"`
}

// ChatStream sends a streaming chat request and calls the provided callbacks
// for each token and the final statistics.
//
// Example:
//
//	err := client.ChatStream(ctx,
//	    []viewio.Message{{Role: "user", Content: "Hello"}},
//	    func(token string) {
//	        fmt.Print(token) // Print tokens as they arrive
//	    },
//	    func(stats viewio.StreamStats) {
//	        fmt.Printf("\nTokens: %d\n", stats.InferenceStats.TokenCount)
//	    },
//	)
func (c *Client) ChatStream(ctx context.Context, messages []Message, onToken func(string), onStats func(StreamStats)) error {
	req := ChatRequest{
		Messages: messages,
		Stream:   true,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.buildURL(), bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	if c.authToken != "" {
		httpReq.Header.Set("x-token", c.authToken)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Parse SSE stream
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()

		// Skip empty lines
		if line == "" {
			continue
		}

		// Skip "message" prefix lines (sometimes present)
		if strings.HasPrefix(line, "message") {
			continue
		}

		// SSE format: "data: {...}"
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")

		// Check for end marker
		if data == "[END_OF_TEXT_STREAM]" {
			continue // Continue reading for stats
		}

		// Try to parse as token
		var token StreamToken
		if err := json.Unmarshal([]byte(data), &token); err == nil {
			if onToken != nil {
				onToken(token.Token)
			}
			continue
		}

		// Try to parse as stats (comes after end marker)
		var stats StreamStats
		if err := json.Unmarshal([]byte(data), &stats); err == nil {
			if onStats != nil {
				onStats(stats)
			}
			break // Stats are the last thing sent
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("reading stream: %w", err)
	}

	return nil
}

// ChatWithToolsOptions configures tool-enabled chat behavior.
type ChatWithToolsOptions struct {
	MaxIterations       int    // Maximum tool execution loops (default: 10)
	ToolCallingChatGUID string // Optional: ChatOnly assistant GUID for tool calling loop (faster, no RAG overhead)
	Verbose             bool   // Enable detailed logging of tool execution steps
	VerboseFull         bool   // If true, show complete messages without truncation (implies Verbose=true)
	SimplifyHistory     bool   // If true, send only original question + tool results to RAG (cleaner context)
}

// ChatWithTools sends a chat request with tool support and automatically executes tools.
// The LLM is prompted with available tools and responses are parsed for tool calls.
// When tool calls are detected, they are executed and results fed back to the LLM.
// This continues in a loop until the LLM provides a final answer.
//
// Example:
//
//	registry := viewio.NewToolRegistry()
//	registry.RegisterFunction("get_weather", "Get weather for a city",
//	    map[string]interface{}{
//	        "type": "object",
//	        "properties": map[string]interface{}{
//	            "city": map[string]interface{}{"type": "string"},
//	        },
//	        "required": []string{"city"},
//	    },
//	    func(ctx context.Context, args map[string]interface{}) (string, error) {
//	        return "Sunny, 72°F", nil
//	    },
//	)
//
//	resp, err := client.ChatWithTools(ctx,
//	    []viewio.Message{{Role: "user", Content: "What's the weather in SF?"}},
//	    registry,
//	    nil,
//	)
func (c *Client) ChatWithTools(ctx context.Context, messages []Message, registry *ToolRegistry, opts *ChatWithToolsOptions) (*ChatResponse, error) {
	if registry == nil {
		return nil, fmt.Errorf("tool registry cannot be nil")
	}

	// Set defaults
	maxIterations := 10
	verbose := false
	verboseFull := false
	simplifyHistory := false
	var toolCallingClient *Client
	if opts != nil {
		if opts.MaxIterations > 0 {
			maxIterations = opts.MaxIterations
		}
		verbose = opts.Verbose || opts.VerboseFull // VerboseFull implies Verbose
		verboseFull = opts.VerboseFull
		simplifyHistory = opts.SimplifyHistory
		// Create separate client for tool calling if ChatOnly GUID provided
		if opts.ToolCallingChatGUID != "" {
			toolCallingClient = NewClient(c.baseURL, c.tenantGUID, opts.ToolCallingChatGUID, c.authToken)
			if verbose {
				fmt.Printf("[DEBUG] Using separate ChatOnly assistant (GUID: %s) for tool calling\n", opts.ToolCallingChatGUID)
			}
		}
	}

	// Use tool calling client if provided, otherwise use main client
	if toolCallingClient == nil {
		toolCallingClient = c
		if verbose {
			fmt.Printf("[DEBUG] Using same client for tool calling and final answer\n")
		}
	}

	// Extract original user question for later use with RAG
	var originalQuestion string
	for _, msg := range messages {
		if msg.Role == "user" {
			originalQuestion = msg.Content
			break
		}
	}
	if verbose && originalQuestion != "" {
		fmt.Printf("[DEBUG] Original user question: %s\n", originalQuestion)
	}

	// Build system prompt with tool descriptions
	toolPrompt := registry.GenerateToolPrompt()
	if toolPrompt == "" {
		// No tools registered, just do regular chat
		return c.Chat(ctx, messages)
	}

	if verbose {
		fmt.Printf("[DEBUG] Registered %d tools\n", len(registry.List()))
		fmt.Printf("[DEBUG] System prompt preview (first 500 chars):\n%s\n", toolPrompt[:min(len(toolPrompt), 500)])
		if len(toolPrompt) > 500 {
			fmt.Printf("[DEBUG] ... (total length: %d characters)\n", len(toolPrompt))
		}
	}

	// Prepend system message with tool instructions
	messagesWithTools := make([]Message, 0, len(messages)+1)

	// Check if first message is already a system message
	if len(messages) > 0 && messages[0].Role == "system" {
		// Append to existing system message
		existingSystem := messages[0].Content
		messagesWithTools = append(messagesWithTools, Message{
			Role:    "system",
			Content: existingSystem + "\n\n" + toolPrompt,
		})
		messagesWithTools = append(messagesWithTools, messages[1:]...)
		if verbose {
			fmt.Printf("[DEBUG] Appended tool instructions to existing system message\n")
		}
	} else {
		// Add new system message
		messagesWithTools = append(messagesWithTools, Message{
			Role:    "system",
			Content: toolPrompt,
		})
		messagesWithTools = append(messagesWithTools, messages...)
		if verbose {
			fmt.Printf("[DEBUG] Created new system message with tool instructions\n")
		}
	}

	// Track if we used tools
	usedTools := false

	// Tool execution loop (uses ChatOnly assistant if configured)
	for i := 0; i < maxIterations; i++ {
		if verbose {
			fmt.Printf("\n[DEBUG] === Tool Calling Iteration %d/%d ===\n", i+1, maxIterations)
			fmt.Printf("[DEBUG] Sending %d messages to tool calling assistant:\n", len(messagesWithTools))
			for idx, msg := range messagesWithTools {
				contentPreview := msg.Content
				if !verboseFull && len(contentPreview) > 200 {
					contentPreview = contentPreview[:200] + "..."
				}
				fmt.Printf("[DEBUG]   Message %d [%s]: %s\n", idx+1, msg.Role, contentPreview)
			}

			// Show full API request when VerboseFull is enabled
			if verboseFull {
				fmt.Printf("\n[DEBUG] === Full API Request to Tool Calling Assistant ===\n")
				requestJSON, _ := json.MarshalIndent(ChatRequest{
					Messages: messagesWithTools,
					Stream:   false,
				}, "", "  ")
				fmt.Printf("%s\n", string(requestJSON))
				fmt.Printf("[DEBUG] ================================================\n\n")
			}
		}

		// Call LLM (using tool calling client - fast, no RAG)
		resp, err := toolCallingClient.Chat(ctx, messagesWithTools)
		if err != nil {
			return nil, fmt.Errorf("chat request failed: %w", err)
		}

		if verbose {
			fmt.Printf("[DEBUG] LLM Response: %s\n", resp.Response)

			// Show full API response when VerboseFull is enabled
			if verboseFull {
				fmt.Printf("\n[DEBUG] === Full API Response from Tool Calling Assistant ===\n")
				responseJSON, _ := json.MarshalIndent(resp, "", "  ")
				fmt.Printf("%s\n", string(responseJSON))
				fmt.Printf("[DEBUG] =================================================\n\n")
			}
		}

		// Try to parse tool calls from response
		toolCalls, err := ParseToolCalls(resp.Response)
		if err != nil {
			return nil, fmt.Errorf("parsing tool calls: %w", err)
		}

		// If no tool calls, break out of loop
		if len(toolCalls) == 0 {
			if verbose {
				fmt.Printf("[DEBUG] No tool calls detected. Iteration complete.\n")
			}
			// If we never used tools and using same client, return as-is
			if !usedTools && toolCallingClient == c {
				if verbose {
					fmt.Printf("[DEBUG] No tools used, returning direct response\n")
				}
				return resp, nil
			}
			break
		}

		if verbose {
			fmt.Printf("[DEBUG] Detected %d tool call(s)\n", len(toolCalls))
		}

		usedTools = true

		// Execute all tool calls
		results := make([]*ToolResult, 0, len(toolCalls))
		for _, toolCall := range toolCalls {
			if verbose {
				fmt.Printf("[DEBUG] Executing tool: %s\n", toolCall.Name)
				argsJSON, _ := json.Marshal(toolCall.Arguments)
				fmt.Printf("[DEBUG]   Arguments: %s\n", string(argsJSON))
			}
			result := registry.Execute(ctx, &toolCall)
			if verbose {
				if result.Error != "" {
					fmt.Printf("[DEBUG]   Result: ERROR - %s\n", result.Error)
				} else {
					fmt.Printf("[DEBUG]   Result: %s\n", result.Result)
				}
			}
			results = append(results, result)
		}

		// Add assistant's tool call to history
		messagesWithTools = append(messagesWithTools, Message{
			Role:    "assistant",
			Content: resp.Response,
		})

		// Add tool results to history
		toolResultsMsg := FormatToolResults(results)
		if verbose {
			fmt.Printf("[DEBUG] Tool results formatted, adding to conversation\n")
		}
		messagesWithTools = append(messagesWithTools, Message{
			Role:    "user",
			Content: toolResultsMsg,
		})

		// Continue loop to let LLM process results
	}

	// If we used tools and have a separate RAG client, send everything to RAG for final answer
	if usedTools && toolCallingClient != c {
		if verbose {
			fmt.Printf("\n[DEBUG] === Switching to RAG Assistant for Final Answer ===\n")
			fmt.Printf("[DEBUG] Tool calling complete. Building final message set...\n")
		}

		var finalMessages []Message

		if simplifyHistory {
			// Simplified mode: Send only original question + tool results summary
			if verbose {
				fmt.Printf("[DEBUG] Using simplified history mode (original question + tool results only)\n")
			}

			// Collect all tool results
			var allToolResults strings.Builder
			for _, msg := range messagesWithTools {
				if msg.Role == "user" && strings.Contains(msg.Content, "Tool execution results:") {
					allToolResults.WriteString(msg.Content)
					allToolResults.WriteString("\n")
				}
			}

			// Build clean conversation: original question + context about tool results
			finalMessages = []Message{
				{
					Role:    "user",
					Content: originalQuestion,
				},
				{
					Role: "user",
					Content: fmt.Sprintf("To answer your question, I gathered the following real-time information:\n\n%s\n"+
						"Please provide a comprehensive answer incorporating this data.", allToolResults.String()),
				},
			}
		} else {
			// Full history mode: Include all messages but remove tool system prompt
			finalMessages = make([]Message, 0, len(messagesWithTools))
			for _, msg := range messagesWithTools {
				if msg.Role == "system" && strings.Contains(msg.Content, "Tool Usage Instructions") {
					// Skip tool instructions for final RAG call
					if verbose {
						fmt.Printf("[DEBUG] Removing tool system instructions for RAG call\n")
					}
					continue
				}
				finalMessages = append(finalMessages, msg)
			}
		}

		// Build a clear final prompt that explicitly includes the original question
		var finalPrompt strings.Builder
		finalPrompt.WriteString("I have gathered real-time information using tools to answer this question:\n\n")
		finalPrompt.WriteString(fmt.Sprintf("**Question:** %s\n\n", originalQuestion))
		finalPrompt.WriteString("**Tool Results:**\n")

		// Find and include tool results
		foundResults := false
		for _, msg := range messagesWithTools {
			if msg.Role == "user" && strings.Contains(msg.Content, "Tool execution results:") {
				finalPrompt.WriteString(msg.Content)
				finalPrompt.WriteString("\n")
				foundResults = true
			}
		}

		if !foundResults && verbose {
			fmt.Printf("[DEBUG] Warning: No tool results found in conversation history\n")
		}

		finalPrompt.WriteString("\nPlease provide a comprehensive answer to the question above, incorporating the specific data from the tool results. ")
		finalPrompt.WriteString("Use the exact values provided by the tools in your response.")

		// Add final prompt
		finalMessages = append(finalMessages, Message{
			Role:    "user",
			Content: finalPrompt.String(),
		})

		if verbose {
			fmt.Printf("[DEBUG] Final prompt to RAG assistant:\n%s\n", finalPrompt.String())
			fmt.Printf("[DEBUG] Sending %d messages to RAG assistant:\n", len(finalMessages))
			for idx, msg := range finalMessages {
				contentPreview := msg.Content
				if !verboseFull && len(contentPreview) > 200 {
					contentPreview = contentPreview[:200] + "..."
				}
				fmt.Printf("[DEBUG]   Message %d [%s]: %s\n", idx+1, msg.Role, contentPreview)
			}

			// Show full API request when VerboseFull is enabled
			if verboseFull {
				fmt.Printf("\n[DEBUG] === Full API Request to RAG Assistant ===\n")
				requestJSON, _ := json.MarshalIndent(ChatRequest{
					Messages: finalMessages,
					Stream:   false,
				}, "", "  ")
				fmt.Printf("%s\n", string(requestJSON))
				fmt.Printf("[DEBUG] ===================================\n\n")
			}
		}

		// Call RAG assistant for final answer with full context
		resp, err := c.Chat(ctx, finalMessages)
		if verbose {
			if err != nil {
				fmt.Printf("[DEBUG] RAG call failed: %v\n", err)
			} else {
				fmt.Printf("[DEBUG] RAG final answer received (%d source documents)\n", len(resp.SourceDocuments))

				// Show full API response when VerboseFull is enabled
				if verboseFull {
					fmt.Printf("\n[DEBUG] === Full API Response from RAG Assistant ===\n")
					responseJSON, _ := json.MarshalIndent(resp, "", "  ")
					fmt.Printf("%s\n", string(responseJSON))
					fmt.Printf("[DEBUG] =========================================\n\n")
				}
			}
		}
		return resp, err
	}

	return nil, fmt.Errorf("exceeded maximum tool execution iterations (%d)", maxIterations)
}
