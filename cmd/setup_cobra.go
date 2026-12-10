package cmd

import (
	"github.com/madstone-tech/git-msg/internal/config"
	"github.com/madstone-tech/git-msg/internal/secret"
	"github.com/spf13/cobra"
)

// NewSetupCmd returns the cobra command for setup. Cobra wiring only.
func NewSetupCmd(cfgStore config.Store, secrets secret.SecretStore) *cobra.Command {
	return &cobra.Command{
		Use:   "setup",
		Short: "Configure git-msg provider, model, and credentials",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return RunSetup(cmd.Context(), SetupOptions{Config: cfgStore, Secrets: secrets})
		},
	}
}
