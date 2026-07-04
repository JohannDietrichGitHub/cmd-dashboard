package ui

import tea "github.com/charmbracelet/bubbletea"

// Dashboard remplace le "model" générique. 
// Le D majuscule permet de l'exporter hors du package 'ui'.
type Dashboard struct {
	Loading bool
	Message string
}

// NewDashboard est la convention Go pour un "constructeur"
func NewDashboard() Dashboard {
	return Dashboard{
		Loading: true,
		Message: "Démarrage des widgets...",
	}
}

// Init est la première méthode de l'interface Bubbletea
func (d Dashboard) Init() tea.Cmd {
	return nil
}