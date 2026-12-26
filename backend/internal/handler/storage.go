// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/flaircv/flaircv/backend/internal/storage"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// StorageHandler implements the storage methods of api.ServerInterface.
type StorageHandler struct {
	storageProvider storage.StorageProvider
	connector       storage.Connector
	exportService   *service.ExportService
	importService   *service.ImportService
	auditLogger     audit.Logger
	// userProviders resolves the caller's own cloud backend. Nil in OSS, and
	// nil-safe: resolveUserProvider falls back to storageProvider.
	userProviders UserProviderResolver
	frontendURL   string
	// stateSecret verifies the OAuth state on the unauthenticated callback.
	stateSecret string
}

// NewStorageHandler creates a new storage handler.
func NewStorageHandler(storageProvider storage.StorageProvider, connector storage.Connector, exportService *service.ExportService, importService *service.ImportService, auditLogger audit.Logger, userProviders UserProviderResolver, frontendURL string, stateSecret string) *StorageHandler {
	return &StorageHandler{
		storageProvider: storageProvider,
		connector:       connector,
		exportService:   exportService,
		importService:   importService,
		auditLogger:     auditLogger,
		userProviders:   userProviders,
		frontendURL:     frontendURL,
		stateSecret:     stateSecret,
	}
}

// recordAudit logs a data-portability event, fire-and-forget.
//
// Export and import are the GDPR data-portability path: export is how a data
// subject access request is satisfied, and import is a bulk write over the same
// account. Neither left any trace, so there was no way to answer "when did this
// account's data leave the system, and who asked for it" — which is a
// compliance gap as much as an operational one, and the audit log is where
// every comparable action already goes.
func (h *StorageHandler) recordAudit(c echo.Context, userID uuid.UUID, action string, metadata map[string]interface{}) {
	if h.auditLogger == nil {
		return
	}

	_ = h.auditLogger.Log(c.Request().Context(), audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		EventType:    "storage",
		Action:       action,
		ResourceType: "user",
		ResourceID:   userID,
		IPAddress:    c.RealIP(),
		UserAgent:    c.Request().UserAgent(),
		Metadata:     metadata,
		CreatedAt:    time.Now().UTC(),
	})
}

