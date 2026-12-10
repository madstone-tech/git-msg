package cmd_test

import (
	"context"
	"errors"
	"testing"

	"github.com/madstone-tech/git-msg/cmd"
	"github.com/madstone-tech/git-msg/internal/config"
	"github.com/madstone-tech/git-msg/internal/secret"
	"github.com/madstone-tech/git-msg/internal/ui"
)

func TestRunSetup_FirstRun(t *testing.T) {
	store := &config.FakeStore{LoadErr: config.ErrNoConfig}
	var gotDefaults ui.SetupResult
	err := cmd.RunSetup(context.Background(), cmd.SetupOptions{
		Config:  store,
		Secrets: secret.NewFakeSecretStore(),
		Wizard: func(d ui.SetupResult) (ui.SetupResult, error) {
			gotDefaults = d
			return ui.SetupResult{Provider: "ollama", Model: "llama3"}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotDefaults != (ui.SetupResult{}) {
		t.Errorf("first run must start without defaults, got %+v", gotDefaults)
	}
	if store.Saved == nil || store.Saved.Provider.Name != "ollama" {
		t.Errorf("config not saved: %+v", store.Saved)
	}
}

// US3 scenario 3: reconfiguration pre-fills current values and keeps the
// settings the wizard does not ask about.
func TestRunSetup_Reconfigure(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Provider.Name, cfg.Provider.Model = "anthropic", "claude-haiku-4-5"
	cfg.Ollama.Host = "http://ollama.lan:11434"
	cfg.Prompt.Default = "custom"
	store := &config.FakeStore{Cfg: cfg}
	secrets := secret.NewFakeSecretStore()
	secrets.Keys["anthropic"] = "old-key"

	var gotDefaults ui.SetupResult
	err := cmd.RunSetup(context.Background(), cmd.SetupOptions{
		Config:  store,
		Secrets: secrets,
		Wizard: func(d ui.SetupResult) (ui.SetupResult, error) {
			gotDefaults = d
			return ui.SetupResult{Provider: "anthropic", Model: "claude-sonnet-4-5"}, nil // empty key
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotDefaults.Provider != "anthropic" || gotDefaults.Model != "claude-haiku-4-5" {
		t.Errorf("wizard defaults = %+v", gotDefaults)
	}
	s := store.Saved
	if s == nil || s.Provider.Model != "claude-sonnet-4-5" || s.Ollama.Host != cfg.Ollama.Host || s.Prompt.Default != "custom" {
		t.Errorf("saved config = %+v", s)
	}
	if secrets.Keys["anthropic"] != "old-key" {
		t.Errorf("empty answer must keep the stored key, got %q", secrets.Keys["anthropic"])
	}
}

func TestRunSetup_Cancelled(t *testing.T) {
	cfg := config.DefaultConfig()
	store := &config.FakeStore{Cfg: cfg}
	err := cmd.RunSetup(context.Background(), cmd.SetupOptions{
		Config:  store,
		Secrets: secret.NewFakeSecretStore(),
		Wizard: func(ui.SetupResult) (ui.SetupResult, error) {
			return ui.SetupResult{}, ui.ErrWizardAborted
		},
	})
	if !errors.Is(err, cmd.ErrUserAborted) {
		t.Fatalf("want ErrUserAborted, got %v", err)
	}
	if store.Saved != nil {
		t.Errorf("cancelled setup must not save, saved %+v", store.Saved)
	}
}
