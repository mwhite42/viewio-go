package viewio

import "time"

// Config represents a View.io Assistant configuration.
// Configs can be either RAG-enabled (with vector database) or chat-only.
type Config struct {
	// GUID is the unique identifier for this configuration (read-only, assigned by server)
	GUID string `json:"Guid,omitempty"`

	// Name is a human-readable name for this configuration
	Name string `json:"Name"`

	// ChatOnly determines if this is a chat-only assistant (true) or RAG-enabled (false)
	ChatOnly bool `json:"ChatOnly"`

	// Generation settings
	GenerationProvider string  `json:"GenerationProvider"` // e.g., "ollama", "openai", "anthropic"
	GenerationApiKey   string  `json:"GenerationApiKey,omitempty"`
	GenerationModel    string  `json:"GenerationModel"` // Model name for the provider
	Temperature        float32 `json:"Temperature"`
	MaxTokens          int     `json:"MaxTokens"`
	TopP               float32 `json:"TopP"`

	// Ollama-specific settings (when GenerationProvider == "ollama")
	OllamaHostname      string `json:"OllamaHostname,omitempty"`
	OllamaPort          int    `json:"OllamaPort,omitempty"`
	OllamaContextLength int    `json:"OllamaContextLength,omitempty"`

	// RAG-specific settings (required when ChatOnly == false)
	EmbeddingModel         string `json:"EmbeddingModel,omitempty"`
	MaxResults             int    `json:"MaxResults,omitempty"`
	VectorDatabaseName     string `json:"VectorDatabaseName,omitempty"`
	VectorDatabaseTable    string `json:"VectorDatabaseTable,omitempty"`
	VectorDatabaseHostname string `json:"VectorDatabaseHostname,omitempty"`
	VectorDatabasePort     int    `json:"VectorDatabasePort,omitempty"`
	VectorDatabaseUser     string `json:"VectorDatabaseUser,omitempty"`
	VectorDatabasePassword string `json:"VectorDatabasePassword,omitempty"`

	// Advanced RAG settings
	UseCitations bool   `json:"UseCitations"`
	ContextSort  bool   `json:"ContextSort"`
	ContextScope int    `json:"ContextScope,omitempty"`
	Rerank       bool   `json:"Rerank"`
	RerankLevel  string `json:"RerankLevel,omitempty"`  // e.g., "DocumentSegment"
	RerankModel  string `json:"RerankModel,omitempty"`  // e.g., "cross-encoder/ms-marco-MiniLM-L-6-v2"
	RerankTopK   int    `json:"RerankTopK,omitempty"`

	// System prompt to establish assistant behavior
	SystemPrompt string `json:"SystemPrompt,omitempty"`

	// Metadata (read-only, not sent in requests)
	CreatedAt time.Time `json:"CreatedAt,omitempty"`
	UpdatedAt time.Time `json:"UpdatedAt,omitempty"`
}

// ConfigRequest is used when creating/updating configs (excludes read-only fields)
type ConfigRequest struct {
	// Name is a human-readable name for this configuration
	Name string `json:"Name"`

	// ChatOnly determines if this is a chat-only assistant (true) or RAG-enabled (false)
	ChatOnly bool `json:"ChatOnly"`

	// Generation settings
	GenerationProvider string  `json:"GenerationProvider"` // e.g., "ollama", "openai", "anthropic"
	GenerationApiKey   string  `json:"GenerationApiKey,omitempty"`
	GenerationModel    string  `json:"GenerationModel"` // Model name for the provider
	Temperature        float32 `json:"Temperature"`
	MaxTokens          int     `json:"MaxTokens"`
	TopP               float32 `json:"TopP"`

	// Ollama-specific settings (when GenerationProvider == "ollama")
	OllamaHostname      string `json:"OllamaHostname,omitempty"`
	OllamaPort          int    `json:"OllamaPort,omitempty"`
	OllamaContextLength int    `json:"OllamaContextLength,omitempty"`

	// RAG-specific settings (required when ChatOnly == false)
	EmbeddingModel         string `json:"EmbeddingModel,omitempty"`
	MaxResults             int    `json:"MaxResults,omitempty"`
	VectorDatabaseName     string `json:"VectorDatabaseName,omitempty"`
	VectorDatabaseTable    string `json:"VectorDatabaseTable,omitempty"`
	VectorDatabaseHostname string `json:"VectorDatabaseHostname,omitempty"`
	VectorDatabasePort     int    `json:"VectorDatabasePort,omitempty"`
	VectorDatabaseUser     string `json:"VectorDatabaseUser,omitempty"`
	VectorDatabasePassword string `json:"VectorDatabasePassword,omitempty"`

	// Advanced RAG settings
	UseCitations bool   `json:"UseCitations"`
	ContextSort  bool   `json:"ContextSort"`
	ContextScope int    `json:"ContextScope,omitempty"`
	Rerank       bool   `json:"Rerank"`
	RerankLevel  string `json:"RerankLevel,omitempty"`  // e.g., "DocumentSegment"
	RerankModel  string `json:"RerankModel,omitempty"`  // e.g., "cross-encoder/ms-marco-MiniLM-L-6-v2"
	RerankTopK   int    `json:"RerankTopK,omitempty"`

	// System prompt to establish assistant behavior
	SystemPrompt string `json:"SystemPrompt,omitempty"`
}

// ConfigListResponse represents the response from listing all configs
type ConfigListResponse struct {
	Configs []Config `json:"configs"`
	Total   int      `json:"total"`
}

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code,omitempty"`
}
