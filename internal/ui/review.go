package ui

import (
	"fmt"
	"os"
	"strings"

	"charm.land/huh/v2"
)

// ReviewAction represents the user's choice in the review UI.
type ReviewAction int

const (
	ActionConfirm ReviewAction = iota
	ActionEditInline
	ActionOpenEditor
	ActionAbort
)

// ReviewResult holds the outcome of the review UI.
type ReviewResult struct {
	Action  ReviewAction
	Message string
}

// Review presents the commit message review TUI and returns the user's decision.
// It returns ErrAborted when the user stops the review without choosing,
// for example at end of input or when stdin is not a terminal.
func Review(message string) (ReviewResult, error) {
	var action string
	err := runForm(huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Generated commit message:").
				Description(message).
				Options(
					huh.NewOption("Use as-is", "confirm"),
					huh.NewOption("Edit inline", "edit"),
					huh.NewOption("Open $EDITOR", "editor"),
					huh.NewOption("Abort", "abort"),
				).
				Value(&action),
		),
	))
	if err != nil {
		return ReviewResult{}, err
	}

	switch action {
	case "confirm":
		return ReviewResult{Action: ActionConfirm, Message: message}, nil

	case "edit":
		edited, err := editInline(message)
		if err != nil {
			return ReviewResult{}, err
		}
		return ReviewResult{Action: ActionEditInline, Message: edited}, nil

	case "editor":
		result, err := OpenInEditor(message)
		if err == nil {
			return ReviewResult{Action: ActionOpenEditor, Message: result}, nil
		}
		fmt.Fprintln(os.Stderr, "Warning: $EDITOR not set or failed, falling back to inline edit")
		edited, err := editInline(message)
		if err != nil {
			return ReviewResult{}, err
		}
		return ReviewResult{Action: ActionEditInline, Message: edited}, nil
	}
	return ReviewResult{Action: ActionAbort}, nil
}

// editInline lets the user edit message in a text field.
func editInline(message string) (string, error) {
	edited := message
	err := runForm(huh.NewForm(
		huh.NewGroup(
			huh.NewText().Title("Edit commit message").Value(&edited),
		),
	))
	return strings.TrimSpace(edited), err
}
