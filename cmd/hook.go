package cmd

import (
	"context"
	"fmt"

	"github.com/madstone-tech/git-msg/internal/hook"
)

// HookOptions holds inputs for hook install/uninstall commands.
type HookOptions struct {
	Global  bool
	Manager hook.Manager
}

// InstallHook installs the prepare-commit-msg hook.
func InstallHook(ctx context.Context, opts HookOptions) error {
	if err := opts.Manager.Install(opts.Global); err != nil {
		return fmt.Errorf("hook install failed\n  → %w", err)
	}
	scope := "local"
	if opts.Global {
		scope = "global"
	}
	fmt.Printf("Hook installed (%s).\n", scope)
	return nil
}

// UninstallHook removes the prepare-commit-msg hook. A missing hook is not
// an error: the requested end state already holds.
func UninstallHook(ctx context.Context, opts HookOptions) error {
	installed, err := opts.Manager.IsInstalled(opts.Global)
	if err != nil {
		return fmt.Errorf("hook uninstall failed\n  → %w", err)
	}
	if !installed {
		fmt.Println("Hook not installed.")
		return nil
	}
	if err := opts.Manager.Uninstall(opts.Global); err != nil {
		return fmt.Errorf("hook uninstall failed\n  → %w", err)
	}
	fmt.Println("Hook uninstalled.")
	return nil
}
