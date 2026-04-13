package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port             string
	RootPath         string
	MaxUploadBytes   int64
	AllowHiddenFiles bool
	AuthEnabled      bool
	AuthUsername     string
	AuthPassword     string
	StaticDir        string
}

func Load() (Config, error) {
	rootPath := getEnv("ROOT_PATH", "/app/data")
	if rootPath == "" {
		return Config{}, fmt.Errorf("ROOT_PATH cannot be empty")
	}

	maxUpload, err := parseSizeToBytes(getEnv("MAX_UPLOAD_SIZE", "100MB"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid MAX_UPLOAD_SIZE: %w", err)
	}

	cfg := Config{
		Port:             getEnv("APP_PORT", getEnv("PORT", "8080")),
		RootPath:         rootPath,
		MaxUploadBytes:   maxUpload,
		AllowHiddenFiles: parseBool(getEnv("ALLOW_HIDDEN_FILES", "false")),
		AuthEnabled:      parseBool(getEnv("AUTH_ENABLED", "false")),
		AuthUsername:     getEnv("AUTH_USERNAME", ""),
		AuthPassword:     getEnv("AUTH_PASSWORD", ""),
		StaticDir:        getEnv("STATIC_DIR", "./web/dist"),
	}

	if cfg.AuthEnabled {
		if strings.TrimSpace(cfg.AuthUsername) == "" || strings.TrimSpace(cfg.AuthPassword) == "" {
			return Config{}, fmt.Errorf("AUTH_ENABLED=true requires AUTH_USERNAME and AUTH_PASSWORD")
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func parseBool(v string) bool {
	b, _ := strconv.ParseBool(strings.TrimSpace(v))
	return b
}

func parseSizeToBytes(input string) (int64, error) {
	v := strings.ToUpper(strings.TrimSpace(input))
	if v == "" {
		return 0, fmt.Errorf("size is empty")
	}

	multiplier := int64(1)
	// Match longest suffixes first so values like 100MB do not get treated as 100M + B.
	suffixes := []struct {
		suffix string
		mult   int64
	}{
		{suffix: "GIB", mult: 1024 * 1024 * 1024},
		{suffix: "MIB", mult: 1024 * 1024},
		{suffix: "KIB", mult: 1024},
		{suffix: "GB", mult: 1024 * 1024 * 1024},
		{suffix: "MB", mult: 1024 * 1024},
		{suffix: "KB", mult: 1024},
		{suffix: "G", mult: 1024 * 1024 * 1024},
		{suffix: "M", mult: 1024 * 1024},
		{suffix: "K", mult: 1024},
		{suffix: "B", mult: 1},
	}

	for _, candidate := range suffixes {
		if strings.HasSuffix(v, candidate.suffix) {
			multiplier = candidate.mult
			v = strings.TrimSpace(strings.TrimSuffix(v, candidate.suffix))
			break
		}
	}

	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, err
	}
	if n <= 0 {
		return 0, fmt.Errorf("size must be positive")
	}
	return n * multiplier, nil
}
