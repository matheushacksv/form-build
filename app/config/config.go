package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	DatabaseURL string
	GinMode     string
	JWTSecret   string
	JWTTTL      time.Duration
	// AllowSignup enables public POST /users. Off unless ALLOW_SIGNUP=true.
	AllowSignup bool

	MinioEndpoint string
	MinioUser     string
	MinioPassword string
	MinioBucket   string
	MinioUseSSL   bool

	// GoogleServiceAccount is the service account key as JSON or base64 of that JSON;
	// empty turns Google off. GoogleCompanies lists the company ids allowed to use it
	// (it can impersonate anyone in the Workspace); empty means nobody.
	GoogleServiceAccount string
	GoogleCompanies      []string

	// UploadOrphanTTL is how long an unused upload is kept before cleanup.
	UploadOrphanTTL time.Duration
	// UploadCleanupInterval is how often cleanup runs; 0 disables it.
	UploadCleanupInterval time.Duration
}

func Load() (*Config, error) {
	// Works when run from repo root or from app/; existing env vars win.
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	cfg := &Config{
		Port:        os.Getenv("PORT"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		GinMode:     os.Getenv("GIN_MODE"),
		AllowSignup: os.Getenv("ALLOW_SIGNUP") == "true",
		JWTSecret:   os.Getenv("JWT_SECRET"),

		MinioEndpoint: os.Getenv("MINIO_ENDPOINT"),
		MinioUser:     os.Getenv("MINIO_ROOT_USER"),
		MinioPassword: os.Getenv("MINIO_ROOT_PASSWORD"),
		MinioBucket:   os.Getenv("MINIO_BUCKET"),
		MinioUseSSL:   os.Getenv("MINIO_USE_SSL") == "true",

		GoogleServiceAccount: strings.TrimSpace(os.Getenv("GOOGLE_SERVICE_ACCOUNT")),
	}
	for _, id := range strings.Split(os.Getenv("GOOGLE_SERVICE_ACCOUNT_COMPANIES"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			cfg.GoogleCompanies = append(cfg.GoogleCompanies, id)
		}
	}

	if cfg.MinioEndpoint == "" || cfg.MinioUser == "" || cfg.MinioPassword == "" {
		return nil, errors.New("MINIO_ENDPOINT, MINIO_ROOT_USER and MINIO_ROOT_PASSWORD are required")
	}
	if cfg.MinioBucket == "" {
		cfg.MinioBucket = "form-uploads"
	}

	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	if len(cfg.JWTSecret) < 32 {
		return nil, errors.New("JWT_SECRET is required and must be at least 32 bytes")
	}

	// Sessions renew themselves while the app is in use (POST /auth/refresh), so the
	// TTL is how long someone may stay away before logging in again.
	cfg.JWTTTL = 30 * 24 * time.Hour
	if v := os.Getenv("JWT_TTL"); v != "" {
		ttl, err := time.ParseDuration(v)
		if err != nil || ttl <= 0 {
			return nil, errors.New("JWT_TTL must be a positive duration, e.g. 15m or 1h")
		}
		cfg.JWTTTL = ttl
	}

	var err error
	if cfg.UploadOrphanTTL, err = durationEnv("UPLOAD_ORPHAN_TTL", 24*time.Hour); err != nil {
		return nil, err
	}
	if cfg.UploadCleanupInterval, err = durationEnv("UPLOAD_CLEANUP_INTERVAL", time.Hour); err != nil {
		return nil, err
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	if cfg.GinMode == "" {
		cfg.GinMode = "debug"
	}

	return cfg, nil
}

// durationEnv reads a non-negative duration such as "30m" or "24h".
func durationEnv(name string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(name)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("%s must be a duration like 30m or 24h", name)
	}
	return d, nil
}
