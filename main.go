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
	bot, err := reviewerFor(configPath(), repo)
	if err != nil {
		fmt.Fprintln(os.Stderr, "notab:", err)
		os.Exit(1)
	}
	m := newModel(ghRun, defaultCache(), repo)
	m.reviewer = bot
	if _, err = tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "notab:", err)
		os.Exit(1)
	}
}
