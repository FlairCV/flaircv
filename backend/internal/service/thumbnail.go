// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"html/template"
	"image"
	"image/png"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/image/draw"

	"github.com/flaircv/flaircv/backend/internal/doctools"
	"github.com/flaircv/flaircv/backend/internal/repository"
)

// ThumbnailGenerator renders CV template HTML with dummy data, captures a
// viewport screenshot via the doctools sidecar, and downscales it to a small
// A4-ratio thumbnail. The resulting image is stored as a base64 data URI.
type ThumbnailGenerator struct {
	queries  *repository.Queries
	renderer *PDFRenderer // reuses sidecar availability check
	client   *doctools.Client
}

// NewThumbnailGenerator creates a new thumbnail generator.
func NewThumbnailGenerator(queries *repository.Queries, renderer *PDFRenderer, client *doctools.Client) *ThumbnailGenerator {
	return &ThumbnailGenerator{queries: queries, renderer: renderer, client: client}
}

// thumbnailViewportWidth is the browser viewport width used for rendering.
// A4 is 210mm wide; 96 DPI ~ 794px. We use 800px for a clean number.
const thumbnailViewportWidth = 800

// thumbnailViewportHeight is the viewport height — tall enough to capture the
// upper portion of a CV (first page). A4 ratio ~ 1.414, so 800 x 1131.
const thumbnailViewportHeight = 1131

// thumbnailOutputWidth is the final thumbnail width in pixels. The thumbnail
// is downscaled from the full viewport capture to this width.
const thumbnailOutputWidth = 280

// thumbnailOutputHeight maintains A4 ratio: 280 x 1.414 ~ 396.
const thumbnailOutputHeight = 396

// dummyCVData returns a representative CVData struct with realistic dummy content
// for thumbnail generation. This mirrors the platform admin's preview data.
func dummyCVData() CVData {
	return CVData{
		Contact: ContactInfo{
			Name:     "Andrew Buckyes",
			Title:    "Senior Software Engineer",
			Email:    "a.buckyes@example.com",
			Phone:    "+44 20 7946 0958",
			Location: "London, UK",
			LinkedIn: "https://linkedin.com/in/abuckyes",
			GitHub:   "https://github.com/abuckyes",
		},
		I18n:    CVI18n{Lang: "en", Labels: copyTemplateLabels()},
		Summary: "Senior Software Engineer with 8+ years of experience designing and building scalable distributed systems. Proven track record of leading cross-functional teams, improving system reliability by 40%, and delivering high-impact features that drive revenue growth.",
		Experience: []ExperienceEntry{
			{
				Title:     "Senior Software Engineer",
				Company:   "Veltrona Systems",
				Location:  "London, UK",
				DateRange: "Mar 2022 – Present",
				Bullets: []string{
					"Led migration of monolithic application to microservices architecture, reducing deployment time by 75%.",
					"Designed event-driven data pipeline processing 2M+ events daily using Kafka and Go.",
					"Mentored team of 4 junior engineers through weekly code reviews and pair programming sessions.",
				},
			},
			{
				Title:     "Software Engineer",
				Company:   "Korinth Labs",
				Location:  "Manchester, UK",
				DateRange: "Jun 2019 – Feb 2022",
				Bullets: []string{
					"Built real-time analytics dashboard serving 50k+ daily active users using React and GraphQL.",
					"Optimised PostgreSQL query performance, reducing p95 response times from 800ms to 120ms.",
				},
			},
		},
		Education: []EducationEntry{
			{
				Degree:      "MSc Computer Science",
				Institution: "University of Manchester",
				DateRange:   "2014 – 2016",
				Details:     "Distinction.",
			},
		},
		Accomplishments: []string{
			"Reduced infrastructure costs by 40% ($200k/year) through Kubernetes right-sizing.",
			"Designed collaborative editing feature used by 15k+ teams within the first quarter.",
		},
		Certifications: []CertificationEntry{
			{Name: "AWS Solutions Architect – Professional", IssuingBody: "Amazon Web Services", DateRange: "2023"},
			{Name: "Certified Kubernetes Administrator (CKA)", IssuingBody: "CNCF", DateRange: "2022"},
		},
		Skills: []SkillGroup{
			{Category: "Languages", Items: "Go, TypeScript, Python, SQL, Rust"},
			{Category: "Infrastructure", Items: "AWS, Kubernetes, Terraform, Docker"},
			{Category: "Data", Items: "PostgreSQL, Redis, Elasticsearch"},
		},
	}
}

