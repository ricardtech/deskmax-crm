package config

import (
	"strings"
	"testing"
	"time"
)

func validEnv(overrides map[string]string) func(string) string {
	values := map[string]string{
		"APP_ENV":      "production",
		"HTTP_ADDR":    ":8080",
		"LOG_LEVEL":    "info",
		"DATABASE_URL": "postgresql://deskmax_app:secret@127.0.0.1:5432/deskmax_crm",
		"REDIS_URL":    "redis://:secret@127.0.0.1:6379/6",
		"AUTH_PEPPER":  "pepper-de-teste-com-mais-de-32-bytes-0000",
	}
	for k, v := range overrides {
		values[k] = v
	}
	return func(key string) string { return values[key] }
}

func TestLoadFromValid(t *testing.T) {
	t.Parallel()

	cfg, err := LoadFrom(validEnv(nil))
	if err != nil {
		t.Fatalf("LoadFrom() erro inesperado: %v", err)
	}
	if cfg.Env != EnvProduction {
		t.Errorf("Env = %q, esperado %q", cfg.Env, EnvProduction)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr = %q, esperado :8080", cfg.HTTPAddr)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("ShutdownTimeout = %v, esperado 10s", cfg.ShutdownTimeout)
	}
	if cfg.DBMaxConns != 10 || cfg.DBMinConns != 1 {
		t.Errorf("pool padrão = (%d,%d), esperado (10,1)", cfg.DBMaxConns, cfg.DBMinConns)
	}
	if cfg.AutoMigrate {
		t.Errorf("AutoMigrate padrão = true, esperado false")
	}
	if cfg.AuthAccessTTL != 15*time.Minute {
		t.Errorf("AuthAccessTTL padrão = %v, esperado 15m", cfg.AuthAccessTTL)
	}
	if cfg.AuthRefreshTTL != 720*time.Hour {
		t.Errorf("AuthRefreshTTL padrão = %v, esperado 720h", cfg.AuthRefreshTTL)
	}
	if !cfg.AuthCookieSecure {
		t.Errorf("AuthCookieSecure padrão = false, esperado true")
	}
	if cfg.AuthPepper == "" {
		t.Errorf("AuthPepper não carregado")
	}
}

func TestLoadFromPoolEMigrate(t *testing.T) {
	t.Parallel()

	cfg, err := LoadFrom(validEnv(map[string]string{
		"DB_MAX_CONNS":       "20",
		"DB_MIN_CONNS":       "5",
		"MIGRATE_ON_START":   "true",
		"AUTH_ACCESS_TTL":    "5m",
		"AUTH_REFRESH_TTL":   "1h",
		"AUTH_COOKIE_SECURE": "false",
	}))
	if err != nil {
		t.Fatalf("LoadFrom() erro inesperado: %v", err)
	}
	if cfg.DBMaxConns != 20 || cfg.DBMinConns != 5 {
		t.Errorf("pool = (%d,%d), esperado (20,5)", cfg.DBMaxConns, cfg.DBMinConns)
	}
	if !cfg.AutoMigrate {
		t.Errorf("AutoMigrate = false, esperado true")
	}
	if cfg.AuthAccessTTL != 5*time.Minute || cfg.AuthRefreshTTL != time.Hour {
		t.Errorf("TTLs = (%v,%v), esperado (5m,1h)", cfg.AuthAccessTTL, cfg.AuthRefreshTTL)
	}
	if cfg.AuthCookieSecure {
		t.Errorf("AuthCookieSecure = true, esperado false")
	}
}

func TestLoadFromDefaults(t *testing.T) {
	t.Parallel()

	env := validEnv(map[string]string{
		"APP_ENV":   "",
		"HTTP_ADDR": "",
		"LOG_LEVEL": "",
	})
	cfg, err := LoadFrom(env)
	if err != nil {
		t.Fatalf("LoadFrom() erro inesperado: %v", err)
	}
	if cfg.Env != EnvDevelopment {
		t.Errorf("Env padrão = %q, esperado development", cfg.Env)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr padrão = %q, esperado :8080", cfg.HTTPAddr)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel padrão = %q, esperado info", cfg.LogLevel)
	}
}

