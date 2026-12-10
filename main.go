package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/madstone-tech/git-msg/cmd"
)

// exitAborted is the conventional status for a user interrupt (128 + SIGINT).
const exitAborted = 130

func main() {
	err := cmd.Execute()
	if err == nil {
		return
	}
	if errors.Is(err, cmd.ErrUserAborted) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(exitAborted)
	}
	fmt.Fprintln(os.Stderr, "Error:", err)
	os.Exit(1)
}
