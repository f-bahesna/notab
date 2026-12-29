// Command notab shows your assigned pull requests in the terminal.
package main

import (
	"fmt"
	"os"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
)

var itoa = strconv.Itoa

func main() {
	if _, err := tea.NewProgram(newModel(ghRun, defaultCache()), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "notab:", err)
		os.Exit(1)
	}
}
