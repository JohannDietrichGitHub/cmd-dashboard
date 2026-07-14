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
	GithubPRs      []widgets.PullRequest
}

func NewDashboard(GithubToken string) Dashboard {
	daysWeather := widgets.GetWeather()
	githubPrAmount := widgets.GetPendingPullRequestAmount(GithubToken)
	prDetails := widgets.GetPendingPullRequestDetails(GithubToken)

	return Dashboard{
		Loading:        false,
		Message:        "Prêt.",
		Weather:        daysWeather,
		GithubPrAmount: githubPrAmount,
		GithubPRs:      prDetails,
	}
}

func (d Dashboard) Init() tea.Cmd {
	return nil
}
