package cmd

import (
	"context"
	"errors"

	"github.com/madstone-tech/git-msg/internal/config"
	"github.com/madstone-tech/git-msg/internal/secret"
	"github.com/madstone-tech/git-msg/internal/ui"
)

// SetupOptions holds inputs for the setup command.
type SetupOptions struct {
	Config  config.Store
	Secrets secret.SecretStore
	Wizard  WizardFunc // nil = ui.RunSetupWizard
}

// RunSetup runs the setup wizard. With an existing config the wizard starts
// from the current provider and model, and all other settings are kept.
// A cancelled wizard returns an ErrUserAborted error and persists nothing.
func RunSetup(ctx context.Context, opts SetupOptions) error {
	cfg, err := opts.Config.Load()
	var defaults ui.SetupResult
	switch {
	case err == nil:
		defaults = ui.SetupResult{Provider: cfg.Provider.Name, Model: cfg.Provider.Model}
	case errors.Is(err, config.ErrNoConfig):
		cfg = config.DefaultConfig()
	default:
		return err
	}
	_, err = runWizard(opts.Config, opts.Secrets, opts.Wizard, cfg, defaults)
	return err
}
