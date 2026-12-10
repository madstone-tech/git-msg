package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/madstone-tech/git-msg/internal/config"
	"github.com/madstone-tech/git-msg/internal/secret"
	"github.com/madstone-tech/git-msg/internal/ui"
)

// Version is set at build time via -ldflags "-X main.Version=vX.Y.Z".
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
	BuiltBy = "unknown"
)

// contextKey is an unexported type for context keys in this package.
type contextKey int

const (
	configKey  contextKey = iota
	secretsKey contextKey = iota
)

// WithConfig stores a loaded Config in the context.
func WithConfig(ctx context.Context, cfg config.Config) context.Context {
	return context.WithValue(ctx, configKey, cfg)
}

// ConfigFromContext retrieves the Config stored by WithConfig.
func ConfigFromContext(ctx context.Context) (config.Config, bool) {
	cfg, ok := ctx.Value(configKey).(config.Config)
	return cfg, ok
}

// WithSecrets stores a SecretStore in the context.
func WithSecrets(ctx context.Context, s secret.SecretStore) context.Context {
	return context.WithValue(ctx, secretsKey, s)
}

// SecretsFromContext retrieves the SecretStore stored by WithSecrets.
func SecretsFromContext(ctx context.Context) (secret.SecretStore, bool) {
	s, ok := ctx.Value(secretsKey).(secret.SecretStore)
	return s, ok
}

// ErrUserAborted marks a run that the user stopped. main maps it to exit
// status 130 so that scripts can tell an abort from a failure (exit 1).
var ErrUserAborted = errors.New("aborted")

// WizardFunc collects setup values. defaults pre-fill the wizard; the zero
// value means first run.
type WizardFunc func(defaults ui.SetupResult) (ui.SetupResult, error)

// EnsureConfig loads config, running the first-run wizard if none exists.
// A nil wizard means ui.RunSetupWizard.
func EnsureConfig(ctx context.Context, cfgStore config.Store, secrets secret.SecretStore, wizard WizardFunc) (config.Config, error) {
	cfg, err := cfgStore.Load()
	if err == nil {
		return cfg, nil
	}
	if !errors.Is(err, config.ErrNoConfig) {
		return config.Config{}, err
	}
	return runWizard(cfgStore, secrets, wizard, config.DefaultConfig(), ui.SetupResult{})
}

// runWizard collects values via the wizard, then stores the credential and
// saves base with the chosen provider and model. The ui layer has no side
// effects, so a cancelled wizard persists nothing.
func runWizard(cfgStore config.Store, secrets secret.SecretStore, wizard WizardFunc, base config.Config, defaults ui.SetupResult) (config.Config, error) {
	if wizard == nil {
		wizard = ui.RunSetupWizard
	}
	result, err := wizard(defaults)
	if errors.Is(err, ui.ErrWizardAborted) {
		return config.Config{}, fmt.Errorf("%w — setup cancelled, run git-msg setup to configure", ErrUserAborted)
	}
	if err != nil {
		return config.Config{}, err
	}

	if result.APIKey != "" {
		if err := secrets.Set(result.Provider, result.APIKey); err != nil {
			return config.Config{}, fmt.Errorf("storing API key: %w", err)
		}
	}
	base.Provider.Name = result.Provider
	base.Provider.Model = result.Model
	if err := cfgStore.Save(base); err != nil {
		return config.Config{}, fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("\n  Config saved. Provider: %s  Model: %s\n\n", result.Provider, result.Model)
	return base, nil
}
