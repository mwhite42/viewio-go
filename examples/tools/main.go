package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	viewio "github.com/mwhite42/viewio-go"
)

func main() {
	ctx := context.Background()

	// Configuration
	baseURL := getEnv("VIEWIO_BASE_URL", "http://s76:9000")
	tenantGUID := getEnv("VIEWIO_TENANT_GUID", "00000000-0000-0000-0000-000000000000")
	chatGUID := getEnv("VIEWIO_CHAT_GUID", "2a6ff20e-2de2-4d94-88b8-21e029c74f7c")
	authToken := getEnv("VIEWIO_AUTH_TOKEN", "")

	// Optional: ChatOnly assistant for fast tool calling (recommended)
	// This assistant should have NO vector database attached
	toolCallingChatGUID := getEnv("VIEWIO_TOOL_CALLING_CHAT_GUID", "")

	// Create client (this one has RAG for final answers)
	client := viewio.NewClient(baseURL, tenantGUID, chatGUID, authToken)

	// Create tool registry
	registry := viewio.NewToolRegistry()

	fmt.Println("=== View.io Tool Integration Demo ===")
	fmt.Println()

	// Example 1: Register a Go function tool
	fmt.Println("Registering tools...")
	fmt.Println()

	err := registry.RegisterFunction(
		"get_weather",
		"Get the current weather for a city",
		map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"city": map[string]interface{}{
					"type":        "string",
					"description": "The city name",
				},
			},
			"required": []string{"city"},
		},
		func(ctx context.Context, args map[string]interface{}) (string, error) {
			city := args["city"].(string)
			// Simulate weather API call
			temps := []int{65, 70, 75, 80, 85}
			conditions := []string{"Sunny", "Partly Cloudy", "Cloudy", "Rainy"}
			temp := temps[rand.Intn(len(temps))]
			condition := conditions[rand.Intn(len(conditions))]
			return fmt.Sprintf("%s, %d°F in %s", condition, temp, city), nil
		},
	)
	if err != nil {
		log.Fatalf("Failed to register get_weather: %v", err)
	}

	// Example 2: Register another function tool
	err = registry.RegisterFunction(
		"calculate",
		"Perform a mathematical calculation",
		map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"expression": map[string]interface{}{
					"type":        "string",
					"description": "Mathematical expression to evaluate (e.g., '2+2', '10*5')",
				},
			},
			"required": []string{"expression"},
		},
		func(ctx context.Context, args map[string]interface{}) (string, error) {
			expr := args["expression"].(string)
			// Simple calculator (for demo purposes)
			// In production, use a proper expression parser
			result := "42" // Simplified for demo
			return fmt.Sprintf("The result of %s is %s", expr, result), nil
		},
	)
	if err != nil {
		log.Fatalf("Failed to register calculate: %v", err)
	}

	// Example 3: Register an external command tool
	err = registry.RegisterCommand(
		"get_current_time",
		"Get the current time",
		map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
		},
		"date",
		[]string{"+%Y-%m-%d %H:%M:%S"},
	)
	if err != nil {
		log.Fatalf("Failed to register get_current_time: %v", err)
	}

	// Example 4: Another external command - list files
	err = registry.RegisterCommand(
		"list_files",
		"List files in a directory",
		map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"directory": map[string]interface{}{
					"type":        "string",
					"description": "Directory path to list",
				},
			},
			"required": []string{"directory"},
		},
		"ls",
		[]string{"-la", "{{.directory}}"},
	)
	if err != nil {
		log.Fatalf("Failed to register list_files: %v", err)
	}

	fmt.Printf("Registered %d tools\n\n", len(registry.List()))

	// Test queries
	queries := []string{
		"What's the weather like in San Francisco?",
		"What time is it right now?",
		"What's the weather in New York and what time is it?",
	}

	for i, query := range queries {
		fmt.Printf("--- Query %d ---\n", i+1)
		fmt.Printf("User: %s\n\n", query)

		// Get verbose settings from environment (for debugging)
		verboseFull := os.Getenv("VIEWIO_VERBOSE_FULL") == "true"

		resp, err := client.ChatWithTools(ctx,
			[]viewio.Message{
				{Role: "user", Content: query},
			},
			registry,
			&viewio.ChatWithToolsOptions{
				MaxIterations:       5,
				ToolCallingChatGUID: toolCallingChatGUID, // Use ChatOnly assistant for fast tool loop
				SimplifyHistory:     false,               // Set true to send only question+results to RAG (cleaner)
				Verbose:             true,                // Enable detailed logging
				VerboseFull:         verboseFull,         // Set VIEWIO_VERBOSE_FULL=true to see complete messages
			},
		)

		if err != nil {
			log.Printf("Error: %v\n\n", err)
			continue
		}

		fmt.Printf("Assistant: %s\n\n", resp.Response)

		if len(resp.SourceDocuments) > 0 {
			fmt.Printf("(Retrieved from %d source documents)\n", len(resp.SourceDocuments))
		}

		// Small delay between queries
		if i < len(queries)-1 {
			time.Sleep(1 * time.Second)
		}
	}

	fmt.Println("=== Demo Complete ===")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
