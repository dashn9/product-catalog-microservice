package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Load reads .env from the working directory and populates unset env vars.
// Silently ignored if .env is absent (e.g. in production where real env vars are set).
//
// NOTE: A typed config struct (e.g. Config{Project, Instance, Database, Port})
// with validation would be the proper approach, but is omitted here to keep things simple.
func Load() {
	_ = godotenv.Load()
}

func EnvOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func EnvIntOr(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
