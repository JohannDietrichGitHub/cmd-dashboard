package ui

func (d Dashboard) View() string {
	s := "📊\n\n"

	if d.Loading {
		s += d.Message + "\n"
	}

	return s
}