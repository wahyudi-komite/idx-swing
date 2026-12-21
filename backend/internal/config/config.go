package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds runtime configuration for both the HTTP API and sync worker.
type Config struct {
	Env        string
	Host       string
	Port       string
	Timezone   string
	Location   *time.Location
	Version    string
	DB         DBConfig
	MarketData MarketDataConfig
	Telegram   TelegramConfig
	Security   SecurityConfig
}

// TelegramConfig holds server-side Telegram Bot API credentials (never sent to browsers).
type TelegramConfig struct {
	BotToken   string
	ChatID     string
	APIBaseURL string
	Enabled    bool
}

// SecurityConfig holds API hardening knobs.
type SecurityConfig struct {
	AdminAPIToken string
	RateLimitRPM  int
}

// DBConfig holds MySQL connection and pool settings.
type DBConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	Params          string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// MarketDataConfig holds provider selection, credentials, and HTTP resiliency knobs.
type MarketDataConfig struct {
	Primary              string
	Fallback             string
	YahooBaseURL         string
	YahooInstrumentsFile string
	DataCedarBaseURL     string
	DataCedarAPIKey      string
	APICoIDBaseURL       string
	APICoIDAPIKey        string
	RequestTimeout       time.Duration
	MaxRetries           int
	RateLimitRPS         float64
	SyncBatchSize        int
}

// Load reads configuration from the environment (and optionally an env file if present).
// Existing environment variables always take precedence over values in a local .env file.
func Load() (*Config, error) {
	if envFile := os.Getenv("ENV_FILE"); envFile != "" {
		if err := loadEnvFile(envFile); err != nil {
			return nil, fmt.Errorf("load ENV_FILE %q: %w", envFile, err)
		}
	} else {
		_ = loadEnvFile(".env")
	}

	tz := envOr("APP_TIMEZONE", "Asia/Jakarta")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("invalid APP_TIMEZONE %q: %w", tz, err)
	}

	maxOpen, err := envInt("DB_MAX_OPEN_CONNS", 5)
	if err != nil || maxOpen < 1 {
		return nil, fmt.Errorf("invalid DB_MAX_OPEN_CONNS")
	}
	maxIdle, err := envInt("DB_MAX_IDLE_CONNS", 2)
	if err != nil || maxIdle < 0 {
		return nil, fmt.Errorf("invalid DB_MAX_IDLE_CONNS")
	}
	reqTimeoutSec, err := envInt("MARKET_DATA_TIMEOUT_SEC", 15)
	if err != nil || reqTimeoutSec < 1 {
		return nil, fmt.Errorf("invalid MARKET_DATA_TIMEOUT_SEC")
	}
	maxRetries, err := envInt("MARKET_DATA_MAX_RETRIES", 3)
	if err != nil || maxRetries < 0 {
		return nil, fmt.Errorf("invalid MARKET_DATA_MAX_RETRIES")
	}
	rps, err := envFloat("MARKET_DATA_RATE_LIMIT_RPS", 2.0)
	if err != nil || rps <= 0 {
		return nil, fmt.Errorf("invalid MARKET_DATA_RATE_LIMIT_RPS")
	}
	batchSize, err := envInt("SYNC_BATCH_SIZE", 200)
	if err != nil || batchSize < 1 {
		return nil, fmt.Errorf("invalid SYNC_BATCH_SIZE")
	}
	rpm, err := envInt("API_RATE_LIMIT_RPM", 120)
	if err != nil || rpm < 10 {
		return nil, fmt.Errorf("invalid API_RATE_LIMIT_RPM")
	}

	tgToken := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	tgChat := strings.TrimSpace(os.Getenv("TELEGRAM_CHAT_ID"))

	return &Config{
		Env:      envOr("APP_ENV", "development"),
		Host:     envOr("APP_HOST", "127.0.0.1"),
		Port:     envOr("APP_PORT", "3100"),
		Timezone: tz,
		Location: loc,
		Version:  envOr("APP_VERSION", "1.0.0"),
		DB: DBConfig{
			Host:            envOr("DB_HOST", "127.0.0.1"),
			Port:            envOr("DB_PORT", "3306"),
			User:            envOr("DB_USER", "idx_scanner_app"),
			Password:        os.Getenv("DB_PASSWORD"),
			Name:            envOr("DB_NAME", "idx_scanner"),
			Params:          envOr("DB_PARAMS", "parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci"),
			MaxOpenConns:    maxOpen,
			MaxIdleConns:    maxIdle,
			ConnMaxLifetime: 5 * time.Minute,
		},
		MarketData: MarketDataConfig{
			Primary:              strings.ToLower(envOr("MARKET_DATA_PRIMARY", "datacedar")),
			Fallback:             strings.ToLower(envOr("MARKET_DATA_FALLBACK", "apicoid")),
			YahooBaseURL:         strings.TrimRight(envOr("YAHOO_BASE_URL", "https://query1.finance.yahoo.com"), "/"),
			YahooInstrumentsFile: strings.TrimSpace(os.Getenv("YAHOO_INSTRUMENTS_FILE")),
			DataCedarBaseURL:     strings.TrimRight(envOr("DATACEDAR_BASE_URL", "https://api.datacedar.com/v3"), "/"),
			DataCedarAPIKey:      os.Getenv("DATACEDAR_API_KEY"),
			APICoIDBaseURL:       strings.TrimRight(envOr("APICOID_BASE_URL", "https://use.api.co.id"), "/"),
			APICoIDAPIKey:        os.Getenv("APICOID_API_KEY"),
			RequestTimeout:       time.Duration(reqTimeoutSec) * time.Second,
			MaxRetries:           maxRetries,
			RateLimitRPS:         rps,
			SyncBatchSize:        batchSize,
		},
		Telegram: TelegramConfig{
			BotToken:   tgToken,
			ChatID:     tgChat,
			APIBaseURL: strings.TrimRight(envOr("TELEGRAM_API_BASE_URL", "https://api.telegram.org"), "/"),
			Enabled:    tgToken != "" && tgChat != "",
		},
		Security: SecurityConfig{
			AdminAPIToken: strings.TrimSpace(os.Getenv("ADMIN_API_TOKEN")),
			RateLimitRPM:  rpm,
		},
	}, nil
}

// ListenAddr returns host:port for binding the HTTP server.
func (c *Config) ListenAddr() string {
	return c.Host + ":" + c.Port
}

// DSN builds the MySQL connection string. Never log this value.
func (d DBConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", d.User, d.Password, d.Host, d.Port, d.Name, d.Params)
}

// Secrets returns all non-empty secret strings so callers can redact them from logs and DB errors.
func (c *Config) Secrets() []string {
	candidates := []string{
		c.DB.Password,
		c.MarketData.DataCedarAPIKey,
		c.MarketData.APICoIDAPIKey,
		c.Telegram.BotToken,
		c.Security.AdminAPIToken,
	}
	var out []string
	for _, s := range candidates {
		if strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}

// Redact replaces any configured secret values in text with [REDACTED].
func (c *Config) Redact(text string) string {
	redacted := text
	for _, secret := range c.Secrets() {
		redacted = strings.ReplaceAll(redacted, secret, "[REDACTED]")
	}
	return redacted
}

func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
	return scanner.Err()
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}

func envFloat(key string, fallback float64) (float64, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	return strconv.ParseFloat(v, 64)
}
