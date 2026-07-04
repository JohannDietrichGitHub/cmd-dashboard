package ui

func (d Dashboard) View() string {
	s := ""
	s += "🌤️ Météo : " + d.Weather + "\n\n"

	if d.Loading {
		s += d.Message + "\n"
	}

	return s
}
