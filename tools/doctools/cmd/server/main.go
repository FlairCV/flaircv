// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// doctools is a lightweight HTTP sidecar that wraps external document processing
// tools (pdftotext, antiword, Chromium/chromedp). The main FlairCV backend calls
// this service over HTTP instead of shelling out to CLI tools directly, keeping
// the backend container dependency-free.
//
// Endpoints:
//
//	POST /extract-text   — extract plain text from PDF, DOC, or DOCX
//	POST /render-pdf     — convert HTML to PDF via headless Chrome
//	POST /screenshot     — capture HTML viewport screenshot as PNG
//	GET  /healthz        — health check
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
	"github.com/coregx/gxpdf"
	"github.com/fumiama/go-docx"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "9090"
	}

	// Probe Chrome in the background: a slow first start (small ARM boards,
	// emulation) must not delay the server or switch PDF rendering off.
	chrome := &chromeProbe{probe: probeChrome}
	go chrome.Ready()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz(chrome))
	mux.HandleFunc("POST /extract-text", handleExtractText)
	mux.HandleFunc("POST /render-pdf", handleRenderPDF(chrome))
	mux.HandleFunc("POST /screenshot", handleScreenshot(chrome))

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		slog.Info("doctools sidecar listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	slog.Info("doctools sidecar stopped")
}

// ---------------------------------------------------------------------------
// Health check
// ---------------------------------------------------------------------------

func handleHealthz(chrome *chromeProbe) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "ok",
			"chrome": chrome.available.Load(),
		})
	}
}

// ---------------------------------------------------------------------------
// Text extraction
// ---------------------------------------------------------------------------

func handleExtractText(w http.ResponseWriter, r *http.Request) {
	// Max 10 MB.
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	contentType := r.Header.Get("Content-Type")
	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body: "+err.Error(), http.StatusBadRequest)
		return
	}

	var text string

	switch {
	case strings.Contains(contentType, "application/pdf"):
		text, err = extractTextFromPDF(data)
	case strings.Contains(contentType, "application/msword"):
		text, err = extractTextFromDOC(data)
	case strings.Contains(contentType, "application/vnd.openxmlformats-officedocument.wordprocessingml.document"):
		text, err = extractTextFromDOCX(data)
	default:
		http.Error(w, "unsupported content type: "+contentType, http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, "extraction failed: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(text))
}

// extractTextFromPDF tries pdftotext first, falls back to pure Go gxpdf.
func extractTextFromPDF(data []byte) (string, error) {
	text, err := extractTextFromPDFPoppler(data)
	if err != nil {
		slog.Warn("pdftotext extraction failed, falling back to gxpdf",
			slog.String("error", err.Error()),
		)
		return extractTextFromPDFGo(data)
	}
	if strings.TrimSpace(text) == "" {
		slog.Warn("pdftotext returned empty text, falling back to gxpdf")
		return extractTextFromPDFGo(data)
	}
	return text, nil
}

func extractTextFromPDFPoppler(data []byte) (string, error) {
	pdftotextPath, err := exec.LookPath("pdftotext")
	if err != nil {
		return "", fmt.Errorf("pdftotext not found: %w", err)
	}

	tmpFile, err := os.CreateTemp("", "doctools-*.pdf")
	if err != nil {
		return "", fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return "", fmt.Errorf("writing temp file: %w", err)
	}
	tmpFile.Close()

	// Use -raw to keep text in content-stream order instead of the default
	// layout mode which hard-wraps lines at the PDF's column width. Raw mode
	// preserves the original line breaks from the PDF content stream, which
	// produces much cleaner text for CVs — bullet points and accomplishments
	// stay as separate lines rather than getting arbitrarily split mid-sentence.
	cmd := exec.Command(pdftotextPath, "-raw", tmpFile.Name(), "-")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("pdftotext failed: %w: %s", err, stderr.String())
	}

	return strings.TrimSpace(stdout.String()), nil
}

