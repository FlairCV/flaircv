// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds all configuration for the FlairCV server.
//
// Values are resolved in this order (highest priority first):
//  1. Environment variables (prefix FLAIRCV_)
//  2. JSON config file (path set via FLAIRCV_CONFIG_FILE env var)
//  3. Struct defaults
//
// The JSON config file is optional. If FLAIRCV_CONFIG_FILE is set and the file
// exists, it is loaded as a base layer. Environment variables always override
// JSON values. If the file is modified at runtime, the config is automatically
// reloaded and registered callbacks are notified.
type Config struct {
	// Server
	Port int    `envconfig:"PORT" default:"8080" json:"port,omitempty"`
	Mode string `envconfig:"MODE" default:"api" json:"mode,omitempty"`       // "api" or "worker"
	Env  string `envconfig:"ENV" default:"development" json:"env,omitempty"` // "development" or "production"

	// Database
	DatabaseURL      string `envconfig:"DATABASE_URL" required:"true" json:"database_url,omitempty"`
	AuditDatabaseURL string `envconfig:"AUDIT_DATABASE_URL" json:"audit_database_url,omitempty"`

	// JWT
	JWTSecret          string `envconfig:"JWT_SECRET" required:"true" json:"jwt_secret,omitempty"`
	JWTAccessTokenTTL  int    `envconfig:"JWT_ACCESS_TOKEN_TTL" default:"900" json:"jwt_access_token_ttl,omitempty"`      // 15 minutes in seconds
	JWTRefreshTokenTTL int    `envconfig:"JWT_REFRESH_TOKEN_TTL" default:"604800" json:"jwt_refresh_token_ttl,omitempty"` // 7 days in seconds

	// OAuth
	GoogleClientID     string `envconfig:"GOOGLE_CLIENT_ID" json:"google_client_id,omitempty"`
	GoogleClientSecret string `envconfig:"GOOGLE_CLIENT_SECRET" json:"google_client_secret,omitempty"`
	GitHubClientID     string `envconfig:"GITHUB_CLIENT_ID" json:"github_client_id,omitempty"`
	GitHubClientSecret string `envconfig:"GITHUB_CLIENT_SECRET" json:"github_client_secret,omitempty"`
	OAuthRedirectBase  string `envconfig:"OAUTH_REDIRECT_BASE" default:"http://localhost:8080" json:"oauth_redirect_base,omitempty"`
	FrontendURL        string `envconfig:"FRONTEND_URL" default:"http://localhost:3000" json:"frontend_url,omitempty"`

	// Encryption
	EncryptionMasterKey string `envconfig:"ENCRYPTION_MASTER_KEY" json:"encryption_master_key,omitempty"`

	// CORS
	CORSAllowedOrigin string `envconfig:"CORS_ALLOWED_ORIGIN" default:"http://localhost:3000" json:"cors_allowed_origin,omitempty"`

	// Rate limiting
	RateLimitUserPerMinute int `envconfig:"RATE_LIMIT_USER_PER_MINUTE" default:"500" json:"rate_limit_user_per_minute,omitempty"`
	RateLimitIPPerMinute   int `envconfig:"RATE_LIMIT_IP_PER_MINUTE" default:"150" json:"rate_limit_ip_per_minute,omitempty"`
	AIRateLimitPerHour     int `envconfig:"AI_RATE_LIMIT_PER_HOUR" default:"150" json:"ai_rate_limit_per_hour,omitempty"`

	// AI Providers (platform keys)
	AnthropicAPIKey string `envconfig:"ANTHROPIC_API_KEY" json:"anthropic_api_key,omitempty"`
	OpenAIAPIKey    string `envconfig:"OPENAI_API_KEY" json:"openai_api_key,omitempty"`

	// Stripe
	StripeSecretKey     string `envconfig:"STRIPE_SECRET_KEY" json:"stripe_secret_key,omitempty"`
	StripeWebhookSecret string `envconfig:"STRIPE_WEBHOOK_SECRET" json:"stripe_webhook_secret,omitempty"`

	// SMTP Email
	SMTPHost            string `envconfig:"SMTP_HOST" json:"smtp_host,omitempty"`
	SMTPPort            int    `envconfig:"SMTP_PORT" default:"587" json:"smtp_port,omitempty"`
	SMTPUser            string `envconfig:"SMTP_USER" json:"smtp_user,omitempty"`
	SMTPPassword        string `envconfig:"SMTP_PASSWORD" json:"smtp_password,omitempty"`
	SMTPFrom            string `envconfig:"SMTP_FROM" json:"smtp_from,omitempty"`
	SMTPFromName        string `envconfig:"SMTP_FROM_NAME" default:"FlairCV" json:"smtp_from_name,omitempty"`
	SMTPEncryption      string `envconfig:"SMTP_ENCRYPTION" default:"tls" json:"smtp_encryption,omitempty"` // "tls", "ssl", or "none"
	SMTPEnabled         bool   `envconfig:"SMTP_ENABLED" default:"false" json:"smtp_enabled,omitempty"`
	WelcomeEmailEnabled bool   `envconfig:"WELCOME_EMAIL_ENABLED" default:"false" json:"welcome_email_enabled,omitempty"`

	// FeedbackEmail is the recipient address for user-submitted feedback
	// emails (Enterprise only — the OSS build never sends them).
	// Empty disables the feedback feature entirely.
	FeedbackEmail string `envconfig:"FEEDBACK_EMAIL" json:"feedback_email,omitempty"`

	// Credit expiry (Enterprise only — the OSS build has no credits to expire).
	// CreditExpiryMonths only affects credits added after it changes.
	CreditExpiryMonths int `envconfig:"CREDIT_EXPIRY_MONTHS" default:"12" json:"credit_expiry_months,omitempty"`
	// CreditExpiryDisabled stops the sweep and all expiry emails. It is an
	// inverted flag on purpose: mergeConfigs treats a zero value in the JSON
	// file as "not set", so a default-true flag could never be switched off
	// from the file.
	CreditExpiryDisabled bool `envconfig:"CREDIT_EXPIRY_DISABLED" json:"credit_expiry_disabled,omitempty"`
	// CreditExpiryRunAt is the time of the daily sweep, as UTC "HH:MM".
	CreditExpiryRunAt string `envconfig:"CREDIT_EXPIRY_RUN_AT" default:"00:03" json:"credit_expiry_run_at,omitempty"`

	// Storage
	StorageBasePath string `envconfig:"STORAGE_BASE_PATH" default:"./data/storage" json:"storage_base_path,omitempty"`

	// S3-compatible storage (works with AWS S3, Cloudflare R2, MinIO)
	S3Bucket    string `envconfig:"S3_BUCKET" json:"s3_bucket,omitempty"`
	S3Region    string `envconfig:"S3_REGION" default:"us-east-1" json:"s3_region,omitempty"`
	S3Endpoint  string `envconfig:"S3_ENDPOINT" json:"s3_endpoint,omitempty"` // Custom endpoint for R2/MinIO
	S3AccessKey string `envconfig:"S3_ACCESS_KEY" json:"s3_access_key,omitempty"`
	S3SecretKey string `envconfig:"S3_SECRET_KEY" json:"s3_secret_key,omitempty"`

	// Google Drive OAuth
	GDriveClientID     string `envconfig:"GDRIVE_CLIENT_ID" json:"gdrive_client_id,omitempty"`
	GDriveClientSecret string `envconfig:"GDRIVE_CLIENT_SECRET" json:"gdrive_client_secret,omitempty"`

	// Dropbox OAuth
	DropboxAppKey    string `envconfig:"DROPBOX_APP_KEY" json:"dropbox_app_key,omitempty"`
	DropboxAppSecret string `envconfig:"DROPBOX_APP_SECRET" json:"dropbox_app_secret,omitempty"`

	// Platform Admin
	PlatformIPWhitelist string `envconfig:"PLATFORM_IP_WHITELIST" json:"platform_ip_whitelist,omitempty"`                               // Comma-separated IPs/CIDRs
	PlatformCORSOrigin  string `envconfig:"PLATFORM_CORS_ORIGIN" default:"http://localhost:3001" json:"platform_cors_origin,omitempty"` // Platform app origin

	// CV Template Git Repository
	TemplatesRepoURL    string `envconfig:"TEMPLATES_REPO_URL" json:"templates_repo_url,omitempty"`                             // Git remote URL; empty = disabled
	TemplatesRepoPath   string `envconfig:"TEMPLATES_REPO_PATH" default:"/data/templates" json:"templates_repo_path,omitempty"` // Local clone path
	TemplatesRepoBranch string `envconfig:"TEMPLATES_REPO_BRANCH" default:"main" json:"templates_repo_branch,omitempty"`        // Branch to track
	// Git credentials (username, password, SSH key) are in ExtConfig.

	// Document tools sidecar (pdftotext, antiword, Chromium for PDF rendering).
	// The backend calls this service over HTTP instead of shelling out to CLI tools.
	ToolsURL string `envconfig:"TOOLS_URL" json:"tools_url,omitempty"` // e.g. "http://doctools:9090"

	// Redis (used for the vault key store)
	RedisURL string `envconfig:"REDIS_URL" json:"redis_url,omitempty"` // e.g. "redis://localhost:6379/0"

	// Vault TTL — how long the user's decryption key stays in Redis.
	VaultTTLMinutes int `envconfig:"VAULT_TTL_MINUTES" default:"60" json:"vault_ttl_minutes,omitempty"`

	// reCAPTCHA and git credentials are in ExtConfig (build-tagged).

	// Initial Superadmin — if set and the superadmins table is empty,
	// this admin is auto-created on startup. Useful for first deployment.
	InitialAdminEmail    string `envconfig:"INITIAL_ADMIN_EMAIL" json:"initial_admin_email,omitempty"`
	InitialAdminPassword string `envconfig:"INITIAL_ADMIN_PASSWORD" json:"initial_admin_password,omitempty"`
}

