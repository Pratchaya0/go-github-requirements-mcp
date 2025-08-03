package github

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Pratchaya0/go-github-requirements-mcp/pkg/models"
	"github.com/google/go-github/github"
	"github.com/shurcooL/githubv4"
	"golang.org/x/oauth2"
)

type Client struct {
	restClient    *github.Client
	graphqlClient *githubv4.Client
	token         string
}

func NewClient(token string) *Client {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(context.Background(), ts)

	return &Client{
		restClient:    github.NewClient(tc),
		graphqlClient: githubv4.NewClient(tc),
		token:         token,
	}
}

func (c *Client) CreateIssuesFromRequirements(ctx context.Context, owner, repo string, requirements []models.Requirement) error {
	for _, req := range requirements {
		issue := &github.IssueRequest{
			Title: github.String(fmt.Sprintf("[%s] %s", req.ID, req.Title)),
			Body:  github.String(c.formatIssueBody(req)),
			Labels: &[]string{
				"requirement",
				fmt.Sprintf("priority:%s", strings.ToLower(req.Priority)),
			},
		}

		if req.Assignee != "" {
			issue.Assignees = &[]string{req.Assignee}
		}

		_, _, err := c.restClient.Issues.Create(ctx, owner, repo, issue)
		if err != nil {
			return fmt.Errorf("failed to create issue for %s: %w", req.ID, err)
		}

		// Rate limiting
		time.Sleep(100 * time.Millisecond)
	}

	return nil
}

func (c *Client) formatIssueBody(req models.Requirement) string {
	body := fmt.Sprintf(`**Requirement ID:** %s

**Description:**
%s

**Priority:** %s`, req.ID, req.Description, req.Priority)

	if len(req.Tags) > 0 {
		body += fmt.Sprintf("\n\n**Tags:** %s", strings.Join(req.Tags, ", "))
	}

	if req.StoryPoints > 0 {
		body += fmt.Sprintf("\n**Story Points:** %d", req.StoryPoints)
	}

	return body
}

func (c *Client) CreateProject(ctx context.Context, owner, title string) (string, error) {
	// This is a simplified version - in production you'd use GraphQL for Projects v2
	var mutation struct {
		CreateProjectV2 struct {
			ProjectV2 struct {
				ID string
			}
		} `graphql:"createProjectV2(input: $input)"`
	}

	input := githubv4.CreateProjectV2Input{
		OwnerID: githubv4.ID(owner),
		Title:   githubv4.String(title),
	}

	err := c.graphqlClient.Mutate(ctx, &mutation, input, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create project: %w", err)
	}

	return mutation.CreateProjectV2.ProjectV2.ID, nil
}
