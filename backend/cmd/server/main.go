// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/flaircv/flaircv/backend/db"
	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/billing"
	"github.com/flaircv/flaircv/backend/internal/buildinfo"
	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/doctools"
	"github.com/flaircv/flaircv/backend/internal/email"
	"github.com/flaircv/flaircv/backend/internal/gdpr"
	"github.com/flaircv/flaircv/backend/internal/handler"
	"github.com/flaircv/flaircv/backend/internal/jobs"
	appmigrate "github.com/flaircv/flaircv/backend/internal/migrate"
	"github.com/flaircv/flaircv/backend/internal/pkg/token"
	"github.com/flaircv/flaircv/backend/internal/platform"
	"github.com/flaircv/flaircv/backend/internal/ratelimit"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/server"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/flaircv/flaircv/backend/internal/sse"
	"github.com/flaircv/flaircv/backend/internal/storage"
	"github.com/flaircv/flaircv/backend/internal/vault"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Configure structured logging.
	logLevel := slog.LevelInfo
	if os.Getenv("FLAIRCV_ENV") == "development" {
		logLevel = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run() error {
	// Load configuration from JSON config file (if set) + environment variables.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Create config holder for hot-reload support.
	configFile := os.Getenv("FLAIRCV_CONFIG_FILE")
	cfgHolder := config.NewHolder(cfg, configFile)
	defer cfgHolder.Close()

	slog.Info("starting FlairCV",
		slog.String("version", buildinfo.Version),
		slog.String("edition", buildinfo.Edition),
		slog.String("commit", buildinfo.Commit),
		slog.String("built", buildinfo.BuildDate),
		slog.String("mode", cfg.Mode),
		slog.Int("port", cfg.Port),
		slog.String("env", cfg.Env),
	)

	// Connect to primary database.
	ctx := context.Background()
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("parsing database URL: %w", err)
	}
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer pool.Close()

	// Verify database connectivity.
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("pinging database: %w", err)
	}
	slog.Info("connected to primary database")

	// Run pending database migrations before anything else touches the schema.
	slog.Info("running primary database migrations")
	if err := appmigrate.Run(db.PrimaryMigrations, "migrations/primary", cfg.DatabaseURL); err != nil {
		return fmt.Errorf("running primary database migrations: %w", err)
	}

	// Run audit database migrations if configured.
	if cfg.AuditDatabaseURL != "" {
		slog.Info("running audit database migrations")
		if err := appmigrate.Run(db.AuditMigrations, "migrations/audit", cfg.AuditDatabaseURL); err != nil {
			return fmt.Errorf("running audit database migrations: %w", err)
		}
	}

	// Seed initial accounts if configured and the tables are empty.
	if err := seedOnStartup(ctx, repository.New(pool), cfg); err != nil {
		return fmt.Errorf("seeding initial accounts: %w", err)
	}

	// Sync templates from git repository if configured.
	templateSyncSvc := syncTemplatesOnStartup(repository.New(pool), cfg)

	// Initialize audit logger.
	auditLogger := audit.NewLogger(audit.Config{
		AuditDatabaseURL: cfg.AuditDatabaseURL,
	})
	defer auditLogger.Close()

	// Initialize repository layer (sqlc queries).
	queries := repository.New(pool)

	// Initialize token manager.
	tokenManager, err := token.NewManager(
		cfg.JWTSecret,
		time.Duration(cfg.JWTAccessTokenTTL)*time.Second,
	)
	if err != nil {
		return fmt.Errorf("creating token manager: %w", err)
	}

	// Initialize email sender.
	emailSender := email.NewSender(email.Config{
		Host:       cfg.SMTPHost,
		Port:       cfg.SMTPPort,
		User:       cfg.SMTPUser,
		Password:   cfg.SMTPPassword,
		From:       cfg.SMTPFrom,
		FromName:   cfg.SMTPFromName,
		Encryption: cfg.SMTPEncryption,
		Enabled:    cfg.SMTPEnabled,
	})
	defer emailSender.Close()

	// Register config hot-reload callback for the email sender.
	cfgHolder.OnReload(func(_, newCfg *config.Config) {
		emailSender.Reconfigure(email.Config{
			Host:       newCfg.SMTPHost,
			Port:       newCfg.SMTPPort,
			User:       newCfg.SMTPUser,
			Password:   newCfg.SMTPPassword,
			From:       newCfg.SMTPFrom,
			FromName:   newCfg.SMTPFromName,
			Encryption: newCfg.SMTPEncryption,
			Enabled:    newCfg.SMTPEnabled,
		})
	})

	// Initialize rate limiter.
	rateLimiter := ratelimit.NewRateLimiter(pool)
	defer rateLimiter.Close()

	// Initialize service layer.
	refreshTokenTTL := time.Duration(cfg.JWTRefreshTokenTTL) * time.Second

	extCfg := config.LoadExt()

	// Live lookup, not a snapshot: a changed expiry period must apply to the next
	// credit added after a config hot-reload.
	creditExpiryMonths := func() int { return cfgHolder.Get().CreditExpiryMonths }

	authService := service.NewAuthService(
		pool,
		queries,
		rateLimiter,
		tokenManager,
		refreshTokenTTL,
		auditLogger,
		emailSender,
		cfg.FrontendURL,
		cfg.WelcomeEmailEnabled,
		extCfg,
		creditExpiryMonths,
	)

	// Initialize encryption for PII fields.
	encryptionKey := cfg.EncryptionMasterKey
	if encryptionKey == "" {
		if cfg.Env == "production" {
			return fmt.Errorf("FLAIRCV_ENCRYPTION_MASTER_KEY is required in production")
		}
		encryptionKey = "dev-only-insecure-key-change-me!!" // 32 chars, dev only
		slog.Warn("using default encryption key — set FLAIRCV_ENCRYPTION_MASTER_KEY in production")
	}
	warnIfPlaceholderEncryptionKey(encryptionKey)
	encryptor, err := crypto.NewEncryptor(encryptionKey)
	if err != nil {
		return fmt.Errorf("creating encryptor: %w", err)
	}

	profileService := service.NewProfileService(queries, encryptor, auditLogger)
	experienceService := service.NewExperienceService(pool, queries)
	accomplishmentService := service.NewAccomplishmentService(queries, auditLogger)
	skillService := service.NewSkillService(queries)
	educationService := service.NewEducationService(queries)
	dashboardService := service.NewDashboardService(queries)
	aiProviderService := service.NewAIProviderService(queries, encryptor, auditLogger, extCfg.UserBYOKEnabled())
	warnIfOwnKeysRemainWhileBYOKDisabled(ctx, aiProviderService)
	promptTemplateService := service.NewPromptTemplateService(queries, auditLogger)
	progressNotifier := sse.NewProgressNotifier()
	defer progressNotifier.Close()

	customSectionService := service.NewCustomSectionService(queries)

	notificationService := service.NewNotificationService(queries)

	// Initialize credit gate (no-op in OSS, enforced in enterprise).
	creditGate := service.NewCreditGate(pool, queries, notificationService, emailSender, cfg.FrontendURL)

	customSectionGrammarService := service.NewCustomSectionGrammarCheckService(queries, encryptor, auditLogger, creditGate)
	customSectionPolishService := service.NewCustomSectionPolishService(queries, encryptor, auditLogger, creditGate)
	educationPolishService := service.NewEducationPolishService(queries, encryptor, auditLogger, creditGate)
	jobApplicationService := service.NewJobApplicationService(queries)
	cvGenerationService := service.NewCVGenerationService(queries, encryptor, progressNotifier, auditLogger, emailSender, cfg.FrontendURL, customSectionService, notificationService, creditGate)
	creditService := service.NewCreditService(queries)
	doctoolsClient := doctools.NewClient(cfg.ToolsURL)
	pdfRenderer := service.NewPDFRenderer(doctoolsClient)
	thumbnailGenerator := service.NewThumbnailGenerator(queries, pdfRenderer, doctoolsClient)
	cvTemplateService := service.NewCVTemplateService(queries, encryptor, thumbnailGenerator)
	cvImportService := service.NewCVImportService(queries, encryptor, doctoolsClient)
	coverLetterService := service.NewCoverLetterService(queries, encryptor, auditLogger, creditGate)
	suggestionsService := service.NewSuggestionsService(queries, encryptor, auditLogger, creditGate)
	experienceDetailService := service.NewExperienceDetailService(pool, queries)
	experienceDetailSuggestionsService := service.NewExperienceDetailSuggestionsService(queries, encryptor, auditLogger, creditGate)
	accomplishmentPolishService := service.NewAccomplishmentPolishService(queries, encryptor, auditLogger, creditGate)
	experiencePolishService := service.NewExperiencePolishService(queries, encryptor, auditLogger, creditGate)
	profileSummaryPolishService := service.NewProfileSummaryPolishService(queries, encryptor, auditLogger, creditGate)
	exportService := service.NewExportService(queries, encryptor)
	importService := service.NewImportService(queries, encryptor)

	// Initialize billing provider.
	billingProvider := billing.NewBillingProvider(billing.Config{
		StripeKey:          cfg.StripeSecretKey,
		WebhookSecret:      cfg.StripeWebhookSecret,
		BaseURL:            cfg.FrontendURL,
		CreditExpiryMonths: creditExpiryMonths,
	}, pool, queries)

	// Initialize storage provider.
	storageCfg := storage.Config{
		LocalBasePath:      cfg.StorageBasePath,
		S3Bucket:           cfg.S3Bucket,
		S3Region:           cfg.S3Region,
		S3Endpoint:         cfg.S3Endpoint,
		S3AccessKey:        cfg.S3AccessKey,
		S3SecretKey:        cfg.S3SecretKey,
		GDriveClientID:     cfg.GDriveClientID,
		GDriveClientSecret: cfg.GDriveClientSecret,
		DropboxAppKey:      cfg.DropboxAppKey,
		DropboxAppSecret:   cfg.DropboxAppSecret,
		OAuthRedirectBase:  cfg.OAuthRedirectBase,
		StateSecret:        cfg.JWTSecret,
	}
	storageProvider := storage.NewProvider(storageCfg)

	// Initialize vault.
	v, err := vault.NewVault(cfg.RedisURL, encryptionKey, cfg.VaultTTLMinutes)
	if err != nil {
		return fmt.Errorf("creating vault: %w", err)
	}
	defer v.Close()

	// Initialize sync service and background workers (OSS: no-op stubs).
	syncService := storage.NewSyncService(pool, queries, encryptor, v, storageCfg, storageProvider)

	// Built after the sync service because Disconnect flushes any pending edits
	// to the cloud before releasing the OAuth token — once the token is gone the
	// blob is unreachable, so unsynced work would be left out of the copy the
	// user keeps.
	storageConnector := storage.NewConnector(storageCfg, queries, encryptor, syncService)
	syncWorker := storage.NewSyncWorker(syncService, queries)
	purgeWorker := storage.NewPurgeWorker(syncService, queries)

	// Start background sync/purge workers in goroutines.
	workerCtx, workerCancel := context.WithCancel(ctx)
	defer workerCancel()
	go syncWorker.Run(workerCtx)
	go purgeWorker.Run(workerCtx)
	go service.NewTokenCleanupWorker(queries).Run(workerCtx)
	creditExpiryWorker := service.NewCreditExpiryWorker(pool, queries, notificationService, emailSender, auditLogger, cfgHolder)
	go creditExpiryWorker.Run(workerCtx)

	// Initialize GDPR account deletion service.
	var gdprAuditPool interface{}
	if cfg.AuditDatabaseURL != "" {
		auditPoolCfg, err := pgxpool.ParseConfig(cfg.AuditDatabaseURL)
		if err == nil {
			auditPoolCfg.MaxConns = 2
			auditPoolCfg.MinConns = 1
			ap, err := pgxpool.NewWithConfig(ctx, auditPoolCfg)
			if err == nil {
				defer ap.Close()
				gdprAuditPool = ap
				slog.Info("GDPR: connected to audit database for anonymisation")
			}
		}
	}
	accountDeletionService := gdpr.NewAccountDeletionService(
		queries, storageProvider, auditLogger, gdprAuditPool,
	)
	defer accountDeletionService.Close()

	// reCAPTCHA verification service.
	recaptchaService := service.NewRecaptchaService()

	// Initialize handler layer.
	healthHandler := handler.NewHealthHandler(pool)
	authHandler := handler.NewAuthHandler(authService, recaptchaService)
	authConfigHandler := handler.NewAuthConfigHandler(recaptchaService, handler.ProviderAvailability{
		GoogleAuth: cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "",
		GitHubAuth: cfg.GitHubClientID != "" && cfg.GitHubClientSecret != "",
		GDrive:     cfg.GDriveClientID != "" && cfg.GDriveClientSecret != "",
		Dropbox:    cfg.DropboxAppKey != "" && cfg.DropboxAppSecret != "",
	}, handler.FeatureAvailability{
		UserPromptsEnabled: extCfg.UserPromptsEnabled(),
		// Live lookup, not a snapshot: the flag must follow config hot-reloads
		// so it stays consistent with the feedback handler (which reads the
		// holder per request).
		FeedbackEnabled: cfgHolder.FeedbackEnabled,
	})
	registrar, oauthFlow, passwordResetter, emailVerifier, loginVerifier := wireAuthHandlers(authDeps{
		cfg:                cfg,
		pool:               pool,
		queries:            queries,
		tokenManager:       tokenManager,
		refreshTokenTTL:    refreshTokenTTL,
		emailSender:        emailSender,
		vault:              v,
		creditExpiryMonths: creditExpiryMonths,
		authService:        authService,
		recaptchaService:   recaptchaService,
	})
	profileHandler := handler.NewProfileHandler(profileService, profileSummaryPolishService)
	experienceHandler := handler.NewExperienceHandler(experienceService, experiencePolishService)
	accomplishmentHandler := handler.NewAccomplishmentHandler(accomplishmentService, accomplishmentPolishService)
	skillHandler := handler.NewSkillHandler(skillService)
	educationHandler := handler.NewEducationHandler(educationService, educationPolishService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)
	aiProviderHandler := handler.NewAIProviderHandler(aiProviderService)
	promptTemplateHandler := handler.NewPromptTemplateHandler(promptTemplateService, extCfg.UserPromptsEnabled())
	jobApplicationHandler := handler.NewJobApplicationHandler(jobApplicationService)
	cvGenerationHandler := handler.NewCVGenerationHandler(cvGenerationService)
	creditHandler := handler.NewCreditHandler(creditService)
	cvTemplateHandler := handler.NewCVTemplateHandler(cvTemplateService, pdfRenderer)
	cvImportHandler := handler.NewCVImportHandler(cvImportService)
	billingHandler := handler.NewBillingHandler(billingProvider)
	storageHandler := handler.NewStorageHandler(storageProvider, storageConnector, exportService, importService, auditLogger, syncService, cfg.FrontendURL, cfg.JWTSecret)
	vaultHandler := handler.NewVaultHandler(v, queries, syncService)
	accountHandler := handler.NewAccountHandler(accountDeletionService)
	coverLetterHandler := handler.NewCoverLetterHandler(coverLetterService)
	suggestionsHandler := handler.NewSuggestionsHandler(suggestionsService)
	experienceDetailHandler := handler.NewExperienceDetailHandler(experienceDetailService, experienceDetailSuggestionsService)
	customSectionHandler := handler.NewCustomSectionHandler(customSectionService, customSectionGrammarService, customSectionPolishService)
	notificationHandler := handler.NewNotificationHandler(notificationService)
	cvPreferencesHandler := handler.NewCVPreferencesHandler(queries)
	feedbackSubmitter := wireFeedbackSubmitter(cfgHolder, emailSender, rateLimiter)
	experienceLinks := wireExperienceLinks(experienceLinkDeps{
		WorkerCtx:       workerCtx,
		Pool:            pool,
		Queries:         queries,
		Encryptor:       encryptor,
		Config:          cfgHolder,
		RateLimiter:     rateLimiter,
		AuditLogger:     auditLogger,
		CVTemplates:     cvTemplateService,
		CVGeneration:    cvGenerationService,
		JobApplications: jobApplicationService,
	})
	serverHandler := handler.NewServerHandler(healthHandler, authHandler, authConfigHandler, registrar, oauthFlow, passwordResetter, emailVerifier, loginVerifier, profileHandler, experienceHandler, accomplishmentHandler, skillHandler, educationHandler, dashboardHandler, aiProviderHandler, promptTemplateHandler, jobApplicationHandler, cvGenerationHandler, creditHandler, cvTemplateHandler, cvImportHandler, billingHandler, storageHandler, accountHandler, coverLetterHandler, suggestionsHandler, experienceDetailHandler, customSectionHandler, notificationHandler, cvPreferencesHandler, vaultHandler, feedbackSubmitter, experienceLinks.API)

	// Create Echo server with middleware pipeline.
	e := server.New(cfg, tokenManager, rateLimiter, v, queries)

	// Register all routes via the generated OpenAPI route registration.
	// This registers health, auth, and all future endpoints.
	api.RegisterHandlers(e, serverHandler)

	// Register storage OAuth callback routes. These are browser redirects from
	// Google/Dropbox after the user grants consent, so they live outside the
	// OpenAPI spec — they are not JSON API endpoints.
	e.GET("/api/v1/storage/oauth/:provider/callback", storageHandler.StorageOAuthCallback)

	// Register template sync status route.
	templateSyncHandler := handler.NewTemplateSyncHandler(templateSyncSvc)
	e.GET("/api/v1/system/template-sync-status", templateSyncHandler.GetStatus)

	// Register the public full experience page (enterprise; no-op in OSS). It
	// serves HTML, not JSON, so it lives outside the OpenAPI spec.
	experienceLinks.RegisterRoutes(e)

	// Register platform admin API routes.
	platformRouter := platform.NewRouter(queries, tokenManager, platform.Config{
		IPWhitelist:         cfg.PlatformIPWhitelist,
		RefreshTokenTTL:     refreshTokenTTL,
		RateLimiter:         rateLimiter,
		PlatformCORSOrigin:  cfg.PlatformCORSOrigin,
		AuditDatabaseURL:    cfg.AuditDatabaseURL,
		FrontendURL:         cfg.FrontendURL,
		Encryptor:           encryptor,
		TemplatesRepoURL:    cfg.TemplatesRepoURL,
		TemplatesRepoPath:   cfg.TemplatesRepoPath,
		TemplatesRepoBranch: cfg.TemplatesRepoBranch,
		ThumbnailGenerator:  thumbnailGenerator,
		AuditLogger:         auditLogger,
		EmailSender:         emailSender,
		DB:                  pool,
		CreditExpiryMonths:  creditExpiryMonths,
		CronJobs:            append([]jobs.Reporter{creditExpiryWorker}, experienceLinks.Jobs...),
	})
	platformGroup := e.Group("/platform/api/v1")
	platformRouter.Register(platformGroup)

	// Generate thumbnails for existing templates that don't have one (background, non-blocking).
	go func() {
		thumbCtx, thumbCancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer thumbCancel()
		if err := thumbnailGenerator.GenerateAllMissing(thumbCtx); err != nil {
			slog.Warn("failed to generate missing template thumbnails on startup",
				slog.String("error", err.Error()),
			)
		}
	}()

	// Start HTTP server.
	addr := fmt.Sprintf(":%d", cfg.Port)
	go func() {
		slog.Info("HTTP server listening", slog.String("addr", addr))
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server error", slog.String("error", err.Error()))
		}
	}()

	// Graceful shutdown on SIGTERM/SIGINT.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	sig := <-quit

	slog.Info("shutting down", slog.String("signal", sig.String()))

	// Give in-flight requests 30 seconds to complete.
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := e.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}

	slog.Info("server stopped gracefully")
	return nil
}

