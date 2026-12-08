package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ClientID     string
	ClientSecret string
	BaseURL      string
	TokenURL     string
	Namespace    string
	Locale       string
	Port         string
	CacheTTL     time.Duration
}

func LoadEnv(path string) error {
	file, err := os.Open(path)

	if err != nil {
		return err
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lineNumber int = 0

	for scanner.Scan() {
		lineNumber++
		var line string = scanner.Text()
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		var parts []string = strings.SplitN(line, "=", 2)

		if len(parts) != 2 {
			return fmt.Errorf("Ligne invalide à la ligne %d", lineNumber)
		}

		var key string = strings.TrimSpace(parts[0])
		var value string = strings.TrimSpace(parts[1])

		if key == "" {
			return fmt.Errorf("Clé invalide à la ligne %d", lineNumber)
		}

		_, exists := os.LookupEnv(key)

		if !exists {
			err = os.Setenv(key, value)

			if err != nil {
				return err
			}
		}
	}

	err = scanner.Err()

	if err != nil {
		return err
	}

	return nil
}

func LoadConfig() (Config, error) {
	var err error = LoadEnv(".env")

	if err != nil {
		return Config{}, fmt.Errorf("Impossible de charger le fichier .env : %w", err)
	}

	var clientID string = os.Getenv("BATTLENET_CLIENT_ID")
	var clientSecret string = os.Getenv("BATTLENET_CLIENT_SECRET")
	var port string = os.Getenv("PORT")

	if strings.TrimSpace(clientID) == "" {
		return Config{}, fmt.Errorf("BATTLENET_CLIENT_ID est manquant dans le .env")
	}

	if strings.TrimSpace(clientSecret) == "" {
		return Config{}, fmt.Errorf("BATTLENET_CLIENT_SECRET est manquant dans le .env")
	}

	port = strings.TrimSpace(port)

	if port == "" {
		port = "6069"
	}

	var portNumber int
	portNumber, err = strconv.Atoi(port)

	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("Le port doit être un entier compris entre 1 et 65535")
	}

	cfg := Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		BaseURL:      "https://eu.api.blizzard.com",
		TokenURL:     "https://oauth.battle.net/token",
		Namespace:    "static-eu",
		Locale:       "fr_FR",
		Port:         port,
		CacheTTL:     30 * time.Minute,
	}

	return cfg, nil
}
