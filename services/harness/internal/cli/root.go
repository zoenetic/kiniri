// Package cli builds the cobra command tree for the harness binary.
package cli

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

// Root returns the top-level harness command. `harness` with no subcommand
// runs the server, matching the spec.
func Root() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "harness",
		Short:         "Local proxy + corpus for personal AI chat",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(c *cobra.Command, args []string) error {
			return runServe(c.Context())
		},
	}

	cmd.AddCommand(serveCmd(), queryCmd(), exportCmd())
	return cmd
}

func newLogger() *slog.Logger {
	level := slog.LevelInfo
	if os.Getenv("HARNESS_DEBUG") != "" {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}
