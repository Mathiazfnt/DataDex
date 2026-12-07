package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")

	content := `# Fichier de test

		DATADEX_TEST_ID=123456
		DATADEX_TEST_EXISTING=nouvelle_valeur
		DATADEX_TEST_VALUE=abc=def
	`

	t.Setenv("DATADEX_TEST_EXISTING", "ancienne_valeur")
	t.Setenv("DATADEX_TEST_ID", "")
	t.Setenv("DATADEX_TEST_VALUE", "")

	err := os.Unsetenv("DATADEX_TEST_ID")
	if err != nil {
		t.Fatal(err)
	}

	err = os.Unsetenv("DATADEX_TEST_VALUE")
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path, []byte(content), 0600)
	if err != nil {
		t.Fatalf("impossible de créer le fichier de test : %v", err)
	}

	err = LoadEnv(path)
	if err != nil {
		t.Fatalf("LoadEnv a retourné une erreur inattendue : %v", err)
	}

	var id string = os.Getenv("DATADEX_TEST_ID")
	if id != "123456" {
		t.Errorf("identifiant attendu : 123456, obtenu : %s", id)
	}

	var existing string = os.Getenv("DATADEX_TEST_EXISTING")
	if existing != "ancienne_valeur" {
		t.Errorf("la variable existante a été écrasée : %s", existing)
	}

	var value string = os.Getenv("DATADEX_TEST_VALUE")
	if value != "abc=def" {
		t.Errorf("valeur attendue : abc=def, obtenue : %s", value)
	}
}

func TestLoadEnvInvalidLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")

	err := os.WriteFile(path, []byte("INVALID_LINE"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = LoadEnv(path)
	if err == nil {
		t.Error("une erreur était attendue pour une ligne invalide")
	}
}

func TestLoadEnvEmptyKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")

	err := os.WriteFile(path, []byte("=value"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = LoadEnv(path)
	if err == nil {
		t.Error("une erreur était attendue pour une clé vide")
	}
}

func TestLoadEnvMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inexistant.env")

	err := LoadEnv(path)
	if err == nil {
		t.Error("une erreur était attendue pour un fichier inexistant")
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	path := filepath.Join(dir, ".env")

	err := os.WriteFile(path, []byte("# Fichier de test"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	type testCase struct {
		name          string
		clientID      string
		clientSecret  string
		port          string
		expectedPort  string
		expectedError bool
	}

	tests := []testCase{
		{
			name:          "default_port",
			clientID:      "test_id",
			clientSecret:  "test_secret",
			port:          "",
			expectedPort:  "6069",
			expectedError: false,
		},
		{
			name:          "custom_port",
			clientID:      "test_id",
			clientSecret:  "test_secret",
			port:          "8080",
			expectedPort:  "8080",
			expectedError: false,
		},
		{
			name:          "missing_id",
			clientID:      "",
			clientSecret:  "test_secret",
			port:          "6069",
			expectedError: true,
		},
		{
			name:          "missing_secret",
			clientID:      "test_id",
			clientSecret:  "",
			port:          "6069",
			expectedError: true,
		},
		{
			name:          "empty_credentials",
			clientID:      "",
			clientSecret:  "",
			port:          "6069",
			expectedError: true,
		},
		{
			name:          "whitespace_id",
			clientID:      "   ",
			clientSecret:  "test_secret",
			port:          "6069",
			expectedError: true,
		},
		{
			name:          "whitespace_secret",
			clientID:      "test_id",
			clientSecret:  "   ",
			port:          "6069",
			expectedError: true,
		},
		{
			name:          "negative_port",
			clientID:      "test_id",
			clientSecret:  "test_secret",
			port:          "-1",
			expectedError: true,
		},
		{
			name:          "invalid_port",
			clientID:      "test_id",
			clientSecret:  "test_secret",
			port:          "abc",
			expectedError: true,
		},
		{
			name:          "zero_port",
			clientID:      "test_id",
			clientSecret:  "test_secret",
			port:          "0",
			expectedError: true,
		},
		{
			name:          "port_overflow",
			clientID:      "test_id",
			clientSecret:  "test_secret",
			port:          "65536",
			expectedError: true,
		},
		{
			name:          "minimum_port",
			clientID:      "test_id",
			clientSecret:  "test_secret",
			port:          "1",
			expectedPort:  "1",
			expectedError: false,
		},
		{
			name:          "maximum_port",
			clientID:      "test_id",
			clientSecret:  "test_secret",
			port:          "65535",
			expectedPort:  "65535",
			expectedError: false,
		},
		{
			name:          "port_with_spaces",
			clientID:      "test_id",
			clientSecret:  "test_secret",
			port:          " 6069 ",
			expectedPort:  "6069",
			expectedError: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("BATTLENET_CLIENT_ID", test.clientID)
			t.Setenv("BATTLENET_CLIENT_SECRET", test.clientSecret)
			t.Setenv("PORT", test.port)

			cfg, err := LoadConfig()

			if test.expectedError {
				if err == nil {
					t.Error("une erreur était attendue")
				}

				if cfg != (Config{}) {
					t.Error("la configuration retournée devrait être vide")
				}

				return
			}

			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}

			if cfg.Port != test.expectedPort {
				t.Errorf(
					"port attendu : %s, obtenu : %s",
					test.expectedPort,
					cfg.Port,
				)
			}

			if cfg.ClientID != test.clientID {
				t.Error("ClientID incorrect")
			}

			if cfg.ClientSecret != test.clientSecret {
				t.Error("ClientSecret incorrect")
			}

			if cfg.CacheTTL != 30*time.Minute {
				t.Error("CacheTTL incorrect")
			}

			if cfg.BaseURL != "https://eu.api.blizzard.com" {
				t.Error("BaseURL incorrecte")
			}

			if cfg.TokenURL != "https://oauth.battle.net/token" {
				t.Error("TokenURL incorrecte")
			}

			if cfg.Namespace != "static-eu" {
				t.Error("Namespace incorrect")
			}

			if cfg.Locale != "fr_FR" {
				t.Error("Locale incorrecte")
			}
		})
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	t.Chdir(t.TempDir())

	cfg, err := LoadConfig()

	if err == nil {
		t.Error("une erreur était attendue pour un fichier .env inexistant")
	}

	if cfg != (Config{}) {
		t.Error("la configuration retournée devrait être vide")
	}
}
