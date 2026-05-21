// Package storage provides persistence for harness conversations using SQLite.
//
// The schema keeps a normalized view of conversations alongside the raw JSON
// payloads of every request and response, so the schema can evolve without
// losing fidelity to what was actually exchanged with the upstream model.
package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Store wraps a SQLite database handle.
type Store struct {
	db *sql.DB
}

// Open opens (and migrates) the SQLite database at the given path. The parent
// directory is created if it does not yet exist.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite serializes writes; one conn keeps it simple.

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the underlying database handle.
func (s *Store) Close() error {
	return s.db.Close()
}

// DB exposes the underlying *sql.DB for read-only consumers (eg. the query CLI).
func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS conversations (
			id          TEXT PRIMARY KEY,
			created_at  TEXT NOT NULL,
			updated_at  TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS requests (
			id              TEXT PRIMARY KEY,
			conversation_id TEXT NOT NULL,
			created_at      TEXT NOT NULL,
			model           TEXT NOT NULL,
			system_prompt   TEXT,
			raw_json        TEXT NOT NULL,
			FOREIGN KEY (conversation_id) REFERENCES conversations(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_requests_conv ON requests(conversation_id, created_at)`,
		`CREATE TABLE IF NOT EXISTS responses (
			id              TEXT PRIMARY KEY,
			request_id      TEXT NOT NULL,
			created_at      TEXT NOT NULL,
			content_text    TEXT,
			stop_reason     TEXT,
			input_tokens    INTEGER,
			output_tokens   INTEGER,
			raw_json        TEXT NOT NULL,
			FOREIGN KEY (request_id) REFERENCES requests(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_responses_req ON responses(request_id)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id              TEXT PRIMARY KEY,
			conversation_id TEXT NOT NULL,
			request_id      TEXT,
			role            TEXT NOT NULL,
			content         TEXT NOT NULL,
			parts_json      TEXT,
			position        INTEGER NOT NULL,
			created_at      TEXT NOT NULL,
			FOREIGN KEY (conversation_id) REFERENCES conversations(id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_conv ON messages(conversation_id, position)`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("migrate: %w (%s)", err, q)
		}
	}
	return nil
}

// Message is a single UI message captured from a chat request.
type Message struct {
	ID        string
	Role      string
	Content   string
	PartsJSON string
	Position  int
}

// RecordedRequest is everything the harness knows when it begins handling a chat.
type RecordedRequest struct {
	RequestID      string
	ConversationID string
	Model          string
	SystemPrompt   string
	RawJSON        string
	Messages       []Message
}

// RecordRequest persists a request and any new messages atomically. It is
// idempotent: repeated calls with the same ids are no-ops.
func (s *Store) RecordRequest(ctx context.Context, r RecordedRequest) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO conversations(id, created_at, updated_at) VALUES(?,?,?)
		 ON CONFLICT(id) DO UPDATE SET updated_at = excluded.updated_at`,
		r.ConversationID, now, now,
	); err != nil {
		return fmt.Errorf("insert conversation: %w", err)
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO requests(id, conversation_id, created_at, model, system_prompt, raw_json)
		 VALUES(?,?,?,?,?,?)`,
		r.RequestID, r.ConversationID, now, r.Model, r.SystemPrompt, r.RawJSON,
	); err != nil {
		return fmt.Errorf("insert request: %w", err)
	}

	for _, m := range r.Messages {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO messages(id, conversation_id, request_id, role, content, parts_json, position, created_at)
			 VALUES(?,?,?,?,?,?,?,?)`,
			m.ID, r.ConversationID, r.RequestID, m.Role, m.Content, m.PartsJSON, m.Position, now,
		); err != nil {
			return fmt.Errorf("insert message: %w", err)
		}
	}

	return tx.Commit()
}

// RecordedResponse captures the assistant's final reply.
type RecordedResponse struct {
	ResponseID     string
	RequestID      string
	ConversationID string
	AssistantMsgID string
	Content        string
	StopReason     string
	InputTokens    int
	OutputTokens   int
	RawJSON        string
	Position       int
}

// RecordResponse persists the assistant's reply and adds it to the message log.
func (s *Store) RecordResponse(ctx context.Context, r RecordedResponse) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	if _, err := tx.ExecContext(ctx,
		`INSERT OR IGNORE INTO responses(id, request_id, created_at, content_text, stop_reason, input_tokens, output_tokens, raw_json)
		 VALUES(?,?,?,?,?,?,?,?)`,
		r.ResponseID, r.RequestID, now, r.Content, r.StopReason, r.InputTokens, r.OutputTokens, r.RawJSON,
	); err != nil {
		return fmt.Errorf("insert response: %w", err)
	}

	if r.AssistantMsgID != "" {
		partsJSON, _ := json.Marshal([]map[string]string{{"type": "text", "text": r.Content}})
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO messages(id, conversation_id, request_id, role, content, parts_json, position, created_at)
			 VALUES(?,?,?,?,?,?,?,?)`,
			r.AssistantMsgID, r.ConversationID, r.RequestID, "assistant", r.Content, string(partsJSON), r.Position, now,
		); err != nil {
			return fmt.Errorf("insert assistant message: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE conversations SET updated_at = ? WHERE id = ?`, now, r.ConversationID,
	); err != nil {
		return err
	}

	return tx.Commit()
}

// NextMessagePosition returns the next sequential position for a conversation.
func (s *Store) NextMessagePosition(ctx context.Context, conversationID string) (int, error) {
	var pos sql.NullInt64
	err := s.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) FROM messages WHERE conversation_id = ?`,
		conversationID,
	).Scan(&pos)
	if err != nil {
		return 0, err
	}
	return int(pos.Int64) + 1, nil
}
