package tests

import (
	"context"
	"os"
	"testing"

	"github.com/Pratchaya0/go-github-requirements-mcp/internal/excel"
	"github.com/Pratchaya0/go-github-requirements-mcp/internal/github"
	"github.com/Pratchaya0/go-github-requirements-mcp/internal/mcp"
)

func TestFullWorkflow(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	// Setup
	githubToken := os.Getenv("GITHUB_TOKEN")
	if githubToken == "" {
		t.Skip("GITHUB_TOKEN not set")
	}

	excelProcessor := excel.NewProcessor(50*1024*1024, "/tmp")
	githubClient := github.NewClient(githubToken)
	mcpServer := mcp.NewServer("test", "1.0.0", excelProcessor, githubClient)

	// Test processing
	args := map[string]interface{}{
		"file_path":    "../testdata/sample_requirements.xlsx",
		"repository":   "yourusername/test-repo",
		"project_name": "Test Project",
	}

	result, err := mcpServer.HandleToolCall(context.Background(), args)
	if err != nil {
		t.Fatalf("Tool call failed: %v", err)
	}

	if len(result.Content) == 0 {
		t.Fatal("No result content")
	}
}
