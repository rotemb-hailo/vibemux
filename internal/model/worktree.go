package model

import (
	"time"

	"github.com/google/uuid"
)

// Worktree represents a git worktree linked to a project.
type Worktree struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Branch    string `json:"branch"`
	Path      string `json:"path"`      // Absolute filesystem path
	IsMain    bool   `json:"is_main"`   // Main working tree vs linked worktree
	CreatedAt int64  `json:"created_at"`
}

// NewWorktree creates a new Worktree with a generated UUID.
func NewWorktree(projectID, branch, path string, isMain bool) *Worktree {
	return &Worktree{
		ID:        uuid.New().String(),
		ProjectID: projectID,
		Branch:    branch,
		Path:      path,
		IsMain:    isMain,
		CreatedAt: time.Now().Unix(),
	}
}
