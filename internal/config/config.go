package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName            string
	Env                string
	HTTPAddr           string
	DatabaseDriver     string
	DatabaseHost       string
	DatabasePort       int
	DatabaseUser       string
	DatabasePassword   string
	DatabaseName       string
	DatabaseSSLMode    string
	DatabaseTimeZone   string
	DatabaseDSN        string
	OpenBrowserEnabled bool
	ChromePath         string
	ChromeUserDataDir  string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		AppName:            getEnv("APP_NAME", "google-profile-open"),
		Env:                getEnv("APP_ENV", "local"),
		HTTPAddr:           getEnv("HTTP_ADDR", ":8080"),
		DatabaseDriver:     getEnv("DB_DRIVER", "postgres"),
		DatabaseHost:       getEnv("DB_HOST", "localhost"),
		DatabasePort:       getEnvAsInt("DB_PORT", 5432),
		DatabaseUser:       getEnv("DB_USER", "postgres"),
		DatabasePassword:   getEnv("DB_PASSWORD", "postgres"),
		DatabaseName:       getEnv("DB_NAME", "google_profile_open"),
		DatabaseSSLMode:    getEnv("DB_SSLMODE", "disable"),
		DatabaseTimeZone:   getEnv("DB_TIMEZONE", "UTC"),
		DatabaseDSN:        getEnv("DB_DSN", ""),
		OpenBrowserEnabled: getEnvAsBool("OPEN_BROWSER_ENABLED", false),
		ChromePath:         getEnv("CHROME_PATH", "C:/Program Files/Google/Chrome/Application/chrome.exe"),
		ChromeUserDataDir:  getEnv("CHROME_USER_DATA_DIR", ""),
	}
	return cfg, nil
}

func (c *Config) BuildDSN() string {
	if c.DatabaseDSN != "" {
		return c.DatabaseDSN
	}
	if c.DatabaseDriver == "mysql" {
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=Local", c.DatabaseUser, c.DatabasePassword, c.DatabaseHost, c.DatabasePort, c.DatabaseName)
	}
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s", c.DatabaseHost, c.DatabasePort, c.DatabaseUser, c.DatabasePassword, c.DatabaseName, c.DatabaseSSLMode, c.DatabaseTimeZone)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

func getEnvAsBool(key string, fallback bool) bool {
	if value, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return fallback
}
