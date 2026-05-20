// Package main provides the entry point for the git-dash application.
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/jarmocluyse/git-dash/config"
	"github.com/jarmocluyse/git-dash/manager"
	"github.com/jarmocluyse/git-dash/ui"
)

// main initializes and runs the git-dash application.
func main() {
	config := config.New()
	manager := manager.New(config)
	go manager.Init()
	ui := ui.NewModel(manager)
	p := tea.NewProgram(ui)
	_, err := p.Run()
	if err != nil {
		fmt.Printf("there's been an error: %v", err)
		os.Exit(1)
	}
}
