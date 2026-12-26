// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// CVTemplateItem represents a CV template for the list endpoint.
type CVTemplateItem struct {
	ID          string
	Name        string
	Description *string
	IsActive    bool
	SortOrder   int
	OwnerType   string
}

// TemplatePreviewResult is the output of previewing a CV template with dummy data.
type TemplatePreviewResult struct {
	Name        string
	Description string
	HTML        string // Fully rendered HTML (template executed with dummy CVData).
}

// ImportCVTemplateInput is the input for importing a user CV template from JSON.
type ImportCVTemplateInput struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	HtmlTemplate string `json:"html_template"`
}

// ExportCVTemplateOutput is the output for exporting a user CV template to JSON.
type ExportCVTemplateOutput struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	HtmlTemplate string `json:"html_template"`
}

// RenderResult is the output of rendering a CV with a template.
type RenderResult struct {
	HTML       string
	TemplateID string
}

// CVData is the normalized data structure passed to Go HTML templates.
// The AI-generated cv_content JSON is normalized into this shape.
// Section order in templates: Contact → Summary → Accomplishments → Experience → Education → Certifications → Custom Sections → Skills.
type CVData struct {
	Contact         ContactInfo
	I18n            CVI18n
	Summary         string
	Accomplishments []string
	Experience      []ExperienceEntry
	Skills          []SkillGroup
	Education       []EducationEntry
	Certifications  []CertificationEntry
	CustomSections  []CustomSectionBlock
}

// CVI18n holds localized template labels and document language metadata.
type CVI18n struct {
	Lang   string
	Labels map[string]string
	// SkillGroupNames are the user's own names for skill groups in this
	// language, by skill group key (see skillGroupKey). They win over the
	// automatic names.
	SkillGroupNames map[string]string
}

// CertificationEntry holds a single certification/license for template rendering.
type CertificationEntry struct {
	Name        string
	IssuingBody string
	DateRange   string
}

// CustomSectionBlock holds a custom section with its entries for template rendering.
type CustomSectionBlock struct {
	Title   string
	Entries []CustomSectionEntryView
}

// CustomSectionEntryView holds a single custom section entry for template rendering.
type CustomSectionEntryView struct {
	Title       string
	Subtitle    string
	Description string
	DateRange   string
	URL         string
}

// ContactInfo holds the contact section.
type ContactInfo struct {
	Name      string
	Title     string
	Email     string
	Phone     string
	Location  string
	LinkedIn  string
	GitHub    string
	Portfolio string
	PhotoURL  template.URL // public URL or base64 data URI — typed to bypass html/template sanitization
	PhotoCSS  template.CSS // computed inline CSS for photo container
	PhotoImg  template.CSS // computed inline CSS for the <img> element
}

// photoSettings is the JSON shape for photo styling options.
type photoSettings struct {
	Shape   string  `json:"shape"`
	Zoom    float64 `json:"zoom"`
	OffsetX float64 `json:"offsetX"`
	OffsetY float64 `json:"offsetY"`
	Filter  string  `json:"filter"`
	Size    string  `json:"size"`
}

// fetchPhotoAsDataURI downloads a photo URL and returns a base64 data URI.
// This is used to inline the photo into the rendered HTML so that headless
// Chrome (chromedp) can render it in PDF without needing network access.
// Returns the original URL unchanged if the fetch fails for any reason.
func fetchPhotoAsDataURI(ctx context.Context, photoURL string) string {
	// Only fetch HTTP(S) URLs; if it's already a data URI, return as-is.
	parsed, err := url.Parse(photoURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return photoURL
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, photoURL, nil)
	if err != nil {
		slog.Warn("photo inline: failed to create request", slog.String("url", photoURL), slog.String("error", err.Error()))
		return photoURL
	}
	req.Header.Set("User-Agent", "FlairCV/1.0")

	resp, err := client.Do(req)
	if err != nil {
		slog.Warn("photo inline: failed to fetch", slog.String("url", photoURL), slog.String("error", err.Error()))
		return photoURL
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Warn("photo inline: non-200 status", slog.String("url", photoURL), slog.Int("status", resp.StatusCode))
		return photoURL
	}

	// Cap at 10 MB to avoid memory issues.
	const maxBytes = 10 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	if err != nil {
		slog.Warn("photo inline: failed to read body", slog.String("url", photoURL), slog.String("error", err.Error()))
		return photoURL
	}

	// Determine MIME type from Content-Type header, fallback to image/jpeg.
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" || !strings.HasPrefix(contentType, "image/") {
		contentType = "image/jpeg"
	}
	// Strip parameters (e.g., "image/jpeg; charset=utf-8" -> "image/jpeg").
	if idx := strings.Index(contentType, ";"); idx > 0 {
		contentType = strings.TrimSpace(contentType[:idx])
	}

	encoded := base64.StdEncoding.EncodeToString(body)
	return fmt.Sprintf("data:%s;base64,%s", contentType, encoded)
}

