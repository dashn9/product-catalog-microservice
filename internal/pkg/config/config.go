package config

import (
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

// Load searches for a .env file starting from the working directory and walking
// up to the filesystem root, then loads the first one found.
// Silently ignored if no .env is found (e.g. in production where real env vars are set).
//
// Walking up is necessary because go test sets the working directory to the
// package under test, not the project root.
func Load() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for {
		if err := godotenv.Load(filepath.Join(dir, ".env")); err == nil {
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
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
