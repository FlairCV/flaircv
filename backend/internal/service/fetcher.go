// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// FetchResult holds the outcome of a URL fetch attempt.
type FetchResult struct {
	Success bool
	Content string // extracted text content
	Error   string // error message if failed
}

// FetchJobURL attempts to fetch a job posting URL and extract readable text.
// Uses a simple HTTP GET with a reasonable User-Agent and 10s timeout.
// Returns the extracted text content or an error description.
func FetchJobURL(ctx context.Context, jobURL string) FetchResult {
	if jobURL == "" {
		return FetchResult{Success: false, Error: "no URL provided"}
	}

	// Basic URL validation.
	if !strings.HasPrefix(jobURL, "http://") && !strings.HasPrefix(jobURL, "https://") {
		return FetchResult{Success: false, Error: "URL must start with http:// or https://"}
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			return nil
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, jobURL, nil)
	if err != nil {
		return FetchResult{Success: false, Error: fmt.Sprintf("invalid URL: %s", err.Error())}
	}

	// Use a reasonable browser User-Agent to avoid simple bot blocks.
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; FlairCV/1.0; +https://flaircv.com)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")

	resp, err := client.Do(req)
	if err != nil {
		return FetchResult{
			Success: false,
			Error:   fmt.Sprintf("could not fetch URL: %s", err.Error()),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return FetchResult{
			Success: false,
			Error:   fmt.Sprintf("received HTTP %d from server", resp.StatusCode),
		}
	}

	// Read body with a 2MB limit to prevent abuse.
	limitedReader := io.LimitReader(resp.Body, 2*1024*1024)
	body, err := io.ReadAll(limitedReader)
	if err != nil {
		return FetchResult{
			Success: false,
			Error:   fmt.Sprintf("error reading response: %s", err.Error()),
		}
	}

	content := extractTextFromHTML(string(body))
	if len(strings.TrimSpace(content)) < 50 {
		return FetchResult{
			Success: false,
			Error:   "page content was too short or empty — the page may require JavaScript or authentication",
		}
	}

	// Truncate to reasonable length (50KB of text).
	if len(content) > 50*1024 {
		content = content[:50*1024]
	}

	return FetchResult{
		Success: true,
		Content: content,
	}
}

// extractTextFromHTML strips HTML tags, scripts, styles, and extracts readable text.
func extractTextFromHTML(html string) string {
	// Remove script tags and their content.
	scriptRegex := regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	html = scriptRegex.ReplaceAllString(html, " ")

	// Remove style tags and their content.
	styleRegex := regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	html = styleRegex.ReplaceAllString(html, " ")

	// Remove HTML comments.
	commentRegex := regexp.MustCompile(`(?s)<!--.*?-->`)
	html = commentRegex.ReplaceAllString(html, " ")

	// Replace common block elements with newlines for readability.
	blockRegex := regexp.MustCompile(`(?i)</(p|div|h[1-6]|li|tr|br|section|article|header|footer)>`)
	html = blockRegex.ReplaceAllString(html, "\n")

	// Replace <br> and <br/> with newlines.
	brRegex := regexp.MustCompile(`(?i)<br\s*/?>`)
	html = brRegex.ReplaceAllString(html, "\n")

	// Remove all remaining HTML tags.
	tagRegex := regexp.MustCompile(`<[^>]+>`)
	text := tagRegex.ReplaceAllString(html, " ")

	// Decode common HTML entities.
	text = strings.ReplaceAll(text, "&amp;", "&")
	text = strings.ReplaceAll(text, "&lt;", "<")
	text = strings.ReplaceAll(text, "&gt;", ">")
	text = strings.ReplaceAll(text, "&quot;", "\"")
	text = strings.ReplaceAll(text, "&#39;", "'")
	text = strings.ReplaceAll(text, "&apos;", "'")
	text = strings.ReplaceAll(text, "&nbsp;", " ")

	// Collapse multiple spaces/tabs into single spaces.
	spaceRegex := regexp.MustCompile(`[^\S\n]+`)
	text = spaceRegex.ReplaceAllString(text, " ")

	// Collapse multiple blank lines into at most two newlines.
	newlineRegex := regexp.MustCompile(`\n{3,}`)
	text = newlineRegex.ReplaceAllString(text, "\n\n")

	// Trim each line.
	lines := strings.Split(text, "\n")
	trimmed := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			trimmed = append(trimmed, line)
		}
	}

	return strings.Join(trimmed, "\n")
}
