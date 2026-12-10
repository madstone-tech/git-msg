package ui

import (
	"io"
	"os"
	"testing"
	"time"
)

func TestIsTerminal_NonTerminals(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	devNull, err := os.Open(os.DevNull) // a character device, not a terminal
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()

	for name, f := range map[string]*os.File{"pipe": w, "/dev/null": devNull} {
		if IsTerminal(f) {
			t.Errorf("%s reported as a terminal", name)
		}
	}
	// The terminal case needs a real PTY: verified manually (quickstart step 6).
}

// FR-008: the spinner writes nothing when stderr is not a terminal.
func TestSpinner_SilentWithoutTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	stop := Spinner("Generating...")
	time.Sleep(200 * time.Millisecond) // two frame intervals
	stop()
	os.Stderr = old
	w.Close()

	out, _ := io.ReadAll(r)
	if len(out) != 0 {
		t.Errorf("spinner wrote %d bytes to a pipe: %q", len(out), out)
	}
}
