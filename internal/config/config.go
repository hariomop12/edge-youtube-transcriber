package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port            string
	Environment     string
	R2Endpoint      string
	R2AccessKey     string
	R2SecretKey     string
	R2BucketName    string
	WorkerAPIURL    string
	WorkerAPIToken  string
	D1DatabaseID    string
	CFFanoutAccount string
	MaxFileSize     int64
	RequestTimeout  int
}

func Load() *Config {
	port := getEnv("PORT", "8080")
	env := getEnv("ENVIRONMENT", "development")

	maxFileSize, _ := strconv.ParseInt(getEnv("MAX_FILE_SIZE_MB", "25"), 10, 64)
	requestTimeout, _ := strconv.Atoi(getEnv("REQUEST_TIMEOUT_SEC", "30"))

	return &Config{
		Port:            port,
		Environment:     env,
		R2Endpoint:      getEnv("R2_ENDPOINT", ""),
		R2AccessKey:     getEnv("R2_ACCESS_KEY_ID", ""),
		R2SecretKey:     getEnv("R2_SECRET_ACCESS_KEY", ""),
		R2BucketName:    getEnv("R2_BUCKET_NAME", "transcripts"),
		WorkerAPIURL:    getEnv("WORKER_API_URL", "http://localhost:8787"),
		WorkerAPIToken:  getEnv("WORKER_API_TOKEN", ""),
		D1DatabaseID:    getEnv("D1_DATABASE_ID", ""),
		CFFanoutAccount: getEnv("CF_ACCOUNT_ID", ""),
		MaxFileSize:     maxFileSize * 1024 * 1024,
		RequestTimeout:  requestTimeout,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