// GenerateThumbnail renders the given HTML template with dummy data, captures a
// viewport screenshot, downscales it to thumbnail size, and returns a base64
// data URI string (data:image/png;base64,...).
func (g *ThumbnailGenerator) GenerateThumbnail(ctx context.Context, htmlTemplate string) (string, error) {
	if !g.renderer.IsAvailable() {
		return "", fmt.Errorf("thumbnail generation requires the doctools sidecar")
	}

	// Parse and execute the Go template with dummy data.
	tmpl, err := template.New("thumb").Parse(htmlTemplate)
	if err != nil {
		return "", fmt.Errorf("parsing template for thumbnail: %w", err)
	}

	data := dummyCVData()
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("executing template for thumbnail: %w", err)
	}

	renderedHTML := buf.String()

	// Capture screenshot via doctools sidecar.
	screenshotPNG, err := g.client.CaptureScreenshot(ctx, doctools.ScreenshotRequest{
		HTML:   renderedHTML,
		Width:  thumbnailViewportWidth,
		Height: thumbnailViewportHeight,
	})
	if err != nil {
		return "", fmt.Errorf("capturing screenshot: %w", err)
	}

	// Downscale to thumbnail dimensions.
	thumbPNG, err := downscaleImage(screenshotPNG, thumbnailOutputWidth, thumbnailOutputHeight)
	if err != nil {
		return "", fmt.Errorf("downscaling thumbnail: %w", err)
	}

	// Encode as base64 data URI.
	dataURI := "data:image/png;base64," + base64.StdEncoding.EncodeToString(thumbPNG)

	return dataURI, nil
}

// GenerateAndStore generates a thumbnail for the given template and stores it
// in the database. Returns the data URI on success.
func (g *ThumbnailGenerator) GenerateAndStore(ctx context.Context, templateID string, htmlTemplate string) (string, error) {
	dataURI, err := g.GenerateThumbnail(ctx, htmlTemplate)
	if err != nil {
		return "", err
	}

	if err := g.queries.UpdateCVTemplateThumbnail(ctx, repository.UpdateCVTemplateThumbnailParams{
		ID:           templateID,
		ThumbnailUrl: pgtype.Text{String: dataURI, Valid: true},
	}); err != nil {
		return "", fmt.Errorf("storing thumbnail for template %s: %w", templateID, err)
	}

	slog.Info("generated thumbnail for CV template",
		slog.String("template_id", templateID),
		slog.Int("size_bytes", len(dataURI)),
	)

	return dataURI, nil
}

// GenerateAllMissing generates thumbnails for all templates that don't have one yet.
// This is intended to be called at startup to fill in thumbnails for existing templates.
func (g *ThumbnailGenerator) GenerateAllMissing(ctx context.Context) error {
	if !g.renderer.IsAvailable() {
		slog.Warn("doctools sidecar not available — skipping thumbnail generation for existing templates")
		return nil
	}

	rows, err := g.queries.ListAllCVTemplates(ctx)
	if err != nil {
		return fmt.Errorf("listing templates for thumbnail generation: %w", err)
	}

	generated := 0
	for _, row := range rows {
		if row.ThumbnailUrl.Valid && row.ThumbnailUrl.String != "" {
			continue // already has thumbnail
		}

		if _, err := g.GenerateAndStore(ctx, row.ID, row.HtmlTemplate); err != nil {
			slog.Warn("failed to generate thumbnail for template",
				slog.String("template_id", row.ID),
				slog.String("template_name", row.Name),
				slog.String("error", err.Error()),
			)
			continue // non-fatal — continue with next template
		}
		generated++
	}

	if generated > 0 {
		slog.Info("generated missing thumbnails", slog.Int("count", generated))
	}

	return nil
}

// downscaleImage takes a PNG byte slice and resizes it to the target dimensions
// using high-quality bilinear interpolation.
func downscaleImage(pngData []byte, targetWidth, targetHeight int) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil, fmt.Errorf("decoding screenshot PNG: %w", err)
	}

	dst := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	draw.BiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, fmt.Errorf("encoding thumbnail PNG: %w", err)
	}

	return out.Bytes(), nil
}
