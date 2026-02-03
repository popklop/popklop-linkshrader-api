package config

import "os"

type Config struct {
	Sotrage string
	DbURL   string
	DBPort  string
}

func Load() *Config {
	return &Config{
		Sotrage: getEnv("STORAGE", "memory"),
		DbURL:   getEnv("POSTGRES_DSN", "postgres://postgres:pass@localhost:5432/ozon?sslmode=disable"),
		DBPort:  getEnv("PORT", "8080"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
