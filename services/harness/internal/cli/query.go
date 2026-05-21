package cli

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zoenetic/harness/internal/config"
	"github.com/zoenetic/harness/internal/storage"
)

func queryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query [SQL]",
		Short: "Run a SQL query against the corpus and print the result as CSV",
		Args:  cobra.MinimumNArgs(1),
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

			query := strings.Join(args, " ")
			rows, err := store.DB().QueryContext(c.Context(), query)
			if err != nil {
				return fmt.Errorf("query: %w", err)
			}
			defer rows.Close()

			cols, err := rows.Columns()
			if err != nil {
				return err
			}

			w := csv.NewWriter(os.Stdout)
			defer w.Flush()
			if err := w.Write(cols); err != nil {
				return err
			}

			vals := make([]any, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}

			for rows.Next() {
				if err := rows.Scan(ptrs...); err != nil {
					return err
				}
				record := make([]string, len(cols))
				for i, v := range vals {
					record[i] = fmt.Sprint(v)
				}
				if err := w.Write(record); err != nil {
					return err
				}
			}
			return rows.Err()
		},
	}
	return cmd
}
