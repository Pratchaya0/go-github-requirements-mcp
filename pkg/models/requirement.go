package models

type Requirement struct {
	ID          string            `json:"id" validate:"required"`
	Title       string            `json:"title" validate:"required"`
	Description string            `json:"description" validate:"required"`
	Priority    string            `json:"priority" validate:"oneof=Critical High Medium Low"`
	Status      string            `json:"status"`
	Tags        []string          `json:"tags"`
	Assignee    string            `json:"assignee"`
	StoryPoints int               `json:"story_points" validate:"min=0,max=100"`
	Metadata    map[string]string `json:"metadata"`
}

type ProcessResult struct {
	Requirements  []Requirement `json:"requirements"`
	ProjectID     string        `json:"project_id"`
	IssuesCreated int           `json:"issues_created"`
	SprintCreated bool          `json:"sprint_created"`
	Message       string        `json:"message"`
}

type ProcessRequest struct {
	FilePath    string `json:"file_path" validate:"required"`
	Repository  string `json:"repository" validate:"required"`
	ProjectName string `json:"project_name" validate:"required"`
}
