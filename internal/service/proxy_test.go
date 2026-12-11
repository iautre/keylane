package service

import (
	"reflect"
	"testing"
)

func newTestService(pools map[string]Pool) *Service {
	return &Service{pools: pools}
}

func TestPoolLookup(t *testing.T) {
	s := newTestService(map[string]Pool{
		"DeepSeek-V4.1-Flash": {PublicModel: "DeepSeek-V4.1-Flash", Strategy: "fastest"},
	})

	if p, ok := s.pool("DeepSeek-V4.1-Flash"); !ok || p.Strategy != "fastest" {
		t.Fatalf("exact lookup failed: %+v ok=%v", p, ok)
	}
	// Clients often normalize model names to lower case before sending them.
	if p, ok := s.pool("deepseek-v4.1-flash"); !ok || p.PublicModel != "DeepSeek-V4.1-Flash" {
		t.Fatalf("case-insensitive lookup failed: %+v ok=%v", p, ok)
	}
	if _, ok := s.pool("gpt-4o-mini"); ok {
		t.Fatal("unknown model must not resolve to a pool")
	}
}

func TestAvailableModelsIsSorted(t *testing.T) {
	s := newTestService(map[string]Pool{
		"b-model": {PublicModel: "b-model"},
		"a-model": {PublicModel: "a-model"},
		"c-model": {PublicModel: "c-model"},
	})
	got := s.availableModels()
	want := []string{"a-model", "b-model", "c-model"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("availableModels = %v, want %v", got, want)
	}
}

func TestChatURL(t *testing.T) {
	cases := map[string]string{
		"https://api.example.com/v1":                  "https://api.example.com/v1/chat/completions",
		"https://api.example.com/v1/":                 "https://api.example.com/v1/chat/completions",
		"https://api.example.com/v1/chat/completions": "https://api.example.com/v1/chat/completions",
	}
	for in, want := range cases {
		if got := chatURL(in); got != want {
			t.Errorf("chatURL(%q) = %q, want %q", in, got, want)
		}
	}
}