// GetStorageStatus handles GET /api/v1/storage/status.
func (h *StorageHandler) GetStorageStatus(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	// Query the user's actual storage provider setting from the database.
	userInfo, err := h.connector.GetUserStorageInfo(c.Request().Context(), userID.String())
	if err != nil {
		slog.Warn("failed to get user storage info, using platform default",
			"user_id", userID.String(),
			"error", err.Error(),
		)
		userInfo = &storage.UserStorageInfo{Provider: "platform"}
	}

	providerName := userInfo.Provider
	if providerName == "" {
		providerName = "platform"
	}

	// Report on the user's own backend, not the platform's. A Drive user was
	// shown the platform provider's name, its base path, and a file count taken
	// from a directory that is not theirs — reliably zero.
	// The error chain stays in the log: it names internals ("parsing stored
	// tokens: unexpected end of JSON input") that mean nothing to the user and
	// map the server for anyone else. Same rule as the hydrate handler.
	provider, err := resolveUserProvider(c.Request().Context(), h.userProviders, h.storageProvider, userID)
	if err != nil {
		slog.Error("storage status: cannot resolve the user's provider",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
		return echo.NewHTTPError(http.StatusServiceUnavailable,
			"cannot reach your cloud storage")
	}

	info := provider.Info()

	// Count files in the user's storage namespace.
	var filesCount int
	files, listErr := provider.List(c.Request().Context(), userID.String(), "")
	if listErr == nil {
		filesCount = len(files)
	}

	basePath := info.BasePath
	if userInfo.FolderName != "" {
		basePath = userInfo.FolderName
	}

	var accountEmail *string
	if userInfo.AccountEmail != "" {
		accountEmail = &userInfo.AccountEmail
	}

	return c.JSON(http.StatusOK, api.StorageStatusResponse{
		Data: struct {
			AccountEmail *string `json:"account_email,omitempty"`
			Available    bool    `json:"available"`
			BasePath     *string `json:"base_path,omitempty"`
			FilesCount   *int    `json:"files_count,omitempty"`
			Provider     string  `json:"provider"`
		}{
			AccountEmail: accountEmail,
			Provider:     providerName,
			BasePath:     &basePath,
			Available:    info.Available,
			FilesCount:   &filesCount,
		},
	})
}

// ExportData handles POST /api/v1/storage/export.
// Exports all user data as a ZIP containing data.json (full profile, experiences,
// accomplishments, skills, education, applications), accomplishments.csv, skills.csv,
// and any stored files (PDFs, etc.).
func (h *StorageHandler) ExportData(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()

	// Export from the user's own storage. Without this a Drive user's cloud
	// files were simply absent from the archive they were told was a complete
	// export of their data.
	provider, err := resolveUserProvider(ctx, h.userProviders, h.storageProvider, userID)
	if err != nil {
		slog.Error("export: cannot resolve the user's provider",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
		return echo.NewHTTPError(http.StatusServiceUnavailable,
			"cannot reach your cloud storage")
	}

	// Generate the structured data export (JSON + CSVs).
	exportResult, err := h.exportService.GenerateExport(ctx, userID)
	if err != nil {
		slog.Error("generating data export",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
		return fmt.Errorf("generating data export: %w", err)
	}

	// Create a ZIP archive in memory.
	var buf bytes.Buffer
	zipWriter := zip.NewWriter(&buf)

	// Add the structured data files.
	for name, data := range map[string][]byte{
		"data.json":           exportResult.DataJSON,
		"accomplishments.csv": exportResult.AccomplishmentsCSV,
		"skills.csv":          exportResult.SkillsCSV,
	} {
		writer, createErr := zipWriter.Create(name)
		if createErr != nil {
			return fmt.Errorf("creating zip entry %s: %w", name, createErr)
		}
		if _, writeErr := writer.Write(data); writeErr != nil {
			return fmt.Errorf("writing zip entry %s: %w", name, writeErr)
		}
	}

	// Add stored files (PDFs, etc.) in a files/ subdirectory.
	files, listErr := provider.List(ctx, userID.String(), "")
	if listErr == nil {
		for _, filePath := range files {
			data, downloadErr := provider.Download(ctx, userID.String(), filePath)
			if downloadErr != nil {
				continue // Skip files that can't be read.
			}

			writer, createErr := zipWriter.Create("files/" + filePath)
			if createErr != nil {
				continue
			}

			if _, writeErr := writer.Write(data); writeErr != nil {
				continue
			}
		}
	}

	// Add a manifest file with export metadata.
	filesCount := 0
	if listErr == nil {
		filesCount = len(files)
	}
	manifest := map[string]interface{}{
		"user_id":     userID.String(),
		"files_count": filesCount,
		"provider":    provider.Info().Provider,
		"includes":    []string{"data.json", "accomplishments.csv", "skills.csv"},
	}
	manifestJSON, _ := json.MarshalIndent(manifest, "", "  ")
	if writer, createErr := zipWriter.Create("export-manifest.json"); createErr == nil {
		writer.Write(manifestJSON) //nolint:errcheck
	}

	if err := zipWriter.Close(); err != nil {
		return fmt.Errorf("closing zip archive: %w", err)
	}

	// Logged before the body is written: once c.Blob has run the response is on
	// its way to the user, and an export that reached them but left no record is
	// the case the audit trail exists for.
	h.recordAudit(c, userID, "storage.data_exported", map[string]interface{}{
		"files_count":   filesCount,
		"archive_bytes": buf.Len(),
		"provider":      provider.Info().Provider,
	})

	c.Response().Header().Set("Content-Type", "application/zip")
	c.Response().Header().Set("Content-Disposition", `attachment; filename="flaircv-export.zip"`)
	c.Response().Header().Set("Content-Length", fmt.Sprintf("%d", buf.Len()))

	return c.Blob(http.StatusOK, "application/zip", buf.Bytes())
}

// Decompression bounds for uploaded archives.
//
// The upload limit bounds the *compressed* size only, and DEFLATE reaches
// ratios past 1000:1 on repetitive input — a 50 MB upload within every existing
// limit expands to tens of gigabytes. The whole archive is read into memory, so
// that is an out-of-memory kill of the process, for every user, from one
// authenticated request. Nothing here bounded the expanded size at all.
//
// The declared UncompressedSize64 in the zip header is attacker-controlled, so
// it is only ever used as a cheap pre-check; the real enforcement is a
// LimitReader over the bytes actually produced.
const (
	// maxImportSize bounds the compressed upload.
	maxImportSize = 50 << 20 // 50 MB

	// maxImportEntries bounds how many members the archive may declare. A zip
	// can hold millions of empty entries and cost nothing to transmit.
	maxImportEntries = 2000

	// maxImportEntryBytes bounds a single member's expanded size.
	maxImportEntryBytes = 64 << 20 // 64 MB

	// maxImportTotalBytes bounds the whole archive's expanded size, so many
	// members that are each individually legal cannot add up to an OOM.
	maxImportTotalBytes = 256 << 20 // 256 MB
)

// There is deliberately no compression-ratio limit. It is the usual advice, but
// here it only adds false rejections: the absolute caps above already bound both
// the memory and the decompression work, and a high ratio is not by itself
// evidence of anything — an export whose data.json is mostly repeated field
// names, or a sparse image, compresses spectacularly well while being entirely
// legitimate. Rejecting a user's real backup is a worse outcome than expanding
// 64 MB of it.

// errImportTooLarge means the archive expands beyond what this endpoint will
// hold in memory.
var errImportTooLarge = errors.New("archive expands beyond the allowed size")

// zipBudget tracks the remaining decompression allowance across an archive.
type zipBudget struct{ remaining int64 }

// read returns the entry's contents, refusing anything that breaches a
// per-entry limit or what is left of the whole-archive allowance.
func (b *zipBudget) read(f *zip.File) ([]byte, error) {
	// Cheap rejection first, on the header's own claim. A member that admits to
	// being oversized never needs to be opened — but a member that does not
	// admit it is still caught below, which is the check that matters.
	if f.UncompressedSize64 > uint64(maxImportEntryBytes) {
		return nil, fmt.Errorf("%w: %q declares %d bytes", errImportTooLarge, f.Name, f.UncompressedSize64)
	}

	limit := int64(maxImportEntryBytes)
	if b.remaining < limit {
		limit = b.remaining
	}

	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	// Read one byte past the limit: if it arrives, the entry is over budget.
	// This is the enforcement that does not trust the header.
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: %q", errImportTooLarge, f.Name)
	}

	b.remaining -= int64(len(data))
	return data, nil
}

// extractImportFiles uploads the archive's files/ entries into the user's
// storage namespace and returns how many landed. It never fails the import —
// the database half has already committed by the time it runs — but neither is
// it silent: every entry it cannot extract, whether the provider would not
// resolve, the decompression budget ran out, or a read or upload failed, is
// recorded through counts.Skip so it reaches the response and the audit entry
// rather than only the server log. An earlier version logged and broke out of
// the loop, while its own comment claimed the files were "counted as skipped".
func extractImportFiles(
	ctx context.Context,
	provider storage.StorageProvider,
	providerErr error,
	userID uuid.UUID,
	files []*zip.File,
	budget *zipBudget,
	counts *service.ImportCounts,
) int {
	filesImported := 0
	budgetExhausted := false
	for _, f := range files {
		if len(f.Name) <= len("files/") || f.Name[:6] != "files/" {
			continue
		}
		storagePath := f.Name[6:] // strip "files/" prefix
		if providerErr != nil || budgetExhausted {
			counts.Skip(fmt.Sprintf("file %q", storagePath))
			continue
		}
		data, readErr := budget.read(f)
		if readErr != nil {
			counts.Skip(fmt.Sprintf("file %q", storagePath))
			// Running out of budget is not a per-file problem — every
			// remaining entry will fail the same way, so stop decompressing
			// and just count the rest.
			if errors.Is(readErr, errImportTooLarge) {
				slog.Warn("import: stopping file extraction, archive exceeds the decompression budget",
					"path", storagePath,
					"error", readErr.Error(),
				)
				budgetExhausted = true
			}
			continue
		}
		if uploadErr := provider.Upload(ctx, userID.String(), storagePath, data); uploadErr != nil {
			slog.Warn("import: failed to upload file",
				"path", storagePath,
				"error", uploadErr.Error(),
			)
			counts.Skip(fmt.Sprintf("file %q", storagePath))
			continue
		}
		filesImported++
	}
	return filesImported
}

// ImportData handles POST /api/v1/storage/import.
// Accepts a ZIP archive (from the export endpoint) via multipart form upload,
// extracts data.json, and imports the user's data.
func (h *StorageHandler) ImportData(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	// Read the uploaded file from the multipart form.
	file, err := c.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "missing file in request")
	}

	// Enforce a reasonable size limit (50 MB) on the compressed upload.
	if file.Size > maxImportSize {
		return echo.NewHTTPError(http.StatusBadRequest, "file exceeds maximum allowed size of 50 MB")
	}

	src, err := file.Open()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "cannot read uploaded file")
	}
	defer src.Close()

	// Read the entire file into memory for zip processing.
	fileBytes, err := io.ReadAll(src)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "cannot read uploaded file")
	}

	// Open the ZIP archive.
	zipReader, err := zip.NewReader(bytes.NewReader(fileBytes), int64(len(fileBytes)))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid ZIP archive")
	}

	if len(zipReader.File) > maxImportEntries {
		return echo.NewHTTPError(http.StatusBadRequest,
			fmt.Sprintf("archive contains more than %d entries", maxImportEntries))
	}

	// One allowance for the whole archive, shared by data.json and the files
	// loop below, so the two cannot each spend the full budget.
	budget := &zipBudget{remaining: maxImportTotalBytes}

	// Find and read data.json from the archive.
	var dataJSON []byte
	for _, f := range zipReader.File {
		if f.Name == "data.json" {
			dataJSON, err = budget.read(f)
			if err != nil {
				if errors.Is(err, errImportTooLarge) {
					return echo.NewHTTPError(http.StatusBadRequest, err.Error())
				}
				return echo.NewHTTPError(http.StatusBadRequest, "cannot read data.json from archive")
			}
			break
		}
	}

	if dataJSON == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "archive does not contain data.json")
	}

	// Process the import.
	ctx := c.Request().Context()
	counts, err := h.importService.ProcessImport(ctx, userID, dataJSON)
	if err != nil {
		slog.Error("processing data import",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
		return echo.NewHTTPError(http.StatusBadRequest, fmt.Sprintf("import failed: %s", err.Error()))
	}

	// Upload any files from the archive into the user's own storage namespace.
	//
	// A resolution failure here is not fatal: the database import above has
	// already committed, and refusing now would report a total failure for a
	// mostly-successful import. Every file that cannot be extracted — provider
	// unresolvable, budget exhausted, unreadable, upload failed — is counted
	// into the same Skipped/SkippedItems the record importers use, so it
	// reaches the response and the audit entry rather than only the server log.
	provider, providerErr := resolveUserProvider(ctx, h.userProviders, h.storageProvider, userID)
	if providerErr != nil {
		slog.Warn("import: cannot reach the user's storage; skipping file extraction",
			slog.String("user_id", userID.String()),
			slog.String("error", providerErr.Error()),
		)
	}

	filesImported := extractImportFiles(ctx, provider, providerErr, userID, zipReader.File, budget, counts)

	profileUpdated := counts.ProfileUpdated

	// The skip count matters here as much as the totals: a partial import is
	// currently only visible in the free-form response message, so without it
	// the audit trail would record a bulk write over the account as though it
	// had been complete.
	h.recordAudit(c, userID, "storage.data_imported", map[string]interface{}{
		"experiences":     counts.Experiences,
		"accomplishments": counts.Accomplishments,
		"skills":          counts.Skills,
		"education":       counts.Education,
		"applications":    counts.Applications,
		"generated_cvs":   counts.GeneratedCVs,
		"custom_sections": counts.CustomSections,
		"files":           filesImported,
		"profile_updated": profileUpdated,
		"skipped":         counts.Skipped,
		"skipped_items":   counts.SkippedItems,
	})

	// A partial import must not be reported as a complete one. Each import step
	// is best-effort by design, but the message said "Import complete" whatever
	// was skipped, which is what let C4 — every profile import failing against a
	// NOT NULL constraint — go unnoticed while the API returned 200.
	headline := "Import complete"
	if counts.Skipped > 0 {
		headline = fmt.Sprintf("Import finished with %d problem(s)", counts.Skipped)
	}

	message := fmt.Sprintf("%s: %d experiences, %d accomplishments, %d skills, %d education, %d custom sections, %d applications, %d generated CVs",
		headline, counts.Experiences, counts.Accomplishments, counts.Skills, counts.Education,
		counts.CustomSections, counts.Applications, counts.GeneratedCVs)
	if filesImported > 0 {
		message += fmt.Sprintf(", %d files", filesImported)
	}
	if counts.Skipped > 0 {
		message += ". Could not import: " + strings.Join(counts.SkippedItems, ", ")
		if counts.Skipped > len(counts.SkippedItems) {
			message += fmt.Sprintf(" and %d more", counts.Skipped-len(counts.SkippedItems))
		}
	}

	// Filled field by field rather than as one anonymous-struct literal, so a
	// field added to the schema does not force every existing one to be
	// restated here.
	var resp api.ImportDataResponse
	resp.Data.Message = message
	rc := &resp.Data.Counts
	rc.ProfileUpdated = &profileUpdated
	rc.Experiences = counts.Experiences
	rc.ExperienceDetails = &counts.ExperienceDetails
	rc.Accomplishments = counts.Accomplishments
	rc.Skills = counts.Skills
	rc.Education = counts.Education
	rc.Applications = counts.Applications
	rc.GeneratedCvs = &counts.GeneratedCVs
	rc.CustomSections = &counts.CustomSections
	rc.CustomSectionEntries = &counts.CustomEntries
	// The skip count is a field rather than only a sentence in `message`, so
	// the UI can render a partial import instead of parsing English.
	rc.Skipped = &counts.Skipped
	rc.SkippedItems = &counts.SkippedItems

	return c.JSON(http.StatusOK, resp)
}

