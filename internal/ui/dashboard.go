package ui

import (
	widgets "github.com/JohannDietrichGitHub/cmd-dashboard/internal/widget"
	tea "github.com/charmbracelet/bubbletea"
)

type Dashboard struct {
	Loading bool
	Message string
	Weather string
}

func NewDashboard() Dashboard {
	daysWeather := widgets.GetWeather()

	return Dashboard{
		Loading: false,
		Message: "Prêt.",
		Weather: daysWeather,
	}
}

func (d Dashboard) Init() tea.Cmd {
	return nil
}