// computePhotoCSS converts raw photo_settings JSON into inline CSS strings
// for the container div and the img element. Returns (containerCSS, imgCSS).
func computePhotoCSS(settingsJSON []byte) (string, string) {
	var s photoSettings
	if len(settingsJSON) > 0 {
		_ = json.Unmarshal(settingsJSON, &s)
	}

	// Defaults.
	if s.Shape == "" {
		s.Shape = "circle"
	}
	if s.Zoom == 0 {
		s.Zoom = 1
	}
	if s.Filter == "" {
		s.Filter = "none"
	}
	if s.Size == "" {
		s.Size = "medium"
	}

	// Container dimensions from size.
	var dim string
	switch s.Size {
	case "small":
		dim = "width:60px;height:60px;"
	case "large":
		dim = "width:120px;height:120px;"
	default:
		dim = "width:90px;height:90px;"
	}

	// Shape.
	var radius string
	switch s.Shape {
	case "rounded":
		radius = "border-radius:8px;"
	case "square":
		radius = "border-radius:0;"
	default:
		radius = "border-radius:50%;"
	}

	containerCSS := dim + radius + "overflow:hidden;flex-shrink:0;"

	// Image CSS — fill container, apply zoom/position/filter.
	imgParts := []string{"display:block;width:100%;height:100%;object-fit:cover;"}

	// Zoom via transform.
	if s.Zoom > 1 {
		imgParts = append(imgParts, fmt.Sprintf("transform:scale(%.2f);", s.Zoom))
	}

	// Position offset: map -50..50 to 0%..100%.
	objX := 50 + s.OffsetX
	objY := 50 + s.OffsetY
	if s.OffsetX != 0 || s.OffsetY != 0 {
		imgParts = append(imgParts, fmt.Sprintf("object-position:%.0f%% %.0f%%;", objX, objY))
	}

	// CSS filter.
	switch s.Filter {
	case "grayscale":
		imgParts = append(imgParts, "filter:grayscale(100%);")
	case "sepia":
		imgParts = append(imgParts, "filter:sepia(80%);")
	case "high-contrast":
		imgParts = append(imgParts, "filter:contrast(130%) saturate(120%);")
	}

	return containerCSS, strings.Join(imgParts, "")
}

// ExperienceEntry holds a single work experience.
type ExperienceEntry struct {
	Title       string
	Company     string
	Location    string
	DateRange   string
	Description string
	Bullets     []string
}

// SkillGroup holds a group of skills by category.
type SkillGroup struct {
	Category string
	Items    string
}

// EducationEntry holds a single education entry.
type EducationEntry struct {
	Degree      string
	Institution string
	DateRange   string
	Details     string
}

// CVTemplateService handles CV template listing and rendering.
type CVTemplateService struct {
	queries            *repository.Queries
	encryptor          *crypto.Encryptor
	thumbnailGenerator *ThumbnailGenerator
	decorator          CVDecorator
}

// NewCVTemplateService creates a new CV template service.
func NewCVTemplateService(queries *repository.Queries, encryptor *crypto.Encryptor, thumbnailGenerator *ThumbnailGenerator) *CVTemplateService {
	return &CVTemplateService{queries: queries, encryptor: encryptor, thumbnailGenerator: thumbnailGenerator, decorator: noopCVDecorator{}}
}

// SetDecorator installs the edition's CV decorator. Called once at startup.
func (s *CVTemplateService) SetDecorator(d CVDecorator) {
	if d != nil {
		s.decorator = d
	}
}

// ResolveUserI18n returns the template labels in the user's CV output
// language, the same labels RenderCV uses.
func (s *CVTemplateService) ResolveUserI18n(ctx context.Context, userID uuid.UUID) CVI18n {
	profileRow, err := s.queries.GetProfileByUserID(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return s.resolveTemplateI18n(ctx, userID, normalizedLanguage{Code: "en", Label: "English"})
	}
	return s.resolveTemplateI18n(ctx, userID, resolveOutputLanguageFromProfileRow(profileRow))
}

// ListTemplates returns all CV templates visible to a user.
// Includes default + platform + user's own templates.
func (s *CVTemplateService) ListTemplates(ctx context.Context, userID uuid.UUID) ([]CVTemplateItem, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	rows, err := s.queries.ListCVTemplatesForUser(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing cv templates: %w", err)
	}

	items := make([]CVTemplateItem, 0, len(rows))
	for _, row := range rows {
		item := CVTemplateItem{
			ID:        row.ID,
			Name:      row.Name,
			IsActive:  row.IsActive,
			SortOrder: int(row.SortOrder),
			OwnerType: row.OwnerType,
		}
		if row.Description.Valid {
			item.Description = &row.Description.String
		}
		items = append(items, item)
	}

	return items, nil
}