// ConnectStorage handles POST /api/v1/storage/connect.
func (h *StorageHandler) ConnectStorage(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	var req api.ConnectStorageJSONRequestBody
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	result, err := h.connector.InitiateConnect(c.Request().Context(), userID.String(), string(req.Provider), req.FolderName)
	if err != nil {
		if errors.Is(err, storage.ErrNotAvailable) {
			return echo.NewHTTPError(http.StatusForbidden, "cloud storage is not available")
		}
		return echo.NewHTTPError(http.StatusBadRequest, "failed to connect storage provider")
	}

	return c.JSON(http.StatusOK, api.ConnectStorageResponse{
		Data: struct {
			AuthUrl  string `json:"auth_url"`
			Provider string `json:"provider"`
		}{
			AuthUrl:  result.AuthURL,
			Provider: result.Provider,
		},
	})
}

// DisconnectStorage handles POST /api/v1/storage/disconnect.
func (h *StorageHandler) DisconnectStorage(c echo.Context) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return err
	}

	if err := h.connector.Disconnect(c.Request().Context(), userID.String()); err != nil {
		if errors.Is(err, storage.ErrNotAvailable) {
			return echo.NewHTTPError(http.StatusForbidden, "cloud storage is not available")
		}
		// The user's rows have been purged, so the cloud blob is their only
		// copy — and releasing the token is what makes it unreachable. 409 with
		// the same vocabulary the storage guard uses, so the UI can offer
		// "restore first" rather than a generic failure.
		if errors.Is(err, storage.ErrHydrationRequired) {
			return echo.NewHTTPError(http.StatusConflict, "hydration_required: "+err.Error())
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to disconnect storage")
	}

	return c.JSON(http.StatusOK, api.DisconnectStorageResponse{
		Data: struct {
			Message  string `json:"message"`
			Provider string `json:"provider"`
		}{
			Provider: "platform",
			Message:  "Cloud storage disconnected. Files now stored locally/on platform.",
		},
	})
}

