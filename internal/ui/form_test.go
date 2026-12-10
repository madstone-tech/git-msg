package ui

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// useInput makes forms read answers from input in huh's line mode
// (TERM=dumb), with stdin reported as a terminal unless tty is false.
func useInput(t *testing.T, input string, tty bool) {
	t.Helper()
	t.Setenv("TERM", "dumb")
	oldIn, oldTTY, oldOut := formInput, stdinIsTerminal, os.Stdout
	devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	formInput = strings.NewReader(input)
	stdinIsTerminal = func() bool { return tty }
	os.Stdout = devNull // huh prints line-mode prompts to stdout
	t.Cleanup(func() {
		formInput, stdinIsTerminal, os.Stdout = oldIn, oldTTY, oldOut
		devNull.Close()
	})
}

func TestReview_Aborts(t *testing.T) {
	cases := []struct {
		name  string
		input string
		tty   bool
	}{
		{"stdin is not a terminal", "1\n", false},
		{"input ends before an answer", "", true},
		// Reproduces the huh v2.0.3 index-out-of-range panic.
		{"input ends after an invalid answer", "\x1b[B\x1b[B\n", true},
		{"inline edit input ends", "2\n", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			useInput(t, c.input, c.tty)
			res, err := Review("feat: add feature")
			if !errors.Is(err, ErrAborted) {
				t.Fatalf("want ErrAborted, got result %+v, err %v", res, err)
			}
		})
	}
}

func TestReview_Answers(t *testing.T) {
	cases := []struct {
		input string
		want  ReviewAction
	}{
		{"1\n", ActionConfirm},
		{"4\n", ActionAbort},
	}
	for _, c := range cases {
		useInput(t, c.input, true)
		res, err := Review("feat: add feature")
		if err != nil {
			t.Fatalf("input %q: %v", c.input, err)
		}
		if res.Action != c.want {
			t.Errorf("input %q: action %v, want %v", c.input, res.Action, c.want)
		}
		if c.want == ActionConfirm && res.Message != "feat: add feature" {
			t.Errorf("confirmed message %q", res.Message)
		}
	}
}

// FR-003: end of input inside the wizard cancels it instead of accepting
// defaults (QA showed EOF saved provider "anthropic" with no key).
func TestRunSetupWizard_EOFCancels(t *testing.T) {
	for name, tty := range map[string]bool{"no terminal": false, "terminal, EOF": true} {
		t.Run(name, func(t *testing.T) {
			useInput(t, "", tty)
			res, err := RunSetupWizard(SetupResult{})
			if !errors.Is(err, ErrWizardAborted) {
				t.Fatalf("want ErrWizardAborted, got result %+v, err %v", res, err)
			}
		})
	}
}