// ImportTemplate imports a user CV template from a JSON payload.
func (s *CVTemplateService) ImportTemplate(ctx context.Context, userID uuid.UUID, input ImportCVTemplateInput) (*CVTemplateItem, error) {
	// Validate input.
	if strings.TrimSpace(input.Name) == "" {
		return nil, fmt.Errorf("%w: name is required", domain.ErrValidation)
	}
	if strings.TrimSpace(input.HtmlTemplate) == "" {
		return nil, fmt.Errorf("%w: html_template is required", domain.ErrValidation)
	}

	// Validate that the template parses as valid Go html/template.
	if _, err := template.New("validate").Parse(input.HtmlTemplate); err != nil {
		return nil, fmt.Errorf("%w: invalid html_template: %s", domain.ErrValidation, err.Error())
	}

	id := uuid.New().String()
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	desc := pgtype.Text{}
	if input.Description != "" {
		desc = pgtype.Text{String: input.Description, Valid: true}
	}

	row, err := s.queries.CreateUserCVTemplate(ctx, repository.CreateUserCVTemplateParams{
		ID:           id,
		Name:         input.Name,
		Description:  desc,
		HtmlTemplate: input.HtmlTemplate,
		UserID:       pgUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("creating user cv template: %w", err)
	}

	item := &CVTemplateItem{
		ID:        row.ID,
		Name:      row.Name,
		IsActive:  row.IsActive,
		SortOrder: int(row.SortOrder),
		OwnerType: row.OwnerType,
	}
	if row.Description.Valid {
		item.Description = &row.Description.String
	}

	// Generate thumbnail in the background (non-blocking).
	if s.thumbnailGenerator != nil {
		go func() {
			bgCtx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			if _, err := s.thumbnailGenerator.GenerateAndStore(bgCtx, row.ID, input.HtmlTemplate); err != nil {
				slog.Warn("failed to generate thumbnail for imported template",
					slog.String("template_id", row.ID),
					slog.String("error", err.Error()),
				)
			}
		}()
	}

	return item, nil
}

// ExportTemplate exports a user-owned CV template as JSON.
// Only the owning user can export their templates.
func (s *CVTemplateService) ExportTemplate(ctx context.Context, userID uuid.UUID, templateID string) (*ExportCVTemplateOutput, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetUserCVTemplateByID(ctx, repository.GetUserCVTemplateByIDParams{
		ID:     templateID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: template not found or not owned by user", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading user cv template: %w", err)
	}

	output := &ExportCVTemplateOutput{
		Name:         row.Name,
		HtmlTemplate: row.HtmlTemplate,
	}
	if row.Description.Valid {
		output.Description = row.Description.String
	}

	return output, nil
}

// GetThumbnailPNG returns the raw PNG bytes for a template thumbnail.
// The thumbnail is stored as a base64 data URI; this decodes it.
func (s *CVTemplateService) GetThumbnailPNG(ctx context.Context, userID uuid.UUID, templateID string) ([]byte, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	thumbText, err := s.queries.GetCVTemplateThumbnailForUser(ctx, repository.GetCVTemplateThumbnailForUserParams{
		ID:     templateID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: template not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading thumbnail: %w", err)
	}

	if !thumbText.Valid || thumbText.String == "" {
		return nil, fmt.Errorf("%w: no thumbnail available for this template", domain.ErrNotFound)
	}

	// Strip the "data:image/png;base64," prefix.
	const prefix = "data:image/png;base64,"
	b64 := thumbText.String
	if strings.HasPrefix(b64, prefix) {
		b64 = b64[len(prefix):]
	}

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("decoding thumbnail base64: %w", err)
	}

	return data, nil
}

// PreviewTemplate renders a template with dummy CV data and returns the result.
// Works for all template types (default, platform, user-owned).
func (s *CVTemplateService) PreviewTemplate(ctx context.Context, userID uuid.UUID, templateID string) (*TemplatePreviewResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetCVTemplatePreviewForUser(ctx, repository.GetCVTemplatePreviewForUserParams{
		ID:     templateID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: template not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading template for preview: %w", err)
	}

	// Parse and execute the Go template with dummy data.
	tmpl, err := template.New("preview").Parse(row.HtmlTemplate)
	if err != nil {
		return nil, fmt.Errorf("parsing template for preview: %w", err)
	}

	data := dummyCVData()
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("executing template for preview: %w", err)
	}

	result := &TemplatePreviewResult{
		Name: row.Name,
		HTML: buf.String(),
	}
	if row.Description.Valid {
		result.Description = row.Description.String
	}

	return result, nil
}

// DeleteTemplate deletes a user-owned CV template.
// Only the owning user can delete their templates.
func (s *CVTemplateService) DeleteTemplate(ctx context.Context, userID uuid.UUID, templateID string) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	affected, err := s.queries.DeleteUserCVTemplate(ctx, repository.DeleteUserCVTemplateParams{
		ID:     templateID,
		UserID: pgUserID,
	})
	if err != nil {
		return fmt.Errorf("deleting user cv template: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: template not found or not owned by user", domain.ErrNotFound)
	}

	return nil
}