// oauthProviderToInternal maps the URL path provider name to the internal
// provider name used by the Connector and persisted in the database.
var oauthProviderToInternal = map[string]string{
	"google":  "gdrive",
	"dropbox": "dropbox",
}

// StorageOAuthCallback handles GET /api/v1/storage/oauth/:provider/callback.
// This is a browser redirect from the OAuth provider (Google/Dropbox) after the
// user grants consent. It exchanges the authorization code for tokens, persists
// them, and redirects the browser back to the frontend storage settings page.
func (h *StorageHandler) StorageOAuthCallback(c echo.Context) error {
	urlProvider := c.Param("provider")
	code := c.QueryParam("code")
	state := c.QueryParam("state") // state contains the userID

	// Map URL provider name ("google") to internal name ("gdrive").
	provider, ok := oauthProviderToInternal[urlProvider]
	if !ok {
		return c.Redirect(http.StatusFound, h.storageRedirectURL("error", "unsupported provider"))
	}

	if code == "" || state == "" {
		errMsg := c.QueryParam("error")
		if errMsg == "" {
			errMsg = "missing code or state parameter"
		}
		slog.Warn("storage OAuth callback missing params",
			"provider", provider,
			"error", errMsg,
		)
		return c.Redirect(http.StatusFound, h.storageRedirectURL("error", errMsg))
	}

	// Decode userID and folderName from the state parameter.
	userID, folderName, err := storage.VerifyState(h.stateSecret, state)
	if err != nil {
		// A bad signature means someone tried to bind a cloud account to a user
		// they do not control, so log it loudly rather than as a routine error.
		slog.Warn("storage OAuth state failed verification",
			"provider", provider,
			"ip", c.RealIP(),
			"error", err.Error(),
		)
		return c.Redirect(http.StatusFound, h.storageRedirectURL("error", "invalid state parameter"))
	}

	if err := h.connector.CompleteConnect(c.Request().Context(), userID, provider, code, folderName); err != nil {
		if errors.Is(err, storage.ErrNotAvailable) {
			return c.Redirect(http.StatusFound, h.storageRedirectURL("error", "cloud storage is not available"))
		}
		slog.Error("storage OAuth code exchange failed",
			"provider", provider,
			"user_id", userID,
			"error", err.Error(),
		)
		return c.Redirect(http.StatusFound, h.storageRedirectURL("error", "failed to connect storage provider"))
	}

	slog.Info("storage provider connected",
		"provider", provider,
		"user_id", userID,
	)

	return c.Redirect(http.StatusFound, h.storageRedirectURL("success", provider))
}

// storageRedirectURL builds a frontend redirect URL for the storage settings page.
func (h *StorageHandler) storageRedirectURL(status string, value string) string {
	return fmt.Sprintf("%s/settings/storage?storage_%s=%s", h.frontendURL, status, url.QueryEscape(value))
}
