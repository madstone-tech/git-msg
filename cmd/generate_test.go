package cmd_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/madstone-tech/git-msg/cmd"
	"github.com/madstone-tech/git-msg/internal/config"
	"github.com/madstone-tech/git-msg/internal/git"
	"github.com/madstone-tech/git-msg/internal/llm"
	"github.com/madstone-tech/git-msg/internal/prompt"
	"github.com/madstone-tech/git-msg/internal/ui"
)

func defaultOpts() cmd.GenerateOptions {
	cfg := config.DefaultConfig()
	return cmd.GenerateOptions{
		Git: &git.FakeClient{
			DiffOut:   "diff --git a/foo.go",
			BranchOut: "main",
			LogOut:    "abc123 prev commit",
		},
		LLM:     &llm.FakeProvider{Response: "feat: add feature"},
		Config:  &config.FakeStore{Cfg: cfg},
		Secrets: nil,
		Templates: func() *prompt.FakeTemplateStore {
			s := prompt.NewFakeTemplateStore()
			s.Templates["conventional"] = prompt.Template{
				Name:   "conventional",
				System: "sys {{ diff }}",
				User:   "user {{ branch }}",
			}
			return s
		}(),
		Cfg: &cfg,
	}
}

func TestRun_DryRun(t *testing.T) {
	opts := defaultOpts()
	opts.DryRun = true
	// capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	err := cmd.Run(context.Background(), opts)
	w.Close()
	os.Stdout = old
	buf := make([]byte, 1024)
	n, _ := r.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	out := string(buf[:n])
	if out == "" {
		t.Error("expected output from dry-run")
	}
}

func TestRun_NoStagedChanges(t *testing.T) {
	opts := defaultOpts()
	opts.Git = &git.FakeClient{DiffErr: git.ErrNoStagedChanges}
	err := cmd.Run(context.Background(), opts)
	if err == nil {
		t.Fatal("expected error for no staged changes")
	}
}

func TestRun_HookMode_SkipsNonGenerate(t *testing.T) {
	opts := defaultOpts()
	opts.HookMode = true
	opts.HookSource = "merge" // ShouldGenerate returns false
	err := cmd.Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("expected nil for non-generate source, got %v", err)
	}
}

// Scenario 4: edit inline — user edits message and it's used for commit
func TestRun_ReviewEditInline(t *testing.T) {
	opts := defaultOpts()
	opts.ReviewFunc = func(msg string) (ui.ReviewResult, error) {
		return ui.ReviewResult{Action: ui.ActionEditInline, Message: "edited: " + msg}, nil
	}
	err := cmd.Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// FakeClient.CommittedMsg should contain the edited message
	fc := opts.Git.(*git.FakeClient)
	if fc.CommittedMsg != "edited: feat: add feature" {
		t.Errorf("unexpected committed message: %q", fc.CommittedMsg)
	}
}

// Scenario 5: open editor — result of editor is committed
func TestRun_ReviewOpenEditor(t *testing.T) {
	opts := defaultOpts()
	opts.ReviewFunc = func(msg string) (ui.ReviewResult, error) {
		return ui.ReviewResult{Action: ui.ActionOpenEditor, Message: "editor-message"}, nil
	}
	err := cmd.Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fc := opts.Git.(*git.FakeClient)
	if fc.CommittedMsg != "editor-message" {
		t.Errorf("unexpected committed message: %q", fc.CommittedMsg)
	}
}

// Scenario 6: abort — no commit, exit 0
func TestRun_ReviewAbort(t *testing.T) {
	opts := defaultOpts()
	opts.ReviewFunc = func(msg string) (ui.ReviewResult, error) {
		return ui.ReviewResult{Action: ui.ActionAbort}, nil
	}
	err := cmd.Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("abort should return nil, got: %v", err)
	}
	fc := opts.Git.(*git.FakeClient)
	if fc.CommittedMsg != "" {
		t.Errorf("expected no commit on abort, got: %q", fc.CommittedMsg)
	}
}

