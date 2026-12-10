package cmd_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/madstone-tech/git-msg/cmd"
	"github.com/madstone-tech/git-msg/internal/config"
	"github.com/madstone-tech/git-msg/internal/secret"
	"github.com/madstone-tech/git-msg/internal/ui"
)

func TestEnsureConfig_ExistingConfig(t *testing.T) {
	cfg := config.DefaultConfig()
	store := &config.FakeStore{Cfg: cfg}
	secrets := secret.NewFakeSecretStore()
	wizard := func(ui.SetupResult) (ui.SetupResult, error) {
		t.Fatal("wizard must not run when config exists")
		return ui.SetupResult{}, nil
	}
	got, err := cmd.EnsureConfig(context.Background(), store, secrets, wizard)
	if err != nil {
		t.Fatal(err)
	}
	if got.Provider.Name != cfg.Provider.Name {
		t.Errorf("unexpected provider: %q", got.Provider.Name)
	}
}

func TestEnsureConfig_NoConfig_PersistsWizardResult(t *testing.T) {
	store := &config.FakeStore{LoadErr: config.ErrNoConfig}
	secrets := secret.NewFakeSecretStore()
	wizard := func(ui.SetupResult) (ui.SetupResult, error) {
		return ui.SetupResult{Provider: "openai", Model: "gpt-4o-mini", APIKey: "sk-test"}, nil
	}
	got, err := cmd.EnsureConfig(context.Background(), store, secrets, wizard)
	if err != nil {
		t.Fatal(err)
	}
	if got.Provider.Name != "openai" || store.Saved == nil || store.Saved.Provider.Model != "gpt-4o-mini" {
		t.Errorf("config not persisted: got %+v, saved %+v", got.Provider, store.Saved)
	}
	if secrets.Keys["openai"] != "sk-test" {
		t.Errorf("API key not stored: %v", secrets.Keys)
	}
}

// FR-003 + exit-code contract: a cancelled wizard persists nothing and
// reports an abort that names the setup command.
func TestEnsureConfig_WizardCancelled(t *testing.T) {
	store := &config.FakeStore{LoadErr: config.ErrNoConfig}
	secrets := secret.NewFakeSecretStore()
	wizard := func(ui.SetupResult) (ui.SetupResult, error) {
		return ui.SetupResult{}, ui.ErrWizardAborted
	}
	_, err := cmd.EnsureConfig(context.Background(), store, secrets, wizard)
	if !errors.Is(err, cmd.ErrUserAborted) {
		t.Fatalf("want ErrUserAborted, got %v", err)
	}
	if !strings.Contains(err.Error(), "run git-msg setup") {
		t.Errorf("abort message must name git-msg setup, got %q", err)
	}
	if store.Saved != nil || len(secrets.Keys) != 0 {
		t.Errorf("nothing may persist: saved %+v, keys %v", store.Saved, secrets.Keys)
	}
}

func TestEnsureConfig_OtherError(t *testing.T) {
	store := &config.FakeStore{LoadErr: errors.New("disk error")}
	secrets := secret.NewFakeSecretStore()
	_, err := cmd.EnsureConfig(context.Background(), store, secrets, nil)
	if err == nil {
		t.Fatal("expected error for non-ErrNoConfig load failure")
	}
}
