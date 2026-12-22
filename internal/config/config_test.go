package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsRiskRulesAndCorrelationWindow(t *testing.T) {
	t.Setenv("HIVE_CORRELATION_WINDOW_MINUTES", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	content := []byte("risk:\n  authentication_failure: 7\n  exploit_attempt: 61\ncorrelation_window_minutes: 15\n")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Risk.AuthenticationFailure != 7 || cfg.Risk.ExploitAttempt != 61 {
		t.Fatalf("custom risk weights not loaded: %+v", cfg.Risk)
	}
	if cfg.Risk.Scan != Default().Risk.Scan {
		t.Fatalf("unspecified risk weight should keep default: %+v", cfg.Risk)
	}
	if cfg.CorrelationWindowMinutes != 15 {
		t.Fatalf("expected 15-minute window, got %d", cfg.CorrelationWindowMinutes)
	}
}

func TestLoadRejectsInvalidCorrelationWindow(t *testing.T) {
	t.Setenv("HIVE_CORRELATION_WINDOW_MINUTES", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("correlation_window_minutes: 1441\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected invalid correlation window to be rejected")
	}
}
