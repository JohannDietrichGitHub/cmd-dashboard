package widgets

import (
	"io"
	"net/http"
)

func GetWeather() string {
	resp, err := http.Get("https://wttr.in/Strasbourg?format=3")

	if err != nil {
		return "Erreur météo: Hors ligne"
	}
	// 'defer' indique à Go de fermer la connexion à la toute fin de la fonction
	defer resp.Body.Close()

	// On lit la réponse
	body, _ := io.ReadAll(resp.Body)

	// On convertit les données brutes en texte
	return string(body)
}
