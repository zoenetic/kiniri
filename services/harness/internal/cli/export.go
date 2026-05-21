package cli

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"

	"github.com/spf13/cobra"

	"github.com/zoenetic/harness/internal/config"
	"github.com/zoenetic/harness/internal/storage"
)

func exportCmd() *cobra.Command {
	var out string
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Dump the corpus to JSON (stdout or a file)",
		RunE: func(c *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			store, err := storage.Open(cfg.DBPath)
			if err != nil {
				return err
			}
			defer store.Close()

			dump, err := buildDump(c.Context(), store.DB())
			if err != nil {
				return err
			}

			w := os.Stdout
			if out != "" {
				f, err := os.Create(out)
				if err != nil {
					return err
				}
				defer f.Close()
				w = f
			}
			enc := json.NewEncoder(w)
			enc.SetIndent("", "  ")
			return enc.Encode(dump)
		},
	}
	cmd.Flags().StringVarP(&out, "out", "o", "", "output file (default stdout)")
	return cmd
}

type exportConversation struct {
	ID        string           `json:"id"`
	CreatedAt string           `json:"created_at"`
	UpdatedAt string           `json:"updated_at"`
	Messages  []map[string]any `json:"messages"`
	Requests  []map[string]any `json:"requests"`
	Responses []map[string]any `json:"responses"`
}

func buildDump(ctx context.Context, db *sql.DB) ([]exportConversation, error) {
	convRows, err := db.QueryContext(ctx, `SELECT id, created_at, updated_at FROM conversations ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer convRows.Close()

	out := []exportConversation{}
	for convRows.Next() {
		var c exportConversation
		if err := convRows.Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		if c.Messages, err = queryRows(ctx, db,
			`SELECT id, role, content, parts_json, position, created_at FROM messages
			 WHERE conversation_id = ? ORDER BY position`, c.ID); err != nil {
			return nil, err
		}
		if c.Requests, err = queryRows(ctx, db,
			`SELECT id, created_at, model, system_prompt, raw_json FROM requests
			 WHERE conversation_id = ? ORDER BY created_at`, c.ID); err != nil {
			return nil, err
		}
		if c.Responses, err = queryRows(ctx, db,
			`SELECT r.id, r.created_at, r.content_text, r.stop_reason, r.input_tokens, r.output_tokens, r.raw_json
			 FROM responses r JOIN requests req ON req.id = r.request_id
			 WHERE req.conversation_id = ? ORDER BY r.created_at`, c.ID); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, convRows.Err()
}

func queryRows(ctx context.Context, db *sql.DB, q string, args ...any) ([]map[string]any, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	out := []map[string]any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		m := make(map[string]any, len(cols))
		for i, c := range cols {
			m[c] = vals[i]
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
