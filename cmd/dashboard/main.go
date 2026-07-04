package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/JohannDietrichGitHub/cmd-dashboard/internal/ui"
	tea "github.com/charmbracelet/bubbletea"
)

type Config struct {
	GithubToken string `json:"github_token"`
}

func main() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		fmt.Println("Erreur: Impossible de trouver le dossier de configuration.")
		os.Exit(1)
	}

	appDir := filepath.Join(configDir, "my-dashboard")
	os.MkdirAll(appDir, 0700)

	configPath := filepath.Join(appDir, "config.json")
	var cfg Config

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fmt.Println("C'est votre premier lancement !")
		fmt.Print("Veuillez entrer votre Token GitHub (PAT) : ")

		reader := bufio.NewReader(os.Stdin)
		token, _ := reader.ReadString('\n')
		token = strings.TrimSpace(token)

		cfg = Config{GithubToken: token}

		data, _ := json.MarshalIndent(cfg, "", "  ")

		os.WriteFile(configPath, data, 0600)
		fmt.Println("Configuration sauvegardée avec succès dans", configPath)

	} else {
		data, err := os.ReadFile(configPath)
		if err != nil {
			fmt.Println("Erreur lors de la lecture de la configuration :", err)
			os.Exit(1)
		}

		json.Unmarshal(data, &cfg)
	}

	app := ui.NewDashboard(cfg.GithubToken)

	p := tea.NewProgram(app)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Erreur fatale : %v", err)
		os.Exit(1)
	}
}
