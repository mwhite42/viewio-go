package main

import (
	"context"
	"fmt"
	"log"
	"os"

	viewio "github.com/mwhite42/viewio-go"
)

func main() {
	ctx := context.Background()

	// Configuration
	baseURL := getEnv("VIEWIO_BASE_URL", "http://s76:9000")
	tenantGUID := getEnv("VIEWIO_TENANT_GUID", "00000000-0000-0000-0000-000000000000")
	chatGUID := getEnv("VIEWIO_CHAT_GUID", "2a6ff20e-2de2-4d94-88b8-21e029c74f7c")
	authToken := getEnv("VIEWIO_AUTH_TOKEN", "") // Empty for public chats

	// Create client
	client := viewio.NewClient(baseURL, tenantGUID, chatGUID, authToken)

	fmt.Println("=== View.io Chat Client Demo ===")
	fmt.Println()

	// Example 1: Non-streaming chat
	fmt.Println("1. Non-streaming chat:")
	fmt.Println("User: What is 2+2?")

	resp, err := client.Chat(ctx, []viewio.Message{
		{Role: "user", Content: "What is 2+2? Answer briefly."},
	})
	if err != nil {
		log.Fatalf("Chat failed: %v", err)
	}

	fmt.Printf("Assistant: %s", resp.Response)
	fmt.Printf("(Retrieved %d source documents)\n\n", len(resp.SourceDocuments))

	// Example 2: Streaming chat
	fmt.Println("2. Streaming chat:")
	fmt.Println("User: Count to 5.")
	fmt.Print("Assistant: ")

	err = client.ChatStream(ctx,
		[]viewio.Message{
			{Role: "user", Content: "Count to 5 slowly, one number at a time."},
		},
		func(token string) {
			fmt.Print(token) // Print each token as it arrives
		},
		func(stats viewio.StreamStats) {
			// Print statistics after streaming completes
			fmt.Printf("\n(Tokens: %d, Time: %.2fs, Speed: %.1f tok/s)\n\n",
				stats.InferenceStats.TokenCount,
				stats.InferenceStats.TotalTime,
				stats.InferenceStats.TokensPerSecond)
		},
	)
	if err != nil {
		log.Fatalf("Stream failed: %v", err)
	}

	// Example 3: Multi-turn conversation
	fmt.Println("3. Multi-turn conversation:")
	messages := []viewio.Message{
		{Role: "user", Content: "My name is Alice."},
	}

	// First exchange
	resp, err = client.Chat(ctx, messages)
	if err != nil {
		log.Fatalf("Chat failed: %v", err)
	}
	fmt.Println("User: My name is Alice.")
	fmt.Printf("Assistant: %s", resp.Response)

	// Add assistant response to history
	messages = append(messages, viewio.Message{
		Role:    "assistant",
		Content: resp.Response,
	})

	// Follow-up question
	messages = append(messages, viewio.Message{
		Role:    "user",
		Content: "What's my name?",
	})

	resp, err = client.Chat(ctx, messages)
	if err != nil {
		log.Fatalf("Chat failed: %v", err)
	}
	fmt.Println("User: What's my name?")
	fmt.Printf("Assistant: %s", resp.Response)

	// Example 4: Show source documents (RAG)
	if len(resp.SourceDocuments) > 0 {
		fmt.Println("\n4. Retrieved source documents (RAG):")
		for i, doc := range resp.SourceDocuments[:min(3, len(resp.SourceDocuments))] {
			fmt.Printf("  %d. %s (similarity: %.3f)\n", i+1, doc.Source, doc.Similarity)
		}
	}

	fmt.Println("\n=== Demo Complete ===")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