// Load reads configuration from the JSON config file (if FLAIRCV_CONFIG_FILE is
// set) and then overlays environment variables. Env vars always take priority.
func Load() (*Config, error) {
	cfg := &Config{}

	// Step 1: Load JSON config file if path is set.
	configFile := os.Getenv("FLAIRCV_CONFIG_FILE")
	if configFile != "" {
		if err := loadFromFile(configFile, cfg); err != nil {
			return nil, fmt.Errorf("loading config file %s: %w", configFile, err)
		}
		slog.Info("loaded config from file", slog.String("path", configFile))
	}

	// Step 2: Overlay environment variables (always takes priority).
	// We need to snapshot which fields were set by the JSON file so that
	// envconfig defaults don't overwrite them. The envconfig library only
	// applies defaults when the env var is not set, but it will also
	// overwrite any pre-populated struct field with the default if the
	// corresponding env var is absent. To handle this correctly, we:
	//   a) Let envconfig process into a fresh struct (gets env + defaults).
	//   b) Merge: for each field, use env value if the env var is explicitly
	//      set; otherwise keep the JSON value if non-zero; otherwise use the
	//      envconfig default.
	var envCfg Config
	if err := envconfig.Process("FLAIRCV", &envCfg); err != nil {
		return nil, fmt.Errorf("loading env config: %w", err)
	}

	mergeConfigs(cfg, &envCfg)

	if err := validateCreditExpiry(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// creditExpiryRunAtLayout is the "HH:MM" format of CreditExpiryRunAt.
const creditExpiryRunAtLayout = "15:04"

// validateCreditExpiry rejects settings that would corrupt expiry dates. Failing
// here stops a bad value at boot, and on a hot reload keeps the current config.
func validateCreditExpiry(cfg *Config) error {
	if cfg.CreditExpiryMonths < 1 {
		return fmt.Errorf("FLAIRCV_CREDIT_EXPIRY_MONTHS must be at least 1, got %d", cfg.CreditExpiryMonths)
	}
	if _, err := time.Parse(creditExpiryRunAtLayout, cfg.CreditExpiryRunAt); err != nil {
		return fmt.Errorf("FLAIRCV_CREDIT_EXPIRY_RUN_AT must be UTC HH:MM, got %q", cfg.CreditExpiryRunAt)
	}
	return nil
}

// CreditExpiryRunClock returns the UTC hour and minute of the daily expiry sweep.
// Load validates the value, so the fallback only applies to a hand-built Config.
func (c *Config) CreditExpiryRunClock() (hour, minute int) {
	t, err := time.Parse(creditExpiryRunAtLayout, c.CreditExpiryRunAt)
	if err != nil {
		return 0, 3
	}
	return t.Hour(), t.Minute()
}

// loadFromFile reads a JSON config file into the Config struct.
func loadFromFile(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			slog.Warn("config file does not exist, skipping", slog.String("path", path))
			return nil
		}
		return err
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("parsing JSON: %w", err)
	}

	return nil
}

