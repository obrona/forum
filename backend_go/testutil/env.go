package testutil

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

// LoadEnv loads backend_go/.env.test for tests in the api and db packages.
func LoadEnv(t *testing.T) {
	t.Helper()
	env, err := godotenv.Read("../.env.test")
	if err != nil {
		t.Fatal(err)
	}
	if env["DATABASE_URL"] == "" {
		t.Fatal("DATABASE_URL is required in .env.test")
	}
	for key, value := range env {
		t.Setenv(key, value)
	}

	cfg, err := pgx.ParseConfig(env["DATABASE_URL"])
	if err != nil || !strings.HasSuffix(cfg.Database, "_test") {
		t.Fatal("DATABASE_URL in .env.test must select a database ending in _test")
	}
}
