package main

import (
	"context"
	"log"
	"os"

	"github.com/Pratchaya0/go-github-requirements-mcp/configs"
	"github.com/Pratchaya0/go-github-requirements-mcp/internal/excel"
	"github.com/Pratchaya0/go-github-requirements-mcp/internal/github"
	"github.com/Pratchaya0/go-github-requirements-mcp/internal/mcp"
	"github.com/joho/godotenv"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Load configuration
	config, err := configs.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize components
	excelProcessor := excel.NewProcessor(config.Security.MaxFileSize, config.Security.TempDir)
	githubClient := github.NewClient(os.Getenv("GITHUB_TOKEN"))

	// Create MCP server
	mcpServer := mcp.NewServer(
		config.Server.Name,
		config.Server.Version,
		excelProcessor,
		githubClient,
	)

	// Create and configure the underlying MCP server
	server := server.NewMCPServer(config.Server.Name, config.Server.Version)

	// Register tools
	tools := mcpServer.GetTools()
	for _, tool := range tools {
		server.AddTool(tool, mcpServer.HandleToolCall)
	}

	log.Printf("Starting GitHub Requirements MCP Server v%s", config.Server.Version)

	// Start server with stdio transport
	if err := server.Serve(context.Background()); err != nil {
		log.Fatal("Server failed:", err)
	}
}
