package main


import (
    "log"
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseUrl string
}

func getEnv(key, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}

func mustGetEnv(key string) string {
    value := os.Getenv(key)
    if value == "" {
        log.Fatalf("variável de ambiente obrigatória não definida: %s", key)
    }
    return value
}

func loadConfig() Config {
	if err := godotenv.Load(); err != nil {
		log.Println("arquivo .env nao encontrado")
	}
	return Config{
		Port: getEnv("PORT", "8080"),
		DatabaseUrl: mustGetEnv("DATABASE_URL"),
	}
}
