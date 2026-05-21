package config

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
)

// Config is the runtime configuration for the harness.
type Config struct {
	Addr           string
	DataDir        string
	DBPath         string
	AnthropicKey   string
	AnthropicModel string
	SystemPrompt   string
	MaxTokens      int
}

// Load reads configuration from environment variables and applies defaults.
// The Anthropic API key is required to serve traffic but optional for
// corpus-only subcommands; callers should validate as appropriate.
func Load() (*Config, error) {
	addr := envOr("HARNESS_ADDR", ":8080")
	dataDir := envOr("HARNESS_DATA_DIR", "./data")
	dbPath := envOr("HARNESS_DB_PATH", filepath.Join(dataDir, "corpus.db"))
	model := envOr("ANTHROPIC_MODEL", "claude-sonnet-4-6")
	systemPrompt := envOr("HARNESS_SYSTEM_PROMPT", "You are a helpful assistant.")

	maxTokens := 4096
	if v := os.Getenv("ANTHROPIC_MAX_TOKENS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, errors.New("ANTHROPIC_MAX_TOKENS must be an integer")
		}
		maxTokens = n
	}

	return &Config{
		Addr:           addr,
		DataDir:        dataDir,
		DBPath:         dbPath,
		AnthropicKey:   os.Getenv("ANTHROPIC_API_KEY"),
		AnthropicModel: model,
		SystemPrompt:   systemPrompt,
		MaxTokens:      maxTokens,
	}, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
