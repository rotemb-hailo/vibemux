package model

import (
	"time"

	"github.com/google/uuid"
)

// SessionInfo holds persisted metadata for a Claude session,
// enabling suspend/resume across VibeMux restarts.
type SessionInfo struct {
	ID              string        `json:"id"`
	ClaudeSessionID string        `json:"claude_session_id"`
	ProjectID       string        `json:"project_id"`
	WorktreeID      string        `json:"worktree_id,omitempty"`
	WorkDir         string        `json:"work_dir"`
	ProfileID       string        `json:"profile_id"`
	Status          SessionStatus `json:"status"`
	CreatedAt       int64         `json:"created_at"`
	SuspendedAt     int64         `json:"suspended_at,omitempty"`
}

// NewSessionInfo creates a new SessionInfo with generated IDs.
func NewSessionInfo(projectID, worktreeID, workDir, profileID string) *SessionInfo {
	return &SessionInfo{
		ID:              uuid.New().String(),
		ClaudeSessionID: uuid.New().String(),
		ProjectID:       projectID,
		WorktreeID:      worktreeID,
		WorkDir:         workDir,
		ProfileID:       profileID,
		Status:          SessionStatusRunning,
		CreatedAt:       time.Now().Unix(),
	}
}

// MarkSuspended updates the session info to suspended state.
func (s *SessionInfo) MarkSuspended() {
	s.Status = SessionStatusSuspended
	s.SuspendedAt = time.Now().Unix()
}

// MarkRunning updates the session info to running state.
func (s *SessionInfo) MarkRunning() {
	s.Status = SessionStatusRunning
	s.SuspendedAt = 0
}
