package ui

import (
	"os"

	"github.com/charmbracelet/x/term"
)

// IsTerminal reports whether f is an interactive terminal. Character devices
// that are not terminals, such as /dev/null, report false.
func IsTerminal(f *os.File) bool {
	return term.IsTerminal(f.Fd())
}
