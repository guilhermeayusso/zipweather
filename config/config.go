package config

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	UrlViaCep  string
	UrlWeather string
	WeatherKey string
	Port       string
}

func LoadConfig() Config {
	// 1) Se o usuário quiser forçar um path, use ENV_DOTENV
	if p := strings.TrimSpace(os.Getenv("ENV_DOTENV")); p != "" {
		loadDotEnvIfExists(p)
	} else {
		// 2) Tenta alguns locais comuns (funciona em go run, binário, docker)
		tryPaths := []string{
			".env", // cwd
			"./.env",
			"/app/.env", // docker (WORKDIR /app)
		}

		// 3) Também tenta subir diretórios a partir do cwd (útil no go run ./cmd/api)
		if wd, err := os.Getwd(); err == nil {
			tryPaths = append(tryPaths,
				filepath.Join(wd, ".env"),
				filepath.Join(wd, "..", ".env"),
				filepath.Join(wd, "..", "..", ".env"),
			)
		}

		for _, p := range unique(tryPaths) {
			if loadDotEnvIfExists(p) {
				break
			}
		}
	}

	return Config{
		UrlViaCep:  envString("URL_VIA_CEP", "https://viacep.com.br/ws/%s/json/"),
		UrlWeather: envString("URL_OPENWEATHERMAP", "https://api.openweathermap.org/data/2.5/weather?zip=%s,br&appid=%s&units=metric"),
		WeatherKey: envString("WEATHER_KEY", ""),
		Port:       envString("PORT", "8080"),
	}
}

func loadDotEnvIfExists(path string) bool {
	path = filepath.Clean(path)

	if _, err := os.Stat(path); err != nil {
		return false
	}

	// godotenv.Load NÃO sobrescreve env já existente (isso é o ideal em docker/cloud)
	if err := godotenv.Load(path); err != nil {
		log.Printf("config: could not load .env (%s): %v", path, err)
		return false
	}

	log.Printf("config: loaded .env from %s", path)
	return true
}

func envString(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func unique(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, v := range in {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}