// RenderCV renders a generated CV using the specified template.
// It loads the generated CV record, normalizes cv_content into CVData,
// executes the Go HTML template, and stores the result.
func (s *CVTemplateService) RenderCV(ctx context.Context, userID uuid.UUID, jobID uuid.UUID, templateID string) (*RenderResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}

	// Load the generated CV.
	cv, err := s.queries.GetGeneratedCVByJobID(ctx, repository.GetGeneratedCVByJobIDParams{
		JobApplicationID: pgJobID,
		UserID:           pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: no generated CV found for this job", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading generated cv: %w", err)
	}

	// Load the template.
	tmpl, err := s.queries.GetCVTemplateByID(ctx, templateID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: template '%s' not found", domain.ErrNotFound, templateID)
		}
		return nil, fmt.Errorf("loading cv template: %w", err)
	}

	// Parse the cv_content JSONB into a generic map.
	var rawContent map[string]interface{}
	if err := json.Unmarshal(cv.CvContent, &rawContent); err != nil {
		return nil, fmt.Errorf("%w: cv_content is not valid JSON", domain.ErrValidation)
	}

	// Normalize into CVData.
	cvData := normalizeCVContent(rawContent)
	cvData.I18n = s.resolveTemplateI18n(ctx, userID, normalizedLanguage{Code: "en", Label: "English"})

	// Overlay contact info from the user profile (authoritative source).
	// The AI JSON may or may not include contact — always prefer the profile.
	profileRow, err := s.queries.GetProfileByUserID(ctx, pgUserID)
	if err == nil {
		cvData.I18n = s.resolveTemplateI18n(ctx, userID, resolveOutputLanguageFromProfileRow(profileRow))
		if len(profileRow.EncryptedName) > 0 {
			if name, err := s.encryptor.Decrypt(profileRow.EncryptedName, userID); err == nil {
				cvData.Contact.Name = name
			}
		}
		if profileRow.Email != "" {
			cvData.Contact.Email = profileRow.Email
		}
		if len(profileRow.EncryptedPhone) > 0 {
			if phone, err := s.encryptor.Decrypt(profileRow.EncryptedPhone, userID); err == nil {
				cvData.Contact.Phone = phone
			}
		}
		if len(profileRow.EncryptedAddress) > 0 {
			if addr, err := s.encryptor.Decrypt(profileRow.EncryptedAddress, userID); err == nil {
				cvData.Contact.Location = addr
			}
		}
		if profileRow.LinkedinUrl.Valid {
			cvData.Contact.LinkedIn = profileRow.LinkedinUrl.String
		}
		if profileRow.GithubUrl.Valid {
			cvData.Contact.GitHub = profileRow.GithubUrl.String
		}
		if profileRow.PortfolioUrl.Valid {
			cvData.Contact.Portfolio = profileRow.PortfolioUrl.String
		}
		if profileRow.PhotoUrl.Valid && profileRow.PhotoUrl.String != "" {
			// Inline the photo as a base64 data URI so that headless Chrome
			// can render it in PDF exports without external network access.
			cvData.Contact.PhotoURL = template.URL(fetchPhotoAsDataURI(ctx, profileRow.PhotoUrl.String))
			containerCSS, imgCSS := computePhotoCSS(profileRow.PhotoSettings)
			cvData.Contact.PhotoCSS = template.CSS(containerCSS)
			cvData.Contact.PhotoImg = template.CSS(imgCSS)
		}
	}
	// If no profile found (ErrNoRows), continue with whatever the AI provided.

	applyLocalizationToCVData(&cvData)

	// Execute the Go html/template.
	goTmpl, err := template.New("cv").Parse(tmpl.HtmlTemplate)
	if err != nil {
		return nil, fmt.Errorf("parsing template '%s': %w", templateID, err)
	}

	var buf bytes.Buffer
	if err := goTmpl.Execute(&buf, cvData); err != nil {
		return nil, fmt.Errorf("executing template '%s': %w", templateID, err)
	}

	html := buf.String()

	// Store the rendered HTML on the generated CV record.
	if err := s.queries.UpdateGeneratedCVHtml(ctx, repository.UpdateGeneratedCVHtmlParams{
		ID:         cv.ID,
		UserID:     pgUserID,
		CvHtml:     pgtype.Text{String: html, Valid: true},
		TemplateID: templateID,
	}); err != nil {
		return nil, fmt.Errorf("storing rendered html: %w", err)
	}

	cvID := uuidFromPgtype(cv.ID)
	s.decorator.AfterRender(ctx, userID, jobID, cvID, cvData.I18n)

	return &RenderResult{
		HTML:       s.decorator.Decorate(ctx, userID, cvID, html),
		TemplateID: templateID,
	}, nil
}

