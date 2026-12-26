// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package doctools provides an HTTP client for the doctools sidecar service.
// The sidecar handles document processing (text extraction from PDF/DOC/DOCX),
// PDF rendering (HTML → PDF via headless Chrome), and screenshot capture
// (HTML → PNG). This keeps the main backend container free of system-level
// dependencies like Chromium, pdftotext, and antiword.
package doctools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// Client is an HTTP client for the doctools sidecar service.
type Client struct {
	baseURL    string
	httpClient *http.Client
	available  bool
}

// NewClient creates a new doctools client. It probes the sidecar's health
// endpoint to determine availability. If the sidecar is unreachable, the
// client is created in unavailable mode and all operations return errors.
func NewClient(baseURL string) *Client {
	c := &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}

	if baseURL == "" {
		slog.Warn("doctools sidecar URL not configured — document tools disabled")
		return c
	}

	// Probe sidecar health.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/healthz", nil)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Warn("doctools sidecar not reachable — document tools disabled",
			slog.String("url", baseURL),
			slog.String("error", err.Error()),
		)
		return c
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var health struct {
			Chrome bool `json:"chrome"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&health)
		c.available = true
		slog.Info("doctools sidecar connected",
			slog.String("url", baseURL),
			slog.Bool("chrome", health.Chrome),
		)
	} else {
		slog.Warn("doctools sidecar returned non-200 health check",
			slog.String("url", baseURL),
			slog.Int("status", resp.StatusCode),
		)
	}

	return c
}

// IsAvailable reports whether the doctools sidecar is reachable.
func (c *Client) IsAvailable() bool {
	return c.available
}

// ExtractText sends a document to the sidecar for text extraction.
// The contentType must be the MIME type of the document (application/pdf,
// application/msword, or application/vnd.openxmlformats-officedocument.wordprocessingml.document).
func (c *Client) ExtractText(ctx context.Context, data []byte, contentType string) (string, error) {
	if !c.available {
		return "", fmt.Errorf("doctools sidecar not available")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/extract-text", bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("calling doctools /extract-text: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("doctools /extract-text returned %d: %s", resp.StatusCode, string(body))
	}

	return string(body), nil
}

// RenderPDF sends HTML to the sidecar and returns the rendered PDF bytes.
func (c *Client) RenderPDF(ctx context.Context, html string) ([]byte, error) {
	if !c.available {
		return nil, fmt.Errorf("doctools sidecar not available")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/render-pdf", bytes.NewBufferString(html))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "text/html; charset=utf-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling doctools /render-pdf: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("doctools /render-pdf returned %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// ScreenshotRequest describes the parameters for a screenshot capture.
type ScreenshotRequest struct {
	HTML   string `json:"html"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// CaptureScreenshot sends HTML to the sidecar and returns a PNG screenshot.
func (c *Client) CaptureScreenshot(ctx context.Context, sreq ScreenshotRequest) ([]byte, error) {
	if !c.available {
		return nil, fmt.Errorf("doctools sidecar not available")
	}

	payload, err := json.Marshal(sreq)
	if err != nil {
		return nil, fmt.Errorf("marshalling screenshot request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/screenshot", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling doctools /screenshot: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("doctools /screenshot returned %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
