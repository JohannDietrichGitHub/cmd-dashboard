package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// Style pour le titre principal
var styleTitre = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#FAFAFA")). // Texte blanc
	Background(lipgloss.Color("#7D56F4")). // Fond violet
	Padding(0, 2).                         // Espaces sur les côtés
	MarginBottom(1).                       // Un saut de ligne en dessous
	Bold(true)

// Style pour nos widgets (boîtes avec bordures)
var styleWidget = lipgloss.NewStyle().
	BorderStyle(lipgloss.RoundedBorder()).       // Bordures arrondies
	BorderForeground(lipgloss.Color("#383838")). // Couleur de la bordure (gris foncé)
	Padding(1, 2).                               // Marge interne (1 en haut/bas, 2 sur les côtés)
	Width(80)                                    // Largeur fixe pour que tout soit aligné

func (d Dashboard) View() string {
	if d.Loading {
		return "⏳ " + d.Message + "..."
	}

	texteMeteo := fmt.Sprintf("🌤️  Météo Actuelle\n\n%s", d.Weather)
	boiteMeteo := styleWidget.Render(texteMeteo)

	// On initialise le texte avec le titre et le nombre
	texteGithub := fmt.Sprintf("🐙 GitHub Stats\n\nPull Requests ouvertes : %d\n\n", d.GithubPrAmount)

	if len(d.GithubPRs) > 0 {
		texteGithub += "Détails des PR :\n\n" // Double retour à la ligne pour aérer

		for _, pr := range d.GithubPRs {
			texteGithub += fmt.Sprintf("📌 %s\n", pr.Title)
			texteGithub += fmt.Sprintf("   [%s -> %s]\n", pr.HeadRefName, pr.BaseRefName)
			texteGithub += fmt.Sprintf("   %s\n\n", pr.Url)
		}
	} else {
		texteGithub += "Aucune PR en attente ! 🎉\n"
	}

	// On applique le style UNE SEULE FOIS sur tout le texte assemblé
	boiteGithub := styleWidget.Render(texteGithub)

	titre := styleTitre.Render("DASHBOARD CLI")
	widgetsAlignes := lipgloss.JoinHorizontal(lipgloss.Top, boiteMeteo, boiteGithub)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		titre,
		widgetsAlignes,
		"\nAppuie sur 'q' pour quitter.",
	)
}
