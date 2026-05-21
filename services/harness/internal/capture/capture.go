// Package capture writes each request/response pair to disk as JSON, mirroring
// what gets indexed into the SQLite corpus. Files are written under
// {dataDir}/conversations/{conversation_id}/{timestamp}-{request_id}.json so a
// human can browse the corpus directly without opening the database.
package capture

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Writer persists JSON capture files alongside the corpus database.
type Writer struct {
	root string
}

// New creates a Writer rooted at dataDir/conversations.
func New(dataDir string) (*Writer, error) {
	root := filepath.Join(dataDir, "conversations")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create capture dir: %w", err)
	}
	return &Writer{root: root}, nil
}

// Envelope is the on-disk representation of a single interaction.
type Envelope struct {
	ConversationID string          `json:"conversation_id"`
	RequestID      string          `json:"request_id"`
	ResponseID     string          `json:"response_id,omitempty"`
	StartedAt      time.Time       `json:"started_at"`
	FinishedAt     time.Time       `json:"finished_at,omitempty"`
	Model          string          `json:"model"`
	SystemPrompt   string          `json:"system_prompt,omitempty"`
	Request        json.RawMessage `json:"request"`
	Response       json.RawMessage `json:"response,omitempty"`
	StopReason     string          `json:"stop_reason,omitempty"`
	InputTokens    int             `json:"input_tokens,omitempty"`
	OutputTokens   int             `json:"output_tokens,omitempty"`
	Error          string          `json:"error,omitempty"`
}

// Write atomically writes the envelope under the conversation directory.
func (w *Writer) Write(env Envelope) (string, error) {
	dir := filepath.Join(w.root, env.ConversationID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create conversation dir: %w", err)
	}

	ts := env.StartedAt.UTC().Format("20060102T150405.000000000")
	name := fmt.Sprintf("%s-%s.json", ts, env.RequestID)
	path := filepath.Join(dir, name)

	tmp := path + ".tmp"
	b, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	return path, nil
}