func TestLoadFromMissingRequired(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		overrides map[string]string
		wantErr   string
	}{
		{name: "sem DATABASE_URL", overrides: map[string]string{"DATABASE_URL": ""}, wantErr: "DATABASE_URL é obrigatória"},
		{name: "sem REDIS_URL", overrides: map[string]string{"REDIS_URL": ""}, wantErr: "REDIS_URL é obrigatória"},
		{name: "ambiente inválido", overrides: map[string]string{"APP_ENV": "prod"}, wantErr: "APP_ENV inválido"},
		{name: "log level inválido", overrides: map[string]string{"LOG_LEVEL": "trace"}, wantErr: "LOG_LEVEL inválido"},
		{name: "database com esquema errado", overrides: map[string]string{"DATABASE_URL": "mysql://user:pass@host/db"}, wantErr: "esquema"},
		{name: "redis com esquema errado", overrides: map[string]string{"REDIS_URL": "http://host:6379"}, wantErr: "esquema"},
		{name: "shutdown inválido", overrides: map[string]string{"SHUTDOWN_TIMEOUT": "banana"}, wantErr: "SHUTDOWN_TIMEOUT inválido"},
		{name: "max conns zero", overrides: map[string]string{"DB_MAX_CONNS": "0"}, wantErr: "DB_MAX_CONNS inválido"},
		{name: "max conns acima do limite", overrides: map[string]string{"DB_MAX_CONNS": "51"}, wantErr: "DB_MAX_CONNS inválido"},
		{name: "max conns não numérico", overrides: map[string]string{"DB_MAX_CONNS": "muitos"}, wantErr: "DB_MAX_CONNS inválido"},
		{name: "min conns maior que max", overrides: map[string]string{"DB_MAX_CONNS": "5", "DB_MIN_CONNS": "6"}, wantErr: "DB_MIN_CONNS"},
		{name: "min conns negativo", overrides: map[string]string{"DB_MIN_CONNS": "-1"}, wantErr: "DB_MIN_CONNS inválido"},
		{name: "migrate on start inválido", overrides: map[string]string{"MIGRATE_ON_START": "talvez"}, wantErr: "MIGRATE_ON_START inválido"},
		{name: "sem AUTH_PEPPER", overrides: map[string]string{"AUTH_PEPPER": ""}, wantErr: "AUTH_PEPPER é obrigatória"},
		{name: "AUTH_PEPPER curto", overrides: map[string]string{"AUTH_PEPPER": "curto"}, wantErr: "AUTH_PEPPER deve ter ao menos 32 bytes"},
		{name: "AUTH_ACCESS_TTL inválido", overrides: map[string]string{"AUTH_ACCESS_TTL": "banana"}, wantErr: "AUTH_ACCESS_TTL inválido"},
		{name: "AUTH_REFRESH_TTL inválido", overrides: map[string]string{"AUTH_REFRESH_TTL": "banana"}, wantErr: "AUTH_REFRESH_TTL inválido"},
		{name: "AUTH_COOKIE_SECURE inválido", overrides: map[string]string{"AUTH_COOKIE_SECURE": "talvez"}, wantErr: "AUTH_COOKIE_SECURE inválido"},
		{name: "refresh menor que access", overrides: map[string]string{"AUTH_ACCESS_TTL": "1h", "AUTH_REFRESH_TTL": "5m"}, wantErr: "AUTH_REFRESH_TTL deve ser maior que AUTH_ACCESS_TTL"},
		{name: "access TTL zero", overrides: map[string]string{"AUTH_ACCESS_TTL": "0s"}, wantErr: "AUTH_ACCESS_TTL deve ser maior que zero"},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := LoadFrom(validEnv(tc.overrides))
			if err == nil {
				t.Fatalf("LoadFrom() deveria falhar")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("erro = %q, esperado conter %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestValidateZeroValue(t *testing.T) {
	t.Parallel()

	var cfg Config
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() de Config vazio deveria falhar")
	}
}