// mergeConfigs merges the env config on top of the file config.
// For each field: if the corresponding FLAIRCV_ env var is explicitly set,
// the env value wins. Otherwise, if the file config has a non-zero value,
// it is kept. Otherwise, the envconfig default is used.
func mergeConfigs(fileCfg *Config, envCfg *Config) {
	fileVal := reflect.ValueOf(fileCfg).Elem()
	envVal := reflect.ValueOf(envCfg).Elem()
	fileType := fileVal.Type()

	for i := 0; i < fileType.NumField(); i++ {
		field := fileType.Field(i)
		envTag := field.Tag.Get("envconfig")
		if envTag == "" {
			continue
		}

		// Check if the environment variable is explicitly set.
		envVarName := "FLAIRCV_" + envTag
		if _, isSet := os.LookupEnv(envVarName); isSet {
			// Env var is explicitly set — use the env value.
			fileVal.Field(i).Set(envVal.Field(i))
		} else if fileVal.Field(i).IsZero() {
			// Not set in file either — use envconfig default.
			fileVal.Field(i).Set(envVal.Field(i))
		}
		// Otherwise: file value is non-zero and env var is not set — keep file value.
	}
}

// ---------------------------------------------------------------------------
// ConfigHolder — thread-safe config with hot-reload support
// ---------------------------------------------------------------------------