// GetCVData loads and normalizes the CV data for a generated CV.
// This returns the structured CVData (with profile contact overlay) that can
// be used by renderers (HTML template, etc.).
func (s *CVTemplateService) GetCVData(ctx context.Context, userID uuid.UUID, jobID uuid.UUID) (*CVData, uuid.UUID, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}

	cv, err := s.queries.GetGeneratedCVByJobID(ctx, repository.GetGeneratedCVByJobIDParams{
		JobApplicationID: pgJobID,
		UserID:           pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, uuid.Nil, fmt.Errorf("%w: no generated CV found for this job", domain.ErrNotFound)
		}
		return nil, uuid.Nil, fmt.Errorf("loading generated cv: %w", err)
	}

	var rawContent map[string]interface{}
	if err := json.Unmarshal(cv.CvContent, &rawContent); err != nil {
		return nil, uuid.Nil, fmt.Errorf("%w: cv_content is not valid JSON", domain.ErrValidation)
	}

	cvData := normalizeCVContent(rawContent)

	// Overlay contact info from the user profile (authoritative source).
	profileRow, err := s.queries.GetProfileByUserID(ctx, pgUserID)
	if err == nil {
		if len(profileRow.EncryptedName) > 0 {
			if name, decErr := s.encryptor.Decrypt(profileRow.EncryptedName, userID); decErr == nil {
				cvData.Contact.Name = name
			}
		}
		if profileRow.Email != "" {
			cvData.Contact.Email = profileRow.Email
		}
		if len(profileRow.EncryptedPhone) > 0 {
			if phone, decErr := s.encryptor.Decrypt(profileRow.EncryptedPhone, userID); decErr == nil {
				cvData.Contact.Phone = phone
			}
		}
		if len(profileRow.EncryptedAddress) > 0 {
			if addr, decErr := s.encryptor.Decrypt(profileRow.EncryptedAddress, userID); decErr == nil {
				cvData.Contact.Location = addr
			}
		}
		if profileRow.LinkedinUrl.Valid {
			cvData.Contact.LinkedIn = profileRow.LinkedinUrl.String
		}
		if profileRow.GithubUrl.Valid {
			cvData.Contact.GitHub = profileRow.GithubUrl.String
		}
		if profileRow.PortfolioUrl.Valid {
			cvData.Contact.Portfolio = profileRow.PortfolioUrl.String
		}
		if profileRow.PhotoUrl.Valid && profileRow.PhotoUrl.String != "" {
			cvData.Contact.PhotoURL = template.URL(fetchPhotoAsDataURI(ctx, profileRow.PhotoUrl.String))
			containerCSS, imgCSS := computePhotoCSS(profileRow.PhotoSettings)
			cvData.Contact.PhotoCSS = template.CSS(containerCSS)
			cvData.Contact.PhotoImg = template.CSS(imgCSS)
		}
	}

	return &cvData, uuidFromPgtype(cv.ID), nil
}

// RenderedHTMLResult holds the result of GetRenderedHTML.
type RenderedHTMLResult struct {
	HTML       string
	TemplateID string
	CVID       uuid.UUID
}

// GetRenderedHTML returns the already-rendered HTML for a generated CV.
// Returns empty HTML string if not yet rendered.
func (s *CVTemplateService) GetRenderedHTML(ctx context.Context, userID uuid.UUID, jobID uuid.UUID) (*RenderedHTMLResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}

	cv, err := s.queries.GetGeneratedCVByJobID(ctx, repository.GetGeneratedCVByJobIDParams{
		JobApplicationID: pgJobID,
		UserID:           pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: no generated CV found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading generated cv: %w", err)
	}

	result := &RenderedHTMLResult{
		TemplateID: cv.TemplateID,
		CVID:       uuidFromPgtype(cv.ID),
	}

	if cv.CvHtml.Valid && cv.CvHtml.String != "" {
		result.HTML = s.decorator.Decorate(ctx, userID, result.CVID, cv.CvHtml.String)
	}

	return result, nil
}