// placeholderEncryptionKeys are the sample master keys that ship in the
// compose files and .env examples. Data encrypted with one of them is readable
// by anyone with the repository, so a deployment still using one is warned on
// every start.
var placeholderEncryptionKeys = []string{
	"local-test-key-change-in-prod!!!",
	"dev-only-insecure-key-change-me!!",
}

// warnIfPlaceholderEncryptionKey logs loudly when the configured master key is
// one of the published sample values.
func warnIfPlaceholderEncryptionKey(key string) {
	for _, placeholder := range placeholderEncryptionKeys {
		if key == placeholder {
			slog.Warn("FLAIRCV_ENCRYPTION_MASTER_KEY is a published sample value — anyone with the repository can decrypt stored keys and PII; set a unique secret before storing real data")
			return
		}
	}
}

// warnIfOwnKeysRemainWhileBYOKDisabled tells the operator when users still
// have their own provider key stored on a deployment that no longer offers
// bring-your-own-key. Those keys stay encrypted at rest and are still used for
// generation until each user removes them or the operator clears them.
func warnIfOwnKeysRemainWhileBYOKDisabled(ctx context.Context, aiProviderService *service.AIProviderService) {
	if aiProviderService.BYOKEnabled() {
		return
	}
	count, err := aiProviderService.CountUsersWithOwnKey(ctx)
	if err != nil {
		slog.Warn("could not count users with their own AI key", slog.String("error", err.Error()))
		return
	}
	if count > 0 {
		slog.Warn("bring-your-own-key is disabled but users still have their own AI key stored",
			slog.Int64("users", count),
		)
	}
}
