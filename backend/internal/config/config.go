package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port                 string
	Env                  string
	DatabaseURL          string
	DatabaseDriver       string
	RedisURL             string
	JWTSecret            string
	JWTAccessTTLMin      int
	RefreshTTLDays       int
	SumopodBaseURL       string
	SumopodAPIKey        string
	SumopodWebhookSecret string
	SumopodWebhookToken  string
	OpenAIBaseURL        string
	OpenAIAPIKey         string
	AdminEmail           string
	AdminPassword        string
	CORSOrigins          string
	DockerHost           string
	FrontendURL          string
}

func getenv(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func Load() *Config {
	ttl, _ := strconv.Atoi(getenv("JWT_ACCESS_TTL_MIN", "15"))
	if ttl <= 0 {
		ttl = 15
	}
	rt, _ := strconv.Atoi(getenv("REFRESH_TTL_DAYS", "30"))
	if rt <= 0 {
		rt = 30
	}
	return &Config{
		Port:                 getenv("PORT", "8080"),
		Env:                  getenv("APP_ENV", "development"),
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		DatabaseDriver:       getenv("DATABASE_DRIVER", ""),
		RedisURL:             os.Getenv("REDIS_URL"),
		JWTSecret:            getenv("JWT_SECRET", "dev-only-change-me-in-production-nexora-secret"),
		JWTAccessTTLMin:      ttl,
		RefreshTTLDays:       rt,
		SumopodBaseURL:       getenv("SUMOPOD_BASE_URL", "https://api-pay-sandbox.sumopod.com/api/v1"),
		SumopodAPIKey:        os.Getenv("SUMOPOD_API_KEY"),
		SumopodWebhookSecret: os.Getenv("SUMOPOD_WEBHOOK_SECRET"),
		SumopodWebhookToken:  os.Getenv("SUMOPOD_WEBHOOK_TOKEN"),
		OpenAIBaseURL:        getenv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		OpenAIAPIKey:         os.Getenv("OPENAI_API_KEY"),
		AdminEmail:           getenv("ADMIN_EMAIL", "admin@nexora.local"),
		AdminPassword:        getenv("ADMIN_PASSWORD", "Admin123!"),
		CORSOrigins:          getenv("CORS_ORIGINS", "*"),
		DockerHost:           getenv("DOCKER_HOST", ""),
		FrontendURL:          getenv("FRONTEND_URL", "http://localhost:5173"),
	}
}

func (c *Config) IsProd() bool { return c.Env == "production" }
func (c *Config) UsePostgres() bool {
	if c.DatabaseDriver == "postgres" {
		return true
	}
	if c.DatabaseDriver == "sqlite" {
		return false
	}
	return c.DatabaseURL != ""
}
func (c *Config) UseSumopod() bool { return c.SumopodAPIKey != "" }
func (c *Config) UseOpenAI() bool  { return c.OpenAIAPIKey != "" }
