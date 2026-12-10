package ui

import (
	"cmp"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"unicode/utf8"

	"charm.land/huh/v2"
)

// DefaultModelFor returns the canonical default model for a given provider.
func DefaultModelFor(provider string) string {
	switch provider {
	case "anthropic":
		return "claude-haiku-4-5"
	case "openai":
		return "gpt-4o-mini"
	case "gemini":
		return "gemini-1.5-flash"
	case "ollama":
		return "llama3"
	default:
		return ""
	}
}

// ListOllamaModels queries the local Ollama daemon and returns available model
// names. Returns nil if Ollama is not running or produces no output.
func ListOllamaModels() []string {
	out, err := exec.Command("ollama", "list").Output()
	if err != nil {
		return nil
	}
	var models []string
	for i, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if i == 0 {
			// Skip header row ("NAME  ID  SIZE  MODIFIED")
			continue
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// First field is the model name (e.g. "llama3:latest")
		name := strings.Fields(line)[0]
		models = append(models, name)
	}
	return models
}

// ErrWizardAborted is returned when the user cancels the setup wizard.
var ErrWizardAborted = errors.New("setup cancelled")

// SetupResult carries the values collected by the wizard.
// The caller is responsible for persisting config and storing credentials.
type SetupResult struct {
	Provider string
	Model    string
	// APIKey is empty when Provider == "ollama".
	APIKey string
}

// RunSetupWizard runs the setup TUI wizard and returns the collected values.
// defaults pre-fill the provider and model; the zero value means first run.
// It performs no I/O against config files or the keychain — that is the
// caller's responsibility.
// Returns ErrWizardAborted if the user quits without completing setup.
func RunSetupWizard(defaults SetupResult) (SetupResult, error) {
	title := "git-msg — first-run setup"
	if defaults.Provider != "" {
		title = "git-msg — setup"
	}
	fmt.Println()
	fmt.Println("  " + title)
	fmt.Println("  " + strings.Repeat("─", utf8.RuneCountInString(title)))
	fmt.Println()

	provider, err := pickProvider(defaults.Provider)
	if err != nil {
		return SetupResult{}, wizardErr(err)
	}

	current := ""
	if provider == defaults.Provider {
		current = defaults.Model
	}
	model, err := pickModel(provider, current)
	if err != nil {
		return SetupResult{}, wizardErr(err)
	}

	var apiKey string
	if provider != "ollama" {
		apiKey, err = pickAPIKey(provider, defaults.Provider != "")
		if err != nil {
			return SetupResult{}, wizardErr(err)
		}
	}

	return SetupResult{Provider: provider, Model: model, APIKey: apiKey}, nil
}

func wizardErr(err error) error {
	if errors.Is(err, ErrAborted) {
		return ErrWizardAborted
	}
	return err
}

func pickProvider(current string) (string, error) {
	provider := current
	err := runForm(huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select LLM provider").
				Options(
					huh.NewOption("Anthropic (Claude)", "anthropic"),
					huh.NewOption("OpenAI (GPT)", "openai"),
					huh.NewOption("Google Gemini", "gemini"),
					huh.NewOption("Ollama (local)", "ollama"),
				).
				Value(&provider),
		),
	))
	return provider, err
}

// pickModel asks for the model; current, if set, pre-fills the answer.
func pickModel(provider, current string) (string, error) {
	if provider == "ollama" {
		return pickOllamaModel(current)
	}
	model := cmp.Or(current, DefaultModelFor(provider))
	err := runForm(huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title(fmt.Sprintf("Model name (%s)", provider)).
				Description(fmt.Sprintf("Default: %s", DefaultModelFor(provider))).
				Value(&model),
		),
	))
	return model, err
}

// pickAPIKey asks for the key. On reconfiguration an empty answer keeps the
// stored key, because the caller only stores non-empty keys.
func pickAPIKey(provider string, reconfigure bool) (string, error) {
	description := "Stored in system keychain — never written to disk"
	if reconfigure {
		description = "Stored in system keychain — leave empty to keep the stored key"
	}
	var apiKey string
	err := runForm(huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title(fmt.Sprintf("%s API key", provider)).
				Description(description).
				EchoMode(huh.EchoModePassword).
				Value(&apiKey),
		),
	))
	return apiKey, err
}

func pickOllamaModel(current string) (string, error) {
	models := ListOllamaModels()

	if len(models) == 0 {
		model := cmp.Or(current, DefaultModelFor("ollama"))
		err := runForm(huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Ollama model name").
					Description("Could not reach Ollama — enter a model name manually").
					Value(&model),
			),
		))
		return model, err
	}

	opts := make([]huh.Option[string], len(models))
	for i, m := range models {
		opts[i] = huh.NewOption(m, m)
	}
	model := models[0]
	if slices.Contains(models, current) {
		model = current
	}
	err := runForm(huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select Ollama model").
				Description(fmt.Sprintf("%d model(s) found via `ollama list`", len(models))).
				Options(opts...).
				Value(&model),
		),
	))
	return model, err
}
