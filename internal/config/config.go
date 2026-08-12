package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

type SSHConfig struct {
	Timeout            time.Duration
	KnownHosts         string
	StrictHostKeyCheck bool
}

type Config struct {
	HTTPAddr           string
	CallbackAddr       string
	DatabaseURL        string
	CallbackURL        string
	CallbackToken      string
	AgentBinaryPath    string
	RemoteAgentDir     string
	RemoteScriptDir    string
	SSH                SSHConfig
	LogLevel           slog.Level
}

func Load() (Config, error) {
	level := slog.LevelInfo
	switch strings.ToLower(getenv("LOG_LEVEL", "info")) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	timeout, err := time.ParseDuration(getenv("SSH_TIMEOUT", "10s"))
	if err != nil {
		return Config{}, fmt.Errorf("SSH_TIMEOUT: %w", err)
	}

	strict := strings.EqualFold(getenv("SSH_STRICT_HOST_KEY_CHECKING", "false"), "true")

	cfg := Config{
		HTTPAddr:        getenv("HTTP_ADDR", ":8080"),
		CallbackAddr:    getenv("CALLBACK_ADDR", ":8081"),
		DatabaseURL:     getenv("DATABASE_URL", ""),
		CallbackURL:     getenv("CALLBACK_URL", ""),
		CallbackToken:   getenv("CALLBACK_TOKEN", ""),
		AgentBinaryPath: getenv("AGENT_BINARY_PATH", "./bin/agent"),
		RemoteAgentDir:  getenv("REMOTE_AGENT_DIR", "/opt/script-monitor"),
		RemoteScriptDir: getenv("REMOTE_SCRIPT_DIR", "/opt/script-monitor/scripts"),
		SSH: SSHConfig{
			Timeout:            timeout,
			KnownHosts:         getenv("SSH_KNOWN_HOSTS", ""),
			StrictHostKeyCheck: strict,
		},
		LogLevel: level,
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.CallbackURL == "" {
		return Config{}, fmt.Errorf("CALLBACK_URL is required")
	}
	if cfg.CallbackToken == "" {
		return Config{}, fmt.Errorf("CALLBACK_TOKEN is required")
	}

	return cfg, nil
}

func getenv(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
