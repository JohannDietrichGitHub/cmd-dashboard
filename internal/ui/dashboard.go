package ui

import (
	widgets "github.com/JohannDietrichGitHub/cmd-dashboard/internal/widget"
	tea "github.com/charmbracelet/bubbletea"
)

type Dashboard struct {
	Loading        bool
	Message        string
	Weather        string
	GithubPrAmount int
}

func NewDashboard() Dashboard {
	daysWeather := widgets.GetWeather()
	githubPrAmount := widgets.GetPendingPullRequestAmount()

	return Dashboard{
		Loading:        false,
		Message:        "Prêt.",
		Weather:        daysWeather,
		GithubPrAmount: githubPrAmount,
	}
}

func (d Dashboard) Init() tea.Cmd {
	return nil
}
