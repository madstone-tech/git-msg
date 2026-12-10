package ui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"

	"charm.land/huh/v2"
)

// ErrAborted is returned when the user stops a form before giving a valid
// answer: no terminal on stdin, end of input, or an interrupt.
var ErrAborted = errors.New("aborted")

// Seams for tests: where forms read answers, and whether stdin is a terminal.
var (
	formInput       io.Reader = os.Stdin
	stdinIsTerminal           = func() bool { return IsTerminal(os.Stdin) }
)

// inputReader records end of input so that a form which falls back to a
// default answer at EOF is not mistaken for a real answer.
type inputReader struct {
	r   io.Reader
	eof bool
}

func (in *inputReader) Read(p []byte) (int, error) {
	n, err := in.r.Read(p)
	if errors.Is(err, io.EOF) {
		in.eof = true
	}
	return n, err
}

// Fd lets huh read passwords from the terminal behind the reader.
func (in *inputReader) Fd() uintptr {
	if f, ok := in.r.(*os.File); ok {
		return f.Fd()
	}
	return ^uintptr(0) // not a file: password reads fail instead of hanging
}

// runForm runs f and returns ErrAborted for every way the user can stop it.
func runForm(f *huh.Form) (err error) {
	if !stdinIsTerminal() {
		return fmt.Errorf("%w: no interactive terminal", ErrAborted)
	}
	in := &inputReader{r: formInput}
	// huh switches to line prompts for TERM=dumb (huh form.go:129). Only that
	// mode reads from a plain reader; the full-screen mode needs the raw file.
	if os.Getenv("TERM") == "dumb" {
		f = f.WithInput(in)
	}
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		// huh v2.0.3 Select indexes options[-1] when input ends after an
		// invalid answer (field_select.go:770). Any other panic is a real bug.
		if _, ok := r.(runtime.Error); !ok || !in.eof {
			panic(r)
		}
		err = fmt.Errorf("%w: input ended", ErrAborted)
	}()

	err = f.Run()
	switch {
	case errors.Is(err, huh.ErrUserAborted):
		return fmt.Errorf("%w: interrupted", ErrAborted)
	case errors.Is(err, io.EOF), err == nil && in.eof:
		return fmt.Errorf("%w: input ended", ErrAborted)
	}
	return err
}