func extractTextFromPDFGo(data []byte) (string, error) {
	tmpFile, err := os.CreateTemp("", "doctools-fallback-*.pdf")
	if err != nil {
		return "", fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return "", fmt.Errorf("writing temp file: %w", err)
	}
	tmpFile.Close()

	doc, err := gxpdf.Open(tmpFile.Name())
	if err != nil {
		return "", fmt.Errorf("opening PDF with gxpdf: %w", err)
	}
	defer doc.Close()

	pages := doc.Pages()
	var sb strings.Builder

	for _, pg := range pages {
		text := strings.TrimSpace(pg.ExtractText())
		if text == "" {
			continue
		}
		if sb.Len() > 0 {
			sb.WriteString("\n\n")
		}
		if len(pages) > 1 {
			sb.WriteString(fmt.Sprintf("--- Page %d ---\n", pg.Number()))
		}
		sb.WriteString(text)
	}

	return strings.TrimSpace(sb.String()), nil
}

func extractTextFromDOC(data []byte) (string, error) {
	tmpFile, err := os.CreateTemp("", "doctools-*.doc")
	if err != nil {
		return "", fmt.Errorf("creating temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.Write(data); err != nil {
		return "", fmt.Errorf("writing temp file: %w", err)
	}
	tmpFile.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "antiword", tmpFile.Name())
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("antiword extraction failed: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}

func extractTextFromDOCX(data []byte) (string, error) {
	reader := bytes.NewReader(data)
	doc, err := docx.Parse(reader, int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("opening DOCX: %w", err)
	}

	var sb strings.Builder
	for _, item := range doc.Document.Body.Items {
		switch v := item.(type) {
		case *docx.Paragraph:
			text := extractDocxParagraphText(v)
			if text != "" {
				if sb.Len() > 0 {
					sb.WriteString("\n")
				}
				sb.WriteString(text)
			}
		case *docx.Table:
			for _, row := range v.TableRows {
				for _, cell := range row.TableCells {
					for _, para := range cell.Paragraphs {
						text := extractDocxParagraphText(para)
						if text != "" {
							if sb.Len() > 0 {
								sb.WriteString(" | ")
							}
							sb.WriteString(text)
						}
					}
				}
				sb.WriteString("\n")
			}
		}
	}

	return strings.TrimSpace(sb.String()), nil
}

func extractDocxParagraphText(para *docx.Paragraph) string {
	var sb strings.Builder
	for _, child := range para.Children {
		switch v := child.(type) {
		case *docx.Run:
			for _, rc := range v.Children {
				if text, ok := rc.(*docx.Text); ok {
					sb.WriteString(text.Text)
				}
			}
		case *docx.Hyperlink:
			for _, hc := range v.Run.Children {
				if text, ok := hc.(*docx.Text); ok {
					sb.WriteString(text.Text)
				}
			}
		}
	}
	return sb.String()
}

// ---------------------------------------------------------------------------
// PDF rendering (HTML -> PDF via headless Chrome)
// ---------------------------------------------------------------------------

func handleRenderPDF(chrome *chromeProbe) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !chrome.Ready() {
			http.Error(w, "Chrome/Chromium is not available", http.StatusServiceUnavailable)
			return
		}

		// Max 5 MB of HTML.
		r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
		html, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body: "+err.Error(), http.StatusBadRequest)
			return
		}

		pdfBytes, err := renderPDF(string(html))
		if err != nil {
			http.Error(w, "PDF rendering failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
		_, _ = w.Write(pdfBytes)
	}
}

func renderPDF(html string) ([]byte, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Headless,
		chromedp.DisableGPU,
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	defer allocCancel()

	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	var pdfBuf []byte
	jsHTML, _ := json.Marshal(html)

	const waitForImagesJS = `new Promise((resolve) => {
		const imgs = Array.from(document.images);
		if (imgs.length === 0) { resolve(true); return; }
		let remaining = imgs.length;
		const done = () => { if (--remaining <= 0) resolve(true); };
		imgs.forEach(img => {
			if (img.complete) { done(); return; }
			img.addEventListener('load', done);
			img.addEventListener('error', done);
		});
		setTimeout(() => resolve(true), 5000);
	})`

	if err := chromedp.Do(browserCtx,
		chromedp.Navigate("about:blank"),
		chromedp.Evaluate[chromedp.Void](fmt.Sprintf(`document.open(); document.write(%s); document.close();`, string(jsHTML))),
		chromedp.Sleep(200*time.Millisecond),
		chromedp.Evaluate[chromedp.Void](waitForImagesJS, chromedp.EvalAwaitPromise),
		chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
			res, err := cdp.Call(ctx, t, page.PrintToPDF, page.PrintToPDFParams{
				PrintBackground:   new(true),
				PreferCSSPageSize: new(true),
				MarginTop:         new(0.0),
				MarginBottom:      new(0.0),
				MarginLeft:        new(0.0),
				MarginRight:       new(0.0),
			})
			pdfBuf = res.Data
			return err
		}),
	); err != nil {
		return nil, fmt.Errorf("chromedp PDF rendering failed: %w", err)
	}

	return pdfBuf, nil
}

