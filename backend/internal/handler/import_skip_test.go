// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/flaircv/flaircv/backend/internal/storage"
	"github.com/google/uuid"
)

// skipProvider accepts or refuses uploads on command and remembers what landed.
type skipProvider struct {
	uploadErr error
	uploaded  []string
}

func (p *skipProvider) Upload(_ context.Context, _ string, path string, _ []byte) error {
	if p.uploadErr != nil {
		return p.uploadErr
	}
	p.uploaded = append(p.uploaded, path)
	return nil
}
func (p *skipProvider) Download(context.Context, string, string) ([]byte, error) { return nil, nil }
func (p *skipProvider) Delete(context.Context, string, string) error             { return nil }
func (p *skipProvider) List(context.Context, string, string) ([]string, error)   { return nil, nil }
func (p *skipProvider) Info() storage.ProviderInfo                               { return storage.ProviderInfo{} }

// A file the import could not extract has to reach the skip count, not only the
// server log. The old loop broke out silently when the provider would not
// resolve, while the comment above it claimed the files were "counted as
// skipped" — so the user read "Import complete" and the audit trail recorded a
// clean import over an account that quietly lost its files.
func TestImportCountsUnextractableFilesAsSkipped(t *testing.T) {
	archive := buildZip(t, map[string][]byte{
		"data.json":    []byte("{}"),
		"files/a.pdf":  []byte("aaa"),
		"files/b.pdf":  []byte("bbb"),
		"other/ignore": []byte("x"),
	})

	t.Run("provider does not resolve", func(t *testing.T) {
		counts := &service.ImportCounts{}
		n := extractImportFiles(context.Background(), nil,
			errors.New("resolver down"), uuid.New(), archive.File,
			&zipBudget{remaining: maxImportTotalBytes}, counts)

		if n != 0 {
			t.Fatalf("imported %d files through an unresolvable provider", n)
		}
		if counts.Skipped != 2 {
			t.Errorf("Skipped = %d, want 2 — one per files/ entry the user will not get back", counts.Skipped)
		}
		named := strings.Join(counts.SkippedItems, " ")
		if len(counts.SkippedItems) != 2 || !strings.Contains(named, "a.pdf") || !strings.Contains(named, "b.pdf") {
			t.Errorf("SkippedItems = %v; the response must name what was dropped", counts.SkippedItems)
		}
	})

	t.Run("upload fails", func(t *testing.T) {
		counts := &service.ImportCounts{}
		n := extractImportFiles(context.Background(), &skipProvider{uploadErr: errors.New("quota")},
			nil, uuid.New(), archive.File,
			&zipBudget{remaining: maxImportTotalBytes}, counts)

		if n != 0 || counts.Skipped != 2 {
			t.Errorf("imported=%d skipped=%d, want 0 and 2", n, counts.Skipped)
		}
	})

	t.Run("budget exhausted mid-archive", func(t *testing.T) {
		counts := &service.ImportCounts{}
		// Room for the first file only: the second must be counted, not
		// silently abandoned by the early break.
		n := extractImportFiles(context.Background(), &skipProvider{},
			nil, uuid.New(), archive.File, &zipBudget{remaining: 3}, counts)

		if n != 1 {
			t.Fatalf("imported %d files, want the 1 that fit the budget", n)
		}
		if counts.Skipped != 1 {
			t.Errorf("Skipped = %d, want 1 for the entry past the budget", counts.Skipped)
		}
	})

	t.Run("everything works", func(t *testing.T) {
		counts := &service.ImportCounts{}
		p := &skipProvider{}
		n := extractImportFiles(context.Background(), p, nil, uuid.New(),
			archive.File, &zipBudget{remaining: maxImportTotalBytes}, counts)

		if n != 2 || counts.Skipped != 0 {
			t.Errorf("imported=%d skipped=%d, want 2 and 0 — the guard must not "+
				"invent problems for a clean import", n, counts.Skipped)
		}
		if len(p.uploaded) != 2 {
			t.Errorf("uploaded = %v, want both archive files", p.uploaded)
		}
	})
}