// normalizeCVContent converts the free-form AI JSON into a typed CVData struct.
// The AI may produce various JSON shapes — this function handles common variations.
func normalizeCVContent(raw map[string]interface{}) CVData {
	data := CVData{}

	// Contact section.
	if contact, ok := raw["contact"].(map[string]interface{}); ok {
		data.Contact = ContactInfo{
			Name:      getString(contact, "name"),
			Title:     getString(contact, "title"),
			Email:     getString(contact, "email"),
			Phone:     getString(contact, "phone"),
			Location:  getStringAny(contact, "location", "address"),
			LinkedIn:  getStringAny(contact, "linkedin", "linkedin_url"),
			GitHub:    getStringAny(contact, "github", "github_url"),
			Portfolio: getStringAny(contact, "portfolio", "portfolio_url", "website"),
			PhotoURL:  template.URL(getStringAny(contact, "photo_url", "photo")),
		}
	}

	// Summary section.
	if summary, ok := raw["summary"].(string); ok {
		data.Summary = summary
	} else if summary, ok := raw["professional_summary"].(string); ok {
		data.Summary = summary
	}

	// Accomplishments section — dedicated list of key achievements.
	if accomplishments, ok := raw["accomplishments"].([]interface{}); ok {
		for _, item := range accomplishments {
			if s, ok := item.(string); ok && s != "" {
				data.Accomplishments = append(data.Accomplishments, s)
			}
		}
	} else if accomplishments, ok := raw["key_accomplishments"].([]interface{}); ok {
		for _, item := range accomplishments {
			if s, ok := item.(string); ok && s != "" {
				data.Accomplishments = append(data.Accomplishments, s)
			}
		}
	}

	// Experience section — the AI may use "experience" or "work_experience".
	var experiences []interface{}
	if exp, ok := raw["experience"].([]interface{}); ok {
		experiences = exp
	} else if exp, ok := raw["work_experience"].([]interface{}); ok {
		experiences = exp
	}
	for _, exp := range experiences {
		if expMap, ok := exp.(map[string]interface{}); ok {
			entry := ExperienceEntry{
				Title:       getStringAny(expMap, "title", "job_title", "position", "role"),
				Company:     getStringAny(expMap, "company", "company_name", "organization"),
				Location:    getString(expMap, "location"),
				DateRange:   getStringAny(expMap, "date_range", "period"),
				Description: getStringAny(expMap, "description", "summary", "role_summary"),
			}

			// Build date_range from start_date/end_date — may be flat or nested under "dates".
			if entry.DateRange == "" {
				start := getStringAny(expMap, "start_date", "start")
				end := getStringAny(expMap, "end_date", "end")

				// Check for nested "dates" object: {"dates": {"start_date": "...", "end_date": "..."}}
				if start == "" {
					if datesObj, ok := expMap["dates"].(map[string]interface{}); ok {
						start = getStringAny(datesObj, "start_date", "start")
						end = getStringAny(datesObj, "end_date", "end")
					}
				}

				start = formatDateForCV(start)
				end = formatDateForCV(end)

				if start != "" {
					if end == "" {
						end = "Present"
					}
					entry.DateRange = start + " – " + end
				}
			} else {
				entry.DateRange = formatDateForCV(entry.DateRange)
			}

			// Bullets can be an array of strings or objects with "text" keys.
			entry.Bullets = extractBullets(expMap)

			data.Experience = append(data.Experience, entry)
		}
	}

	// Skills section.
	if skills, ok := raw["skills"].([]interface{}); ok {
		for _, skill := range skills {
			if skillMap, ok := skill.(map[string]interface{}); ok {
				group := SkillGroup{
					Category: cleanCategoryName(getStringAny(skillMap, "category", "name", "group")),
				}

				// Items can be a string, an array of strings, or an array of objects.
				if items, ok := skillMap["items"].(string); ok {
					group.Items = items
				} else if items, ok := skillMap["items"].([]interface{}); ok {
					strs := make([]string, 0, len(items))
					for _, item := range items {
						if s, ok := item.(string); ok {
							strs = append(strs, s)
						} else if m, ok := item.(map[string]interface{}); ok {
							strs = append(strs, getStringAny(m, "name", "skill"))
						}
					}
					group.Items = strings.Join(strs, ", ")
				} else if skills, ok := skillMap["skills"].([]interface{}); ok {
					strs := make([]string, 0, len(skills))
					for _, item := range skills {
						if s, ok := item.(string); ok {
							strs = append(strs, s)
						}
					}
					group.Items = strings.Join(strs, ", ")
				}

				if group.Category != "" || group.Items != "" {
					data.Skills = append(data.Skills, group)
				}
			} else if skillStr, ok := skill.(string); ok {
				// Simple string skills — group under "Skills".
				data.Skills = append(data.Skills, SkillGroup{
					Category: "Skills",
					Items:    skillStr,
				})
			}
		}
	} else if skills, ok := raw["skills"].(map[string]interface{}); ok {
		// Skills as a map of category → items.
		for cat, items := range skills {
			group := SkillGroup{Category: cleanCategoryName(cat)}
			if itemsStr, ok := items.(string); ok {
				group.Items = itemsStr
			} else if itemsArr, ok := items.([]interface{}); ok {
				strs := make([]string, 0, len(itemsArr))
				for _, item := range itemsArr {
					if s, ok := item.(string); ok {
						strs = append(strs, s)
					}
				}
				group.Items = strings.Join(strs, ", ")
			}
			data.Skills = append(data.Skills, group)
		}
	}

	// Education section.
	// Entries with is_certification=true are routed to Certifications instead (backward compat).
	if education, ok := raw["education"].([]interface{}); ok {
		for _, edu := range education {
			if eduMap, ok := edu.(map[string]interface{}); ok {
				// Check is_certification flag — entries with this flag go to Certifications.
				isCert := false
				if v, ok := eduMap["is_certification"].(bool); ok {
					isCert = v
				}
				if isCert {
					certEntry := CertificationEntry{
						Name:        getStringAny(eduMap, "degree", "name", "qualification"),
						IssuingBody: getStringAny(eduMap, "institution", "issuing_body", "school"),
					}
					certEntry.DateRange = getStringAny(eduMap, "date_range", "period", "year")
					if certEntry.DateRange == "" {
						start := formatDateForCV(getStringAny(eduMap, "start_date", "start"))
						end := formatDateForCV(getStringAny(eduMap, "end_date", "end"))
						if start != "" {
							if end != "" && end != start {
								certEntry.DateRange = start + " – " + end
							} else {
								certEntry.DateRange = start
							}
						} else if end != "" {
							certEntry.DateRange = end
						}
					} else {
						certEntry.DateRange = formatDateForCV(certEntry.DateRange)
					}
					if certEntry.Name != "" {
						data.Certifications = append(data.Certifications, certEntry)
					}
					continue
				}

				degree := getStringAny(eduMap, "degree", "qualification", "program")
				fieldOfStudy := getStringAny(eduMap, "field_of_study", "field")

				// If no degree but field_of_study exists, promote it to the degree line.
				if degree == "" && fieldOfStudy != "" {
					degree = fieldOfStudy
					fieldOfStudy = "" // consumed — don't duplicate in details
				}

				details := getStringAny(eduMap, "details", "description")
				// Append field_of_study to details if we have both degree and field.
				if fieldOfStudy != "" {
					if details != "" {
						details = fieldOfStudy + " | " + details
					} else {
						details = fieldOfStudy
					}
				}

				entry := EducationEntry{
					Degree:      degree,
					Institution: getStringAny(eduMap, "institution", "school", "university"),
					DateRange:   getStringAny(eduMap, "date_range", "period", "year"),
					Details:     details,
				}

				// Build date_range from start/end if not present — may be flat or nested under "dates".
				if entry.DateRange == "" {
					start := getStringAny(eduMap, "start_date", "start")
					end := getStringAny(eduMap, "end_date", "end")

					// Check for nested "dates" object.
					if start == "" {
						if datesObj, ok := eduMap["dates"].(map[string]interface{}); ok {
							start = getStringAny(datesObj, "start_date", "start")
							end = getStringAny(datesObj, "end_date", "end")
						}
					}

					start = formatDateForCV(start)
					end = formatDateForCV(end)

					if start != "" {
						if end != "" && end != start {
							entry.DateRange = start + " – " + end
						} else {
							// Single date (or start==end): show just the one value.
							entry.DateRange = start
						}
					} else if end != "" {
						entry.DateRange = end
					}
				} else {
					entry.DateRange = formatDateForCV(entry.DateRange)
				}

				// Append GPA if present.
				if gpa := getStringAny(eduMap, "gpa", "grade"); gpa != "" {
					if entry.Details != "" {
						entry.Details += " | GPA: " + gpa
					} else {
						entry.Details = "GPA: " + gpa
					}
				}

				data.Education = append(data.Education, entry)
			}
		}
	}

	// Certifications section — dedicated list of professional certifications/licenses.
	if certs, ok := raw["certifications"].([]interface{}); ok {
		for _, cert := range certs {
			if certMap, ok := cert.(map[string]interface{}); ok {
				entry := CertificationEntry{
					Name:        getStringAny(certMap, "name", "title", "credential"),
					IssuingBody: getStringAny(certMap, "issuing_body", "issuer", "organization", "institution"),
				}

				// Fold GPA/score into the title: "Certificat B2 (164)".
				if gpa := strings.TrimSpace(getStringAny(certMap, "gpa", "grade", "score")); gpa != "" && !strings.Contains(entry.Name, gpa) {
					entry.Name += " (" + gpa + ")"
				}

				// Date can be a single field or built from start/end.
				entry.DateRange = getStringAny(certMap, "date", "date_range", "year")
				if entry.DateRange == "" {
					start := formatDateForCV(getStringAny(certMap, "start_date", "start"))
					end := formatDateForCV(getStringAny(certMap, "end_date", "end"))
					if start != "" {
						if end != "" && end != start {
							entry.DateRange = start + " – " + end
						} else {
							entry.DateRange = start
						}
					} else if end != "" {
						entry.DateRange = end
					}
				} else {
					entry.DateRange = formatDateForCV(entry.DateRange)
				}

				if entry.Name != "" {
					data.Certifications = append(data.Certifications, entry)
				}
			}
		}
	}

	// Custom sections.
	if customSections, ok := raw["custom_sections"].([]interface{}); ok {
		for _, cs := range customSections {
			if csMap, ok := cs.(map[string]interface{}); ok {
				block := CustomSectionBlock{
					Title: getString(csMap, "title"),
				}

				if entries, ok := csMap["entries"].([]interface{}); ok {
					for _, e := range entries {
						if eMap, ok := e.(map[string]interface{}); ok {
							entryView := CustomSectionEntryView{
								Title:       getString(eMap, "title"),
								Subtitle:    getString(eMap, "subtitle"),
								Description: getString(eMap, "description"),
								URL:         getStringAny(eMap, "url", "link"),
							}

							// Build date range from start_date/end_date.
							start := formatDateForCV(getString(eMap, "start_date"))
							end := formatDateForCV(getString(eMap, "end_date"))
							if start != "" {
								if end != "" && end != start {
									entryView.DateRange = start + " – " + end
								} else {
									entryView.DateRange = start
								}
							} else if end != "" {
								entryView.DateRange = end
							}

							block.Entries = append(block.Entries, entryView)
						}
					}
				}

				if block.Title != "" {
					data.CustomSections = append(data.CustomSections, block)
				}
			}
		}
	}

	return data
}