// ---------------------------------------------------------------------------
// Screenshot (HTML -> PNG via headless Chrome)
// ---------------------------------------------------------------------------

type screenshotRequest struct {
	HTML   string `json:"html"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

func handleScreenshot(chrome *chromeProbe) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !chrome.Ready() {
			http.Error(w, "Chrome/Chromium is not available", http.StatusServiceUnavailable)
			return
		}

		// Max 5 MB.
		r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
		var req screenshotRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}

		if req.Width <= 0 {
			req.Width = 800
		}
		if req.Height <= 0 {
			req.Height = 1131
		}

		pngBytes, err := captureScreenshot(req.HTML, req.Width, req.Height)
		if err != nil {
			http.Error(w, "screenshot failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Length", strconv.Itoa(len(pngBytes)))
		_, _ = w.Write(pngBytes)
	}
}

func captureScreenshot(html string, width, height int) ([]byte, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Headless,
		chromedp.DisableGPU,
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.WindowSize(width, height),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	defer allocCancel()

	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	var screenshotBuf []byte
	jsHTMLBytes, _ := json.Marshal(html)
	jsHTML := string(jsHTMLBytes)

	if err := chromedp.Do(browserCtx,
		chromedp.Navigate("about:blank"),
		chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
			_, err := cdp.Call(ctx, t, emulation.SetDeviceMetricsOverride, emulation.SetDeviceMetricsOverrideParams{
				Width:             int64(width),
				Height:            int64(height),
				DeviceScaleFactor: 1.0,
			})
			return err
		}),
		chromedp.Evaluate[chromedp.Void](fmt.Sprintf(`document.open(); document.write(%s); document.close();`, jsHTML)),
		chromedp.Sleep(500*time.Millisecond),
		chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
			res, err := cdp.Call(ctx, t, page.CaptureScreenshot, page.CaptureScreenshotParams{
				Format: page.CaptureScreenshotFormatPng,
				Clip: &page.Viewport{
					Width:  float64(width),
					Height: float64(height),
					Scale:  1,
				},
			})
			screenshotBuf = res.Data
			return err
		}),
	); err != nil {
		return nil, fmt.Errorf("chromedp screenshot failed: %w", err)
	}

	return screenshotBuf, nil
}

// ---------------------------------------------------------------------------
// Chrome probe
// ---------------------------------------------------------------------------

// chromeProbe remembers that Chrome started once. Until it has, every caller
// tries again, one at a time.
type chromeProbe struct {
	mu        sync.Mutex
	available atomic.Bool
	probe     func() bool
}

// Ready reports whether Chrome can be used, probing if that is not yet known.
func (c *chromeProbe) Ready() bool {
	if c.available.Load() {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.available.Load() {
		c.available.Store(c.probe())
	}
	return c.available.Load()
}

func probeChrome() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		chromedp.Headless,
		chromedp.DisableGPU,
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	defer allocCancel()

	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	if err := chromedp.Do(browserCtx); err != nil {
		slog.Warn("Chrome not available — PDF rendering and screenshots will be retried on the next request",
			slog.String("error", err.Error()),
		)
		return false
	}

	slog.Info("Chrome available — PDF rendering and screenshots enabled")
	return true
}
