package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config содержит все настройки приложения, считанные из окружения.
type Config struct {
	App      AppConfig
	DB       DBConfig
	JWT      JWTConfig
	Google   GoogleConfig
	Telegram TelegramConfig
	SMTP     SMTPConfig
	Resend   ResendConfig
}

type AppConfig struct {
	Env          string   // development | production
	Port         string   // HTTP-порт, например "8080"
	BaseURL      string   // публичный базовый URL самого API (Gin)
	FrontendURL  string   // публичный URL фронтенда (Next.js) — для ссылок в письмах и OAuth-редиректов
	CORSOrigins  []string // разрешённые источники для CORS (фронтенд)
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

// JWTConfig — параметры подписи и сроков жизни токенов (Этап 2).
type JWTConfig struct {
	Secret          string
	AccessTTL       time.Duration
	RefreshTTL      time.Duration
	EmailVerifyTTL  time.Duration // срок жизни токена подтверждения почты
}

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type TelegramConfig struct {
	BotToken string // используется и для проверки подписи Login Widget, и для уведомлений
	// WebhookURL — публичный базовый URL приложения для регистрации вебхука.
	// Если пуст, вебхук не регистрируется и бот не принимает апдейты.
	WebhookURL string
	// WebhookSecret — секрет, который Telegram присылает в заголовке
	// X-Telegram-Bot-Api-Secret-Token при каждом апдейте (защита эндпоинта).
	WebhookSecret string
}

type SMTPConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	From     string
}

// ResendConfig — параметры отправки писем через HTTP API Resend (resend.com).
// Если APIKey задан, приложение использует Resend вместо SMTP (см. router.go).
type ResendConfig struct {
	APIKey string
	From   string // адрес отправителя на подтверждённом домене, напр. no-reply@flystack.website
}

// Enabled сообщает, настроена ли отправка через Resend.
func (r ResendConfig) Enabled() bool {
	return r.APIKey != ""
}

// DSN возвращает строку подключения в keyword-формате — её принимает pgxpool.
func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

// URL возвращает подключение в URL-форме для golang-migrate (схема pgx5).
func (d DBConfig) URL() string {
	u := url.URL{
		Scheme:   "pgx5",
		User:     url.UserPassword(d.User, d.Password),
		Host:     d.Host + ":" + d.Port,
		Path:     "/" + d.Name,
		RawQuery: "sslmode=" + d.SSLMode,
	}
	return u.String()
}

// Addr возвращает host:port SMTP-сервера.
func (s SMTPConfig) Addr() string {
	return s.Host + ":" + s.Port
}

// Load читает .env (если есть) и собирает конфиг из переменных окружения.
func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		App: AppConfig{
			Env:         getEnv("APP_ENV", "development"),
			Port:        getEnv("APP_PORT", "8080"),
			BaseURL:     getEnv("APP_BASE_URL", "http://localhost:8080"),
			FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),
			CORSOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		},
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "flystack"),
			Password: getEnv("DB_PASSWORD", "flystack"),
			Name:     getEnv("DB_NAME", "flystack"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:         getEnv("JWT_SECRET", "dev-secret-change-me"),
			AccessTTL:      getEnvDuration("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTTL:     getEnvDuration("JWT_REFRESH_TTL", 720*time.Hour), // 30 дней
			EmailVerifyTTL: getEnvDuration("EMAIL_VERIFY_TTL", 24*time.Hour),
		},
		Google: GoogleConfig{
			ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
			ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
			RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/auth/google/callback"),
		},
		Telegram: TelegramConfig{
			BotToken:      getEnv("TELEGRAM_BOT_TOKEN", ""),
			WebhookURL:    getEnv("TELEGRAM_WEBHOOK_URL", ""),
			WebhookSecret: getEnv("TELEGRAM_WEBHOOK_SECRET", ""),
		},
		SMTP: SMTPConfig{
			Host:     getEnv("SMTP_HOST", ""),
			Port:     getEnv("SMTP_PORT", "587"),
			User:     getEnv("SMTP_USER", ""),
			Password: getEnv("SMTP_PASSWORD", ""),
			From:     getEnv("SMTP_FROM", "no-reply@flystack.io"),
		},
		Resend: ResendConfig{
			APIKey: getEnv("RESEND_API_KEY", ""),
			From:   getEnv("EMAIL_FROM", "no-reply@flystack.website"),
		},
	}
}

func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int { //nolint:unused
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// splitCSV разбивает строку по запятым, отбрасывая пустые и пробелы.
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// getEnvDuration парсит значение вида "15m", "24h" (time.ParseDuration).
func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