// cleanCategoryName converts snake_case category names to human-readable Title Case.
// e.g. "ci_cd_tools" → "CI/CD Tools", "programming_languages" → "Programming Languages".
func cleanCategoryName(name string) string {
	if name == "" {
		return name
	}

	// If it contains no underscores and no all-lower multi-word, assume it's already clean.
	if !strings.Contains(name, "_") {
		return name
	}

	// Known abbreviation mappings for common snake_case skill categories.
	knownMappings := map[string]string{
		"ci_cd":        "CI/CD",
		"ci_cd_tools":  "CI/CD Tools",
		"ci_cd_devops": "CI/CD & DevOps",
		"devops":       "DevOps",
		"devops_tools": "DevOps Tools",
		"ai_ml":        "AI/ML",
		"api":          "API",
		"apis":         "APIs",
		"ui_ux":        "UI/UX",
		"css":          "CSS",
		"html_css":     "HTML/CSS",
		"aws":          "AWS",
		"gcp":          "GCP",
		"sql":          "SQL",
		"nosql":        "NoSQL",
	}

	// Check exact match first.
	lower := strings.ToLower(name)
	if mapped, ok := knownMappings[lower]; ok {
		return mapped
	}

	// Split on underscores and title-case each word.
	parts := strings.Split(name, "_")
	for i, part := range parts {
		lower := strings.ToLower(part)

		// Check if this part (or combination) is a known abbreviation.
		if mapped, ok := knownMappings[lower]; ok {
			parts[i] = mapped
		} else if isAcronym(lower) {
			parts[i] = strings.ToUpper(part)
		} else {
			// Title case: capitalize first letter.
			if len(part) > 0 {
				parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
			}
		}
	}

	return strings.Join(parts, " ")
}

