package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// 1. DÉFINITION DES STYLES (Comme des classes CSS)
// On les déclare en dehors de la fonction pour que le code soit plus lisible.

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
	Width(40)                                    // Largeur fixe pour que tout soit aligné

func (d Dashboard) View() string {
	if d.Loading {
		return "⏳ " + d.Message + "..."
	}

	// 2. PRÉPARATION DU CONTENU DE CHAQUE BOÎTE

	// Contenu Météo
	texteMeteo := fmt.Sprintf("🌤️  Météo Actuelle\n\n%s", d.Weather)
	// On applique le styleWidget à notre texte météo
	boiteMeteo := styleWidget.Render(texteMeteo)

	// Contenu GitHub
	texteGithub := fmt.Sprintf("🐙 GitHub Stats\n\nPull Requests ouvertes : %d", d.GithubPrAmount)
	// On applique exactement le MÊME style à GitHub
	boiteGithub := styleWidget.Render(texteGithub)

	// 3. ASSEMBLAGE (Le Layout)

	// Le Titre tout en haut
	titre := styleTitre.Render("CLI DASHBOARD")

	// On colle nos deux boîtes horizontalement (Côte à côte)
	// lipgloss.Top indique qu'elles doivent s'aligner par le haut si l'une est plus grande
	widgetsAlignes := lipgloss.JoinHorizontal(lipgloss.Top, boiteMeteo, boiteGithub)

	// 4. RENDU FINAL
	// On assemble le titre, les widgets, et un petit footer verticalement
	return lipgloss.JoinVertical(
		lipgloss.Left, // On aligne tout à gauche
		titre,
		widgetsAlignes,
		"\nAppuie sur 'q' pour quitter.",
	)
}
