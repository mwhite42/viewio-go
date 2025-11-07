package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	viewio "github.com/mwhite42/viewio-go"
)

func main() {
	// Get configuration from environment variables
	baseURL := os.Getenv("VIEWIO_BASE_URL")
	tenantGUID := os.Getenv("VIEWIO_TENANT_GUID")
	chatGUID := os.Getenv("VIEWIO_CHAT_GUID")

	// Validate required environment variables
	if baseURL == "" {
		log.Fatal("Error: VIEWIO_BASE_URL environment variable is required")
	}
	if tenantGUID == "" {
		log.Fatal("Error: VIEWIO_TENANT_GUID environment variable is required")
	}
	if chatGUID == "" {
		log.Fatal("Error: VIEWIO_CHAT_GUID environment variable is required")
	}

	// Get question from command line arguments
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <question>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nExample:\n")
		fmt.Fprintf(os.Stderr, "  %s \"What is the capital of France?\"\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nRequired environment variables:\n")
		fmt.Fprintf(os.Stderr, "  VIEWIO_BASE_URL      - View.io base URL (e.g., http://s76:9000)\n")
		fmt.Fprintf(os.Stderr, "  VIEWIO_TENANT_GUID   - Tenant GUID\n")
		fmt.Fprintf(os.Stderr, "  VIEWIO_CHAT_GUID     - Chat assistant GUID\n")
		os.Exit(1)
	}

	// Join all arguments as the question
	question := strings.Join(os.Args[1:], " ")

	// Create client (no auth token for public chats)
	client := viewio.NewClient(baseURL, tenantGUID, chatGUID, "")

	// Send the question
	ctx := context.Background()
	resp, err := client.Chat(ctx, []viewio.Message{
		{Role: "user", Content: question},
	})
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	// Print the response
	fmt.Print(resp.Response)

	// Optionally show source count
	if len(resp.SourceDocuments) > 0 {
		fmt.Fprintf(os.Stderr, "\n\n[Retrieved from %d source documents]\n", len(resp.SourceDocuments))
	}
}
