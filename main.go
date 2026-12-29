// Command notab shows your assigned pull requests of the current repository.
package main

import (
	"fmt"
	"os"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
)

var itoa = strconv.Itoa

func main() {
	repo, err := currentRepo(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "notab:", err)
		os.Exit(1)
	}
	if _, err = tea.NewProgram(newModel(ghRun, defaultCache(), repo), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "notab:", err)
		os.Exit(1)
	}
}
