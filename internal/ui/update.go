package ui

import tea "github.com/charmbracelet/bubbletea"

// Le receiver est maintenant (d Dashboard)
func (d Dashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return d, tea.Quit
		}
	}
	return d, nil
}