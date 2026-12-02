package main

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"time"
)

type User struct {
	ID       int
	Email    string
	Password string
}

// LogValue decides how slog prints a User, so the password never reaches the logs.
func (u User) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Int("id", u.ID),
		slog.String("email", u.Email),
	)
}

// newLogger takes the destination as a parameter, so tests can log into a buffer.
func newLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}))
}

func main() {
	// The default logger writes text lines to stderr. Pairs after the message become attributes.
	slog.Info("server starting", "port", 8080)

	// A TextHandler writes key=value lines, easy to read in a terminal.
	text := slog.New(slog.NewTextHandler(os.Stdout, nil))
	text.Info("user signed in", "user_id", 42, "elapsed", 150*time.Millisecond)
	text.Debug("hidden: the default level is Info")

	// A JSONHandler writes one JSON object per line, easy for log tools to parse.
	logger := newLogger(os.Stdout, slog.LevelDebug)
	logger.Debug("cache miss", "key", "user:42")

	// Typed attributes catch mistakes that loose key-value pairs let through.
	logger.Warn("slow query", slog.Duration("took", 2*time.Second), slog.String("table", "orders"))

	// With returns a logger that adds the same attributes to every message.
	reqLogger := logger.With("request_id", "req-7", "method", "GET")
	reqLogger.Info("handling request")
	reqLogger.Error("request failed", "err", errors.New("db timeout"))

	// A group nests attributes under one key.
	logger.Info("config loaded", slog.Group("db", "host", "localhost", "pool", 10))

	// LogValue runs here: the output shows id and email, not the password.
	logger.Info("user created", "user", User{ID: 1, Email: "ana@example.com", Password: "secret"})

	// SetDefault routes slog.Info and the old log package through your handler.
	slog.SetDefault(logger)
	slog.Info("default logger is JSON now")
}
