package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	Env                string
	DatabaseURL        string
	RedisURL           string
	MaxHtmlSizeMB      int
	MaxZipSizeMB       int
	MaxRenderTimeSec   int
	MaxConcurrentJobs  int
	BrowserPoolSize    int
	StorageType        string
	StorageLocalDir    string
	StorageS3Bucket    string
	StorageS3Endpoint       string
	StorageS3PublicEndpoint string
	StorageS3AccessKey      string
	StorageS3SecretKey      string
	StorageS3UseSSL         bool
	AdminSecretKey          string
	RapidAPIProxySecret     string
}

func LoadConfig() *Config {
	_ = godotenv.Load() // optional: .env might not exist in docker/prod

	return &Config{
		Port:                    getEnv("PORT", "8080"),
		Env:                     getEnv("ENV", "development"),
		DatabaseURL:             getEnv("DATABASE_URL", ""),
		RedisURL:                getEnv("REDIS_URL", "localhost:6379"),
		MaxHtmlSizeMB:           getEnvAsInt("MAX_HTML_SIZE_MB", 5),
		MaxZipSizeMB:            getEnvAsInt("MAX_ZIP_SIZE_MB", 50),
		MaxRenderTimeSec:        getEnvAsInt("MAX_RENDER_TIME_SEC", 15),
		MaxConcurrentJobs:       getEnvAsInt("MAX_CONCURRENT_JOBS", 8),
		BrowserPoolSize:         getEnvAsInt("BROWSER_POOL_SIZE", 4),
		StorageType:             getEnv("STORAGE_TYPE", "local"),
		StorageLocalDir:         getEnv("STORAGE_LOCAL_DIR", "./storage"),
		StorageS3Bucket:         getEnv("STORAGE_S3_BUCKET", "document-pdfs"),
		StorageS3Endpoint:       getEnv("STORAGE_S3_ENDPOINT", "localhost:9000"),
		StorageS3PublicEndpoint: getEnv("STORAGE_S3_PUBLIC_ENDPOINT", ""),
		StorageS3AccessKey:      getEnv("STORAGE_S3_ACCESS_KEY", ""),
		StorageS3SecretKey:      getEnv("STORAGE_S3_SECRET_KEY", ""),
		StorageS3UseSSL:     getEnvAsBool("STORAGE_S3_USE_SSL", false),
		AdminSecretKey:      getEnv("ADMIN_SECRET_KEY", "admin-secret-789"),
		RapidAPIProxySecret: getEnv("RAPIDAPI_PROXY_SECRET", ""),
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultVal
}

func getEnvAsBool(key string, defaultVal bool) bool {
	valStr := getEnv(key, "")
	if val, err := strconv.ParseBool(valStr); err == nil {
		return val
	}
	return defaultVal
}
