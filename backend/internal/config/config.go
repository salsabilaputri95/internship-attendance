package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort             string
	AppEnv              string
	DBHost              string
	DBPort              string
	DBUser              string
	DBPassword          string
	DBName              string
	DBSSLMode           string
	JWTSecret           string
	StorageDriver       string
	LocalStoragePath    string
	AppBaseURL          string
	AllowedOrigins      []string
	TrustProxy          bool
	CookieSecure        bool
	LateCutoffHour      int
	LateCutoffMinute    int
	SuperAdminEmail     string
	SuperAdminPassword  string
	SuperAdminForceSync bool
}

func LoadConfig() *Config {
	// Load .env if present
	if err := godotenv.Load(); err != nil {
		log.Println("[Config] No .env file found or error reading, using system env variables")
	}

	cfg := &Config{
		AppPort:             getEnv("APP_PORT", "8080"),
		AppEnv:              getEnv("APP_ENV", "development"),
		DBHost:              getEnv("DB_HOST", "localhost"),
		DBPort:              getEnv("DB_PORT", "5432"),
		DBUser:              getEnv("DB_USER", "postgres"),
		DBPassword:          getEnv("DB_PASSWORD", "postgres"),
		DBName:              getEnv("DB_NAME", "bps_attendance"),
		DBSSLMode:           getEnv("DB_SSLMODE", "disable"),
		JWTSecret:           getEnv("JWT_SECRET", "super-secret-jwt-key-bps-jeneponto-2026"),
		StorageDriver:       getEnv("STORAGE_DRIVER", "local"),
		LocalStoragePath:    getEnv("LOCAL_STORAGE_PATH", "./uploads"),
		AppBaseURL:          getEnv("APP_BASE_URL", "http://localhost:8080"),
		AllowedOrigins:      getEnvList("ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://127.0.0.1:3000"}),
		TrustProxy:          getEnvBool("TRUST_PROXY", false),
		LateCutoffHour:      getEnvInt("LATE_CUTOFF_HOUR", 7),
		LateCutoffMinute:    getEnvInt("LATE_CUTOFF_MINUTE", 30),
		SuperAdminEmail:     getEnv("SUPERADMIN_EMAIL", ""),
		SuperAdminPassword:  getEnv("SUPERADMIN_PASSWORD", ""),
		SuperAdminForceSync: getEnvBool("SUPERADMIN_FORCE_SYNC", false),
	}

	cfg.CookieSecure = getEnvBool("COOKIE_SECURE", strings.HasPrefix(strings.ToLower(cfg.AppBaseURL), "https://"))

	if strings.EqualFold(cfg.AppEnv, "production") &&
		(cfg.JWTSecret == "" || cfg.JWTSecret == "super-secret-jwt-key-bps-jeneponto-2026") {
		log.Fatal("[Config] FATAL: JWT_SECRET must be set to a strong unique value in production")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}

func getEnvList(key string, fallback []string) []string {
	raw, exists := os.LookupEnv(key)
	if !exists || strings.TrimSpace(raw) == "" {
		return fallback
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

func getEnvBool(key string, fallback bool) bool {
	raw, exists := os.LookupEnv(key)
	if !exists || strings.TrimSpace(raw) == "" {
		return fallback
	}
	val, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return val
}

func getEnvInt(key string, fallback int) int {
	raw, exists := os.LookupEnv(key)
	if !exists || strings.TrimSpace(raw) == "" {
		return fallback
	}
	val, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return val
}
