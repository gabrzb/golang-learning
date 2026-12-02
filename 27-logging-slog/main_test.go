package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestUserLogValueHidesPassword(t *testing.T) {
	var buf bytes.Buffer
	newLogger(&buf, slog.LevelInfo).Info("user created",
		"user", User{ID: 1, Email: "ana@example.com", Password: "secret"})

	if strings.Contains(buf.String(), "secret") {
		t.Fatalf("password leaked: %s", buf.String())
	}

	var entry struct {
		Msg  string `json:"msg"`
		User struct {
			ID    int    `json:"id"`
			Email string `json:"email"`
		} `json:"user"`
	}
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("log line is not JSON: %v", err)
	}
	if entry.User.ID != 1 || entry.User.Email != "ana@example.com" {
		t.Errorf("user = %+v", entry.User)
	}
}

func TestLevelFiltersMessages(t *testing.T) {
	var buf bytes.Buffer
	logger := newLogger(&buf, slog.LevelWarn)
	logger.Info("dropped")
	logger.Warn("kept")

	if out := buf.String(); strings.Contains(out, "dropped") || !strings.Contains(out, "kept") {
		t.Errorf("output = %s", out)
	}
}
