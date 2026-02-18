package runtime

import (
	"context"
	"errors"
	"os"
	"sync"

	"github.com/google/uuid"
	"github.com/lazyvibe/vibemux/internal/model"
	"github.com/lazyvibe/vibemux/internal/runtime/driver"
)

// SessionKey builds a compound key for the session map.
// When worktreeID is empty, returns just projectID for backwards compatibility.
func SessionKey(projectID, worktreeID string) string {
	if worktreeID == "" {
		return projectID
	}
	return projectID + ":" + worktreeID
}

// Engine manages PTY sessions for multiple projects.
type Engine interface {
	// CreateSession creates and starts a new session for a project.
	CreateSession(ctx context.Context, project *model.Project, profile *model.Profile, opts driver.SessionOpts) (Session, error)
	// CreateSessionInDir creates and starts a new session in a specific directory (for worktrees).
	CreateSessionInDir(ctx context.Context, sessionKey, workDir string, profile *model.Profile, opts driver.SessionOpts) (Session, error)
	// ResumeSession resumes a suspended session using --resume.
	ResumeSession(ctx context.Context, project *model.Project, profile *model.Profile, claudeSessionID string) (Session, error)
	// GetSession retrieves an existing session by key.
	GetSession(sessionKey string) (Session, bool)
	// ListSessions returns all active sessions.
	ListSessions() []Session
	// CloseSession stops and removes a session.
	CloseSession(sessionKey string) error
	// SuspendSession suspends a session for later resume.
	SuspendSession(sessionKey string) error
	// CloseAll stops and removes all sessions.
	CloseAll() error
	// SuspendAll suspends all running sessions.
	SuspendAll() error
}

// DefaultEngine is the default implementation of Engine.
type DefaultEngine struct {
	mu       sync.RWMutex
	sessions map[string]*PTYSession
	registry *driver.Registry
}

// NewEngine creates a new runtime engine.
func NewEngine() *DefaultEngine {
	return NewEngineWithConfig(driver.Config{})
}

// NewEngineWithConfig creates a new runtime engine with configuration.
func NewEngineWithConfig(cfg driver.Config) *DefaultEngine {
	return &DefaultEngine{
		sessions: make(map[string]*PTYSession),
		registry: driver.NewRegistryWithConfig(cfg),
	}
}

// CreateSession creates and starts a new PTY session.
// Uses project.ID as the session key and project.Path as workDir.
func (e *DefaultEngine) CreateSession(ctx context.Context, project *model.Project, profile *model.Profile, opts driver.SessionOpts) (Session, error) {
	if project == nil {
		return nil, errors.New("project is nil")
	}
	return e.CreateSessionInDir(ctx, project.ID, project.Path, profile, opts)
}

// CreateSessionInDir creates and starts a new session with an explicit key and working directory.
func (e *DefaultEngine) CreateSessionInDir(ctx context.Context, sessionKey, workDir string, profile *model.Profile, opts driver.SessionOpts) (Session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Check if session already exists
	if existing, ok := e.sessions[sessionKey]; ok {
		if existing.Status() == model.SessionStatusRunning {
			return existing, nil
		}
		delete(e.sessions, sessionKey)
	}

	// Use native driver for all profiles; command line is user-defined.
	d, ok := e.registry.Get(model.DriverNative)
	if !ok {
		return nil, errors.New("driver not found: native")
	}

	if info, err := os.Stat(workDir); err != nil || !info.IsDir() {
		return nil, errors.New("work dir not found: " + workDir)
	}

	// Generate a Claude session ID if not provided
	claudeSessionID := opts.SessionID
	if claudeSessionID == "" && opts.ResumeSessionID == "" {
		claudeSessionID = uuid.New().String()
		opts.SessionID = claudeSessionID
	}

	// Build command
	cmd, err := d.BuildCommand(workDir, profile, opts)
	if err != nil {
		return nil, err
	}

	// Create session
	session := NewPTYSession(sessionKey, claudeSessionID, cmd)

	// Start session
	if err := session.Start(ctx); err != nil {
		return nil, err
	}

	// Store session
	e.sessions[sessionKey] = session

	return session, nil
}

// ResumeSession resumes a suspended session using --resume flag.
func (e *DefaultEngine) ResumeSession(ctx context.Context, project *model.Project, profile *model.Profile, claudeSessionID string) (Session, error) {
	opts := driver.SessionOpts{
		ResumeSessionID: claudeSessionID,
	}
	return e.CreateSession(ctx, project, profile, opts)
}

// GetSession retrieves an existing session.
func (e *DefaultEngine) GetSession(sessionKey string) (Session, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	session, ok := e.sessions[sessionKey]
	if !ok {
		return nil, false
	}
	return session, true
}

// ListSessions returns all sessions.
func (e *DefaultEngine) ListSessions() []Session {
	e.mu.RLock()
	defer e.mu.RUnlock()

	result := make([]Session, 0, len(e.sessions))
	for _, s := range e.sessions {
		result = append(result, s)
	}
	return result
}

// CloseSession stops and removes a session.
func (e *DefaultEngine) CloseSession(sessionKey string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	session, ok := e.sessions[sessionKey]
	if !ok {
		return nil
	}

	if err := session.Stop(); err != nil {
		return err
	}

	delete(e.sessions, sessionKey)
	return nil
}

// SuspendSession suspends a session for later resume.
func (e *DefaultEngine) SuspendSession(sessionKey string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	session, ok := e.sessions[sessionKey]
	if !ok {
		return nil
	}

	if err := session.Suspend(); err != nil {
		return err
	}

	delete(e.sessions, sessionKey)
	return nil
}

// CloseAll stops and removes all sessions.
func (e *DefaultEngine) CloseAll() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	var lastErr error
	for id, session := range e.sessions {
		if err := session.Stop(); err != nil {
			lastErr = err
		}
		delete(e.sessions, id)
	}
	return lastErr
}

// SuspendAll suspends all running sessions.
func (e *DefaultEngine) SuspendAll() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	var lastErr error
	for id, session := range e.sessions {
		if session.Status() == model.SessionStatusRunning {
			if err := session.Suspend(); err != nil {
				lastErr = err
			}
		} else {
			if err := session.Stop(); err != nil {
				lastErr = err
			}
		}
		delete(e.sessions, id)
	}
	return lastErr
}

// GetSessionStatus returns the status of a session without the full session.
func (e *DefaultEngine) GetSessionStatus(sessionKey string) model.SessionStatus {
	e.mu.RLock()
	defer e.mu.RUnlock()

	session, ok := e.sessions[sessionKey]
	if !ok {
		return model.SessionStatusIdle
	}
	return session.Status()
}