// ReloadCallback is called when the configuration is reloaded.
// The old and new configs are provided so callbacks can detect what changed.
type ReloadCallback func(old, new_ *Config)

// Holder provides thread-safe access to the current Config and supports
// hot-reloading from the config file. It is safe for concurrent use.
type Holder struct {
	current    atomic.Pointer[Config]
	configFile string

	mu        sync.Mutex
	callbacks []ReloadCallback
	lastMod   time.Time
	done      chan struct{}
	wg        sync.WaitGroup
}

// NewHolder creates a ConfigHolder with the given initial config.
// If configFile is non-empty, it starts a background goroutine that polls
// the file for changes every 5 seconds and auto-reloads.
func NewHolder(initial *Config, configFile string) *Holder {
	h := &Holder{
		configFile: configFile,
		done:       make(chan struct{}),
	}
	h.current.Store(initial)

	if configFile != "" {
		// Record initial mod time.
		if info, err := os.Stat(configFile); err == nil {
			h.lastMod = info.ModTime()
		}

		h.wg.Add(1)
		go h.watchLoop()

		slog.Info("config file watcher started",
			slog.String("path", configFile),
			slog.String("poll_interval", "5s"),
		)
	}

	return h
}

// Get returns the current configuration. This is safe for concurrent use.
func (h *Holder) Get() *Config {
	return h.current.Load()
}

// FeedbackEnabled reports whether the feedback feature is available in the
// current configuration. Reading it through the holder (rather than snapshotting
// a *Config) keeps the answer correct across config hot-reloads; the
// edition-specific logic lives in the build-tagged feedback_{oss,enterprise}.go
// files.
func (h *Holder) FeedbackEnabled() bool {
	return h.Get().FeedbackEnabled()
}

// OnReload registers a callback that will be called whenever the config
// is reloaded from the file. Callbacks are invoked synchronously in the
// watcher goroutine, so they should be fast and non-blocking.
func (h *Holder) OnReload(cb ReloadCallback) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.callbacks = append(h.callbacks, cb)
}

// Close stops the file watcher goroutine and waits for it to finish.
func (h *Holder) Close() {
	close(h.done)
	h.wg.Wait()
}

// watchLoop polls the config file for changes every 5 seconds.
func (h *Holder) watchLoop() {
	defer h.wg.Done()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			h.checkAndReload()
		case <-h.done:
			return
		}
	}
}

// checkAndReload checks if the config file has been modified and reloads if so.
func (h *Holder) checkAndReload() {
	info, err := os.Stat(h.configFile)
	if err != nil {
		if !os.IsNotExist(err) {
			slog.Warn("config watcher: failed to stat file",
				slog.String("path", h.configFile),
				slog.String("error", err.Error()),
			)
		}
		return
	}

	if !info.ModTime().After(h.lastMod) {
		return
	}

	slog.Info("config file changed, reloading",
		slog.String("path", h.configFile),
		slog.Time("old_mtime", h.lastMod),
		slog.Time("new_mtime", info.ModTime()),
	)

	h.lastMod = info.ModTime()

	newCfg, err := Load()
	if err != nil {
		slog.Error("config reload failed, keeping current config",
			slog.String("error", err.Error()),
		)
		return
	}

	old := h.current.Swap(newCfg)

	// Fire callbacks.
	h.mu.Lock()
	callbacks := make([]ReloadCallback, len(h.callbacks))
	copy(callbacks, h.callbacks)
	h.mu.Unlock()

	for _, cb := range callbacks {
		func() {
			defer func() {
				if r := recover(); r != nil {
					slog.Error("config reload callback panicked",
						slog.Any("panic", r),
					)
				}
			}()
			cb(old, newCfg)
		}()
	}

	slog.Info("config reloaded successfully")
}
