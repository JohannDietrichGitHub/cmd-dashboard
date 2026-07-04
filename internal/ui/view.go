package ui

import (
	"fmt"
)

func (d Dashboard) View() string {
	s := "Random stats : \n"
	s += "Météo : " + d.Weather + "\n"

	s += "Github Stats : \n"
	s += fmt.Sprintf("Nombre de PR ouvertes : %d\n\n", d.GithubPrAmount)

	if d.Loading {
		s += d.Message + "\n"
	}

	return s
}
