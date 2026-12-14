package config

import "strings"

type App struct {
	Name    string
	Env     string
	Port    string
	BaseURL string
}

func LoadAppConfig() App {
	port := getEnv("APP_PORT", "8080")
	baseURL := strings.TrimRight(strings.TrimSpace(getEnv("APP_BASE_URL", "http://localhost:"+port)), "/")
	return App{
		Name:    getEnv("APP_NAME", "backend-lingualoop"),
		Env:     getEnv("APP_ENV", "development"),
		Port:    port,
		BaseURL: baseURL,
	}
}
