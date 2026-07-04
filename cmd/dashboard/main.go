package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/JohannDietrichGitHub/cmd-dashboard/internal/ui"
)

func main() {
	// On utilise la fonction de construction de notre package ui
	app := ui.NewDashboard()

	// On lance Bubbletea
	p := tea.NewProgram(app)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Erreur fatale : %v", err)
		os.Exit(1)
	}
}