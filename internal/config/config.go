package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Config contiene la configuración de ejecución de la aplicación.
type Config struct {
	Env          string
	Port         string
	LogLevel     string
	DBPath       string
	GeminiAPIKey string
	GeminiModel  string
}

// Load carga la configuración desde un archivo .env opcional y variables de entorno.
func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return Config{}, fmt.Errorf("error leyendo .env: %w", err)
	}

	cfg := Config{
		Env:          getEnvOrDefault("APP_ENV", "development"),
		Port:         getEnvOrDefault("APP_PORT", "8080"),
		LogLevel:     getEnvOrDefault("LOG_LEVEL", "info"),
		DBPath:       getEnvOrDefault("DB_PATH", "./data/astra.db"),
		GeminiAPIKey: strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		GeminiModel:  getEnvOrDefault("GEMINI_MODEL", "gemini-3-flash-preview"),
	}

	if cfg.Port == "" {
		return Config{}, fmt.Errorf("APP_PORT no puede estar vacío")
	}

	return cfg, nil
}

func getEnvOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv carga pares CLAVE=VALOR si el archivo existe; si no existe, no falla.
func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("no se pudo abrir %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k != "" && os.Getenv(k) == "" {
			if setErr := os.Setenv(k, v); setErr != nil {
				return fmt.Errorf("error asignando variable %s: %w", k, setErr)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error escaneando %s: %w", path, err)
	}
	return nil
}