// Scenario 7: hook-mode — confirmed message written to hook file, not committed
func TestRun_HookMode_WritesFile(t *testing.T) {
	f, _ := os.CreateTemp("", "hook-msg-*")
	f.Close()
	defer os.Remove(f.Name())

	opts := defaultOpts()
	opts.HookMode = true
	opts.HookSource = "" // SourceNormal — generation proceeds
	opts.HookMsgFile = f.Name()
	opts.ReviewFunc = func(msg string) (ui.ReviewResult, error) {
		return ui.ReviewResult{Action: ui.ActionConfirm, Message: msg}, nil
	}
	err := cmd.Run(context.Background(), opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	data, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "feat: add feature" {
		t.Errorf("unexpected hook file content: %q", string(data))
	}
	// Also verify git.Commit was NOT called
	fc := opts.Git.(*git.FakeClient)
	if fc.CommittedMsg != "" {
		t.Errorf("expected no git commit in hook mode, got: %q", fc.CommittedMsg)
	}
}

// captureStdout returns everything fn writes to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	fn()
	w.Close()
	return <-done
}

func abortedReview(string) (ui.ReviewResult, error) {
	return ui.ReviewResult{}, fmt.Errorf("%w: input ended", ui.ErrAborted)
}

// FR-001: review EOF in hook mode is an abort: exit-130 error, no hook file.
func TestRun_ReviewAborted_HookMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "COMMIT_EDITMSG")
	opts := defaultOpts()
	opts.HookMode = true
	opts.HookMsgFile = path
	opts.ReviewFunc = abortedReview

	var err error
	out := captureStdout(t, func() { err = cmd.Run(context.Background(), opts) })
	if !errors.Is(err, cmd.ErrUserAborted) {
		t.Fatalf("want ErrUserAborted, got %v", err)
	}
	if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("hook message file must not exist after abort, stat err: %v", statErr)
	}
	if out != "" {
		t.Errorf("hook mode must print nothing on abort, got %q", out)
	}
}

// FR-001: review EOF in normal mode prints the message, never commits.
func TestRun_ReviewAborted_NormalMode(t *testing.T) {
	opts := defaultOpts()
	opts.ReviewFunc = abortedReview

	var err error
	out := captureStdout(t, func() { err = cmd.Run(context.Background(), opts) })
	if !errors.Is(err, cmd.ErrUserAborted) {
		t.Fatalf("want ErrUserAborted, got %v", err)
	}
	if !strings.Contains(err.Error(), "nothing committed") {
		t.Errorf("abort error must say nothing was committed, got %q", err)
	}
	if !strings.Contains(out, "feat: add feature") {
		t.Errorf("generated message must be printed, got %q", out)
	}
	if fc := opts.Git.(*git.FakeClient); fc.CommittedMsg != "" {
		t.Errorf("no commit expected, got %q", fc.CommittedMsg)
	}
}

// FR-004/FR-005: failures return a non-abort error with a remediation line.
func TestRun_ErrorPaths(t *testing.T) {
	cases := map[string]func(*cmd.GenerateOptions){
		"provider fails": func(o *cmd.GenerateOptions) {
			o.LLM = &llm.FakeProvider{Err: errors.New("connection refused")}
		},
		"template missing": func(o *cmd.GenerateOptions) { o.Templates = prompt.NewFakeTemplateStore() },
		"nothing staged": func(o *cmd.GenerateOptions) {
			o.Git = &git.FakeClient{DiffErr: git.ErrNoStagedChanges}
		},
		"config missing": func(o *cmd.GenerateOptions) {
			o.Cfg = nil
			o.Config = &config.FakeStore{LoadErr: config.ErrNoConfig}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			opts := defaultOpts()
			opts.DryRun = true
			mutate(&opts)
			err := cmd.Run(context.Background(), opts)
			if err == nil {
				t.Fatal("expected an error")
			}
			if errors.Is(err, cmd.ErrUserAborted) {
				t.Errorf("failure must not be reported as an abort: %v", err)
			}
			if !strings.Contains(err.Error(), "→") {
				t.Errorf("error must carry a remediation line, got %q", err)
			}
		})
	}
}

// FR-006: the missing-config remediation names the setup command.
func TestRun_MissingConfig_NamesSetup(t *testing.T) {
	opts := defaultOpts()
	opts.Cfg = nil
	opts.Config = &config.FakeStore{LoadErr: config.ErrNoConfig}
	err := cmd.Run(context.Background(), opts)
	if err == nil || !strings.Contains(err.Error(), "git-msg setup") {
		t.Fatalf("want remediation naming git-msg setup, got %v", err)
	}
}
