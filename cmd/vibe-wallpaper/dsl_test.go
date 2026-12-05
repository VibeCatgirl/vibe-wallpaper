package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWelcomeVibeCompiles(t *testing.T) {
	p := filepath.Join("..", "..", "docs", "examples", "welcome.vibe")
	cfg, err := loadVibeConfig(p)
	if err != nil {
		t.Fatalf("loadVibeConfig(welcome.vibe) failed: %v", err)
	}
	if _, ok := cfg.Patterns["welcome_main"]; !ok {
		t.Fatalf("missing pattern welcome_main")
	}
	if _, ok := cfg.Patterns["welcome_echo"]; !ok {
		t.Fatalf("missing pattern welcome_echo")
	}
}

func TestDefaultVibeConfigCompiles(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "default.vibe")
	if err := os.WriteFile(tmp, []byte(defaultVibeConfig), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadVibeConfig(tmp)
	if err != nil {
		t.Fatalf("defaultVibeConfig failed: %v", err)
	}
	if len(cfg.Patterns) < 2 {
		t.Fatalf("expected at least 2 patterns, got %d", len(cfg.Patterns))
	}
}
