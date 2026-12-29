// Package config carrega e valida a configuração do backend DeskMax.
// Nenhum segredo possui valor padrão: variáveis obrigatórias ausentes
// interrompem o boot com erro claro.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Environment representa o ambiente de execução da aplicação.
type Environment string

const (
	EnvDevelopment Environment = "development"
	EnvStaging     Environment = "staging"
	EnvProduction  Environment = "production"
)

// Config contém toda a configuração validada do processo.
type Config struct {
	Env              Environment
	HTTPAddr         string
	LogLevel         string
	DatabaseURL      string
	RedisURL         string
	ShutdownTimeout  time.Duration
	DBMaxConns       int32
	DBMinConns       int32
	AutoMigrate      bool
	AuthPepper       string
	AuthAccessTTL    time.Duration
	AuthRefreshTTL   time.Duration
	AuthCookieSecure bool
	PublicDir        string
	EvolutionAPIURL  string
	EvolutionAPIKey        string
	EvolutionWebhookSecret string
	GeminiAPIKey     string
	AptabaseAppKey   string
	AptabaseHost     string
}

// Load lê as variáveis de ambiente e retorna a configuração validada.
func Load() (Config, error) {
	return LoadFrom(os.Getenv)
}

// LoadFrom permite injetar a origem das variáveis (útil em testes).
func LoadFrom(getenv func(string) string) (Config, error) {
	cfg := Config{
		Env:              Environment(strings.ToLower(strings.TrimSpace(defaultString(getenv("APP_ENV"), string(EnvDevelopment))))),
		HTTPAddr:         defaultString(getenv("HTTP_ADDR"), ":8080"),
		LogLevel:         strings.ToLower(defaultString(getenv("LOG_LEVEL"), "info")),
		DatabaseURL:      strings.TrimSpace(getenv("DATABASE_URL")),
		RedisURL:         strings.TrimSpace(getenv("REDIS_URL")),
		ShutdownTimeout:  10 * time.Second,
		DBMaxConns:       10,
		DBMinConns:       1,
		AuthPepper:       strings.TrimSpace(getenv("AUTH_PEPPER")),
		AuthAccessTTL:    15 * time.Minute,
		AuthRefreshTTL:   720 * time.Hour,
		AuthCookieSecure: true,
		PublicDir:        defaultString(getenv("PUBLIC_DIR"), "./public"),
		EvolutionAPIURL:  strings.TrimRight(strings.TrimSpace(getenv("EVOLUTION_API_URL")), "/"),
		EvolutionAPIKey:        strings.TrimSpace(getenv("EVOLUTION_API_KEY")),
		EvolutionWebhookSecret: strings.TrimSpace(getenv("EVOLUTION_WEBHOOK_SECRET")),
		GeminiAPIKey:     strings.TrimSpace(getenv("GEMINI_API_KEY")),
		AptabaseAppKey:   strings.TrimSpace(getenv("APTABASE_APP_KEY")),
		AptabaseHost:     strings.TrimRight(defaultString(getenv("APTABASE_HOST"), "https://telemetry.ricardtech.top"), "/"),
	}

	if raw := strings.TrimSpace(getenv("SHUTDOWN_TIMEOUT")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT inválido: %w", err)
		}
		cfg.ShutdownTimeout = d
	}

	if raw := strings.TrimSpace(getenv("DB_MAX_CONNS")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return Config{}, fmt.Errorf("DB_MAX_CONNS inválido: %w", err)
		}
		cfg.DBMaxConns = int32(v)
	}

	if raw := strings.TrimSpace(getenv("DB_MIN_CONNS")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return Config{}, fmt.Errorf("DB_MIN_CONNS inválido: %w", err)
		}
		cfg.DBMinConns = int32(v)
	}

	if raw := strings.TrimSpace(getenv("MIGRATE_ON_START")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("MIGRATE_ON_START inválido: %w", err)
		}
		cfg.AutoMigrate = v
	}

	if raw := strings.TrimSpace(getenv("AUTH_ACCESS_TTL")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("AUTH_ACCESS_TTL inválido: %w", err)
		}
		cfg.AuthAccessTTL = d
	}

	if raw := strings.TrimSpace(getenv("AUTH_REFRESH_TTL")); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("AUTH_REFRESH_TTL inválido: %w", err)
		}
		cfg.AuthRefreshTTL = d
	}

	if raw := strings.TrimSpace(getenv("AUTH_COOKIE_SECURE")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("AUTH_COOKIE_SECURE inválido: %w", err)
		}
		cfg.AuthCookieSecure = v
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate verifica todos os invariantes da configuração.
func (c Config) Validate() error {
	var errs []error

	switch c.Env {
	case EnvDevelopment, EnvStaging, EnvProduction:
	default:
		errs = append(errs, fmt.Errorf("APP_ENV inválido: %q (use development, staging ou production)", c.Env))
	}

	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("LOG_LEVEL inválido: %q (use debug, info, warn ou error)", c.LogLevel))
	}

	if strings.TrimSpace(c.HTTPAddr) == "" {
		errs = append(errs, errors.New("HTTP_ADDR é obrigatório"))
	}

	if err := validateURLScheme("DATABASE_URL", c.DatabaseURL, "postgres", "postgresql"); err != nil {
		errs = append(errs, err)
	}
	if err := validateURLScheme("REDIS_URL", c.RedisURL, "redis", "rediss"); err != nil {
		errs = append(errs, err)
	}

	if c.ShutdownTimeout <= 0 {
		errs = append(errs, errors.New("SHUTDOWN_TIMEOUT deve ser maior que zero"))
	}

	if c.DBMaxConns <= 0 || c.DBMaxConns > 50 {
		errs = append(errs, fmt.Errorf("DB_MAX_CONNS inválido: %d (use entre 1 e 50)", c.DBMaxConns))
	}
	if c.DBMinConns < 0 {
		errs = append(errs, fmt.Errorf("DB_MIN_CONNS inválido: %d (não pode ser negativo)", c.DBMinConns))
	} else if c.DBMaxConns > 0 && c.DBMinConns > c.DBMaxConns {
		errs = append(errs, fmt.Errorf("DB_MIN_CONNS (%d) não pode ser maior que DB_MAX_CONNS (%d)", c.DBMinConns, c.DBMaxConns))
	}

	switch {
	case strings.TrimSpace(c.AuthPepper) == "":
		errs = append(errs, errors.New("AUTH_PEPPER é obrigatória e não foi configurada"))
	case len(c.AuthPepper) < 32:
		errs = append(errs, errors.New("AUTH_PEPPER deve ter ao menos 32 bytes"))
	}
	if c.AuthAccessTTL <= 0 {
		errs = append(errs, errors.New("AUTH_ACCESS_TTL deve ser maior que zero"))
	}
	if c.AuthRefreshTTL <= 0 {
		errs = append(errs, errors.New("AUTH_REFRESH_TTL deve ser maior que zero"))
	} else if c.AuthAccessTTL > 0 && c.AuthRefreshTTL <= c.AuthAccessTTL {
		errs = append(errs, errors.New("AUTH_REFRESH_TTL deve ser maior que AUTH_ACCESS_TTL"))
	}

	return errors.Join(errs...)
}

func validateURLScheme(name, raw string, allowed ...string) error {
	if raw == "" {
		return fmt.Errorf("%s é obrigatória e não foi configurada", name)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%s inválida: formato de URL inválido", name)
	}
	for _, scheme := range allowed {
		if strings.EqualFold(u.Scheme, scheme) {
			if u.Host == "" {
				return fmt.Errorf("%s inválida: host ausente", name)
			}
			return nil
		}
	}
	return fmt.Errorf("%s inválida: esquema %q não permitido", name, u.Scheme)
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}
