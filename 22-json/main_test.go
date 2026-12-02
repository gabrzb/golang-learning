package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestUserJSONTags(t *testing.T) {
	data, err := json.Marshal(User{ID: 1, Name: "Ana", Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if strings.Contains(s, "secret") || strings.Contains(s, "Password") {
		t.Errorf("password leaked: %s", s)
	}
	if strings.Contains(s, "email") {
		t.Errorf("empty email not omitted: %s", s)
	}
}

func TestUserRoundTrip(t *testing.T) {
	in := User{ID: 7, Name: "Bia", Email: "b@example.com", Tags: []string{"x"},
		CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)}

	data, _ := json.Marshal(in)
	var out User
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out.ID != in.ID || out.Name != in.Name || out.Email != in.Email ||
		!out.CreatedAt.Equal(in.CreatedAt) || len(out.Tags) != 1 {
		t.Errorf("round trip = %+v; want %+v", out, in)
	}
}
