package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Pratchaya0/go-github-requirements-mcp/internal/excel"
	"github.com/Pratchaya0/go-github-requirements-mcp/internal/github"
	"github.com/Pratchaya0/go-github-requirements-mcp/pkg/models"
	"github.com/go-playground/validator"
	"github.com/mark3labs/mcp-go/mcp"
)

type Server struct {
	name           string
	version        string
	excelProcessor *excel.Processor
	githubClient   *github.Client
	validator      *validator.Validate
}

func NewServer(name, version string, excelProcessor *excel.Processor, githubClient *github.Client) *Server {
	return &Server{
		name:           name,
		version:        version,
		excelProcessor: excelProcessor,
		githubClient:   githubClient,
		validator:      validator.New(),
	}
}

func (s *Server) GetTools() []mcp.Tool {
	return []mcp.Tool{
		{
			Name:        "process_requirements",
			Description: "Process Excel requirements file and create GitHub issues with project board",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"file_path": {
						"type":        "string",
						"description": "Path to Excel file containing requirements",
					},
					"repository": {
						"type":        "string",
						"description": "GitHub repository in format owner/repo",
					},
					"project_name": {
						"type":        "string",
						"description": "Name for the new project board",
					},
				},
				"required": []string{"file_path", "repository", "project_name"},
			},
		},
	}
}

func (s *Server) HandleToolCall(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	switch request.Params.Name {
	case "process_requirements":
		return s.processRequirements(ctx, request.Params.Arguments)
	default:
		return nil, fmt.Errorf("unknown tool: %s", request.Params.Name)
	}
}

func (s *Server) processRequirements(ctx context.Context, args map[string]interface{}) (*mcp.CallToolResult, error) {
	// Parse request
	var req models.ProcessRequest
	if err := s.mapToStruct(args, &req); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Validate request
	if err := s.validator.Struct(&req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Parse repository
	parts := strings.Split(req.Repository, "/")
	if len(parts) != 2 {
		return nil, fmt.Errorf("repository must be in format owner/repo")
	}
	owner, repo := parts[0], parts[1]

	// Process Excel file
	requirements, err := s.excelProcessor.ProcessFile(req.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to process Excel file: %w", err)
	}

	// Create GitHub project
	projectID, err := s.githubClient.CreateProject(ctx, owner, req.ProjectName)
	if err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}

	// Create issues
	if err := s.githubClient.CreateIssuesFromRequirements(ctx, owner, repo, requirements); err != nil {
		return nil, fmt.Errorf("failed to create issues: %w", err)
	}

	result := models.ProcessResult{
		Requirements:  requirements,
		ProjectID:     projectID,
		IssuesCreated: len(requirements),
		SprintCreated: true,
		Message:       fmt.Sprintf("Successfully processed %d requirements", len(requirements)),
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{{
			Type: "text",
			Text: result.Message,
		}},
	}, nil
}

func (s *Server) mapToStruct(data map[string]interface{}, result interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonData, result)
}
