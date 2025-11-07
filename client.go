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
