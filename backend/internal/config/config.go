// Package config loads runtime configuration from environment variables, with
// an optional best-effort .env file for local development. It has no external
// dependencies so the binary stays easy to build offline.
package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all runtime settings for the backend.
type Config struct {
	HTTPAddr string

	DBHost        string
	DBPort        int
	DBUser        string
	DBPassword    string
	DBName        string
	DBSSLMode     string
	DBMaintenance string // maintenance DB used to CREATE the app DB if missing

	AutoMigrate bool
	CORSOrigin  string
}

// Load reads configuration from the environment. If a .env file exists in the
// working directory its values are applied first (without overriding variables
// already present in the real environment).
func Load() (Config, error) {
	loadDotEnv(".env")

	port, err := strconv.Atoi(getenv("LMS_DB_PORT", "5433"))
	if err != nil {
		return Config{}, fmt.Errorf("LMS_DB_PORT must be an integer: %w", err)
	}

	cfg := Config{
		HTTPAddr:      getenv("LMS_HTTP_ADDR", "127.0.0.1:8080"),
		DBHost:        getenv("LMS_DB_HOST", "127.0.0.1"),
		DBPort:        port,
		DBUser:        getenv("LMS_DB_USER", "postgres"),
		DBPassword:    getenv("LMS_DB_PASSWORD", ""),
		DBName:        getenv("LMS_DB_NAME", "labdb"),
		DBSSLMode:     getenv("LMS_DB_SSLMODE", "disable"),
		DBMaintenance: getenv("LMS_DB_MAINTENANCE", "postgres"),
		AutoMigrate:   getenv("LMS_AUTO_MIGRATE", "true") == "true",
		CORSOrigin:    getenv("LMS_CORS_ORIGIN", "*"),
	}
	return cfg, nil
}

// DSN returns a libpq keyword/value connection string for the application DB.
func (c Config) DSN() string { return c.dsnFor(c.DBName) }

// MaintenanceDSN returns a connection string to the maintenance DB, used to
// create the application database when it does not yet exist.
func (c Config) MaintenanceDSN() string { return c.dsnFor(c.DBMaintenance) }

func (c Config) dsnFor(db string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "host=%s port=%d user=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, db, c.DBSSLMode)
	if c.DBPassword != "" {
		fmt.Fprintf(&b, " password=%s", c.DBPassword)
	}
	return b.String()
}

func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// loadDotEnv parses a simple KEY=VALUE file and sets any variables that are not
// already present in the environment. Lines starting with # and blank lines are
// ignored. Missing files are not an error.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}
