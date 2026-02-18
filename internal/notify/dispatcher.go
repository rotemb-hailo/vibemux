package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gen2brain/beeep"
	"github.com/lazyvibe/vibemux/internal/model"
)

// EventType represents a notification event type.
type EventType string

const (
	EventNotify        EventType = "notify"
	EventInputRequired EventType = "input_required"
	EventTaskCompleted EventType = "task_completed"
	EventError         EventType = "error"
)

// Event describes a notification event.
type Event struct {
	ProjectID   string
	ProjectName string
	Type        EventType
	Title       string
	Message     string
	Timestamp   time.Time
	OutputTail  string // Last few lines of PTY output for rich notifications
}

// TelegramConfig holds Telegram notification settings.
type TelegramConfig struct {
	Token   string // Bot token from config.json
	ChatID  string // Chat ID from config.json
	Enabled bool   // Per-project toggle
}

// Dispatcher sends notifications to configured channels.
type Dispatcher struct {
	client *http.Client
}

// NewDispatcher creates a Dispatcher with sensible defaults.
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// Dispatch sends a notification event using the given config.
func (d *Dispatcher) Dispatch(ctx context.Context, cfg model.NotificationConfig, tg TelegramConfig, event Event) {
	title := strings.TrimSpace(event.Title)
	if title == "" {
		if event.ProjectName != "" {
			title = event.ProjectName
		} else {
			title = "VibeMux"
		}
	}
	message := strings.TrimSpace(event.Message)
	if message == "" {
		message = string(event.Type)
	}
	if len(message) > 800 {
		message = message[:800] + "..."
	}

	if cfg.Desktop {
		_ = beeep.Notify(title, message, "")
	}

	if cfg.WebhookURL != "" {
		payload := map[string]any{
			"project":   event.ProjectName,
			"projectId": event.ProjectID,
			"event":     event.Type,
			"title":     title,
			"message":   message,
			"timestamp": event.Timestamp.Unix(),
		}
		body, err := json.Marshal(payload)
		if err != nil {
			return
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.WebhookURL, bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := d.client.Do(req)
		if err != nil {
			return
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}

	if tg.Enabled && tg.Token != "" && tg.ChatID != "" {
		if event.Type == EventTaskCompleted || event.Type == EventError {
			d.sendTelegram(ctx, tg.Token, tg.ChatID, event)
		}
	}
}

// sendTelegram sends a notification via Telegram Bot API.
func (d *Dispatcher) sendTelegram(ctx context.Context, token, chatID string, event Event) {
	emoji := "\u2705" // check mark
	if event.Type == EventError {
		emoji = "\u274c" // cross mark
	}

	text := fmt.Sprintf("%s *%s* \\| %s\n_%s_",
		emoji,
		escapeTelegramMarkdown(event.ProjectName),
		escapeTelegramMarkdown(string(event.Type)),
		escapeTelegramMarkdown(event.Message),
	)

	if event.OutputTail != "" {
		text += "\n```\n" + escapeTelegramCodeBlock(event.OutputTail) + "\n```"
	}

	// Telegram message limit is 4096 chars
	if len(text) > 4000 {
		text = text[:4000] + "..."
	}

	payload := map[string]any{
		"chat_id":    chatID,
		"text":       text,
		"parse_mode": "MarkdownV2",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

// escapeTelegramMarkdown escapes MarkdownV2 special characters.
func escapeTelegramMarkdown(s string) string {
	replacer := strings.NewReplacer(
		"_", "\\_",
		"*", "\\*",
		"[", "\\[",
		"]", "\\]",
		"(", "\\(",
		")", "\\)",
		"~", "\\~",
		"`", "\\`",
		">", "\\>",
		"#", "\\#",
		"+", "\\+",
		"-", "\\-",
		"=", "\\=",
		"|", "\\|",
		"{", "\\{",
		"}", "\\}",
		".", "\\.",
		"!", "\\!",
	)
	return replacer.Replace(s)
}

// escapeTelegramCodeBlock escapes backticks inside code blocks.
func escapeTelegramCodeBlock(s string) string {
	return strings.ReplaceAll(s, "`", "\\`")
}
