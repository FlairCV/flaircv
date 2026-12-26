// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"

	"github.com/flaircv/flaircv/backend/internal/doctools"
	"github.com/flaircv/flaircv/backend/internal/domain"
)

// PDFRenderer converts HTML to PDF via the doctools sidecar service.
type PDFRenderer struct {
	client *doctools.Client
}

// NewPDFRenderer creates a new PDF renderer backed by the doctools sidecar.
func NewPDFRenderer(client *doctools.Client) *PDFRenderer {
	return &PDFRenderer{client: client}
}

// IsAvailable reports whether the PDF renderer can produce PDFs.
func (r *PDFRenderer) IsAvailable() bool {
	return r.client.IsAvailable()
}

// RenderPDF converts an HTML string to a PDF byte slice via the doctools sidecar.
// The template's own @page CSS rules control paper size and margins.
// Returns ErrNotAvailable if the sidecar is not reachable.
func (r *PDFRenderer) RenderPDF(ctx context.Context, html string) ([]byte, error) {
	if !r.client.IsAvailable() {
		return nil, fmt.Errorf("%w: PDF rendering requires the doctools sidecar", domain.ErrNotAvailable)
	}

	return r.client.RenderPDF(ctx, html)
}