// isAcronym returns true for common tech acronyms that should be fully uppercased.
func isAcronym(s string) bool {
	acronyms := map[string]bool{
		"ci": true, "cd": true, "ai": true, "ml": true, "api": true, "ui": true, "ux": true,
		"css": true, "html": true, "sql": true, "nosql": true, "aws": true, "gcp": true,
		"sre": true, "qa": true, "db": true, "iac": true, "sdk": true, "cli": true,
		"ide": true, "orm": true, "etl": true, "bi": true, "crm": true, "erp": true,
	}
	return acronyms[s]
}

// formatDateForCV normalises a date string for human-readable CV display.
//
//	"2020-01-01" with day=01 & month=01 → "2020" (year-only; AI padded it)
//	"2020-06-01" with day=01             → "Jun 2020" (month+year)
//	"2020-06-15"                          → "Jun 2020" (full date → month+year)
//	"Jun 2020" / "2020" / "Present"       → returned as-is
var isoDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func formatDateForCV(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}

	// Only attempt to parse ISO dates (YYYY-MM-DD).
	if !isoDateRe.MatchString(s) {
		return s // already human-readable
	}

	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return s
	}

	// If month and day are both 1, the original was almost certainly year-only.
	if t.Month() == time.January && t.Day() == 1 {
		return fmt.Sprintf("%d", t.Year())
	}

	// Otherwise show "Mon YYYY" (e.g. "Jun 2020").
	return t.Format("Jan 2006")
}

// extractBullets gets bullet points from various AI output formats.
func extractBullets(expMap map[string]interface{}) []string {
	// Try "bullets" key.
	for _, key := range []string{"bullets", "achievements", "highlights", "responsibilities", "accomplishments"} {
		if arr, ok := expMap[key].([]interface{}); ok {
			strs := make([]string, 0, len(arr))
			for _, item := range arr {
				if s, ok := item.(string); ok {
					strs = append(strs, s)
				} else if m, ok := item.(map[string]interface{}); ok {
					strs = append(strs, getStringAny(m, "text", "description", "bullet"))
				}
			}
			return strs
		}
	}

	// Try "description" as a single string — split by newlines.
	if desc := getString(expMap, "description"); desc != "" {
		lines := strings.Split(desc, "\n")
		bullets := make([]string, 0, len(lines))
		for _, line := range lines {
			line = strings.TrimSpace(line)
			line = strings.TrimPrefix(line, "- ")
			line = strings.TrimPrefix(line, "• ")
			if line != "" {
				bullets = append(bullets, line)
			}
		}
		if len(bullets) > 0 {
			return bullets
		}
	}

	return nil
}

// getString safely extracts a string from a map.
func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// getStringAny tries multiple keys and returns the first non-empty string.
func getStringAny(m map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if v := getString(m, key); v != "" {
			return v
		}
	}
	return ""
}
