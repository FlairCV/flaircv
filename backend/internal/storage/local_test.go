// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Uploaded archive entry names reach Upload verbatim. The old sanitiser stripped
// a single leading "../" with TrimPrefix, which a repeated prefix walks past —
// letting any authenticated user write outside the storage root.
func TestUserPathRejectsTraversal(t *testing.T) {
	base := t.TempDir()
	p, err := NewLocalProvider(base)
	if err != nil {
		t.Fatalf("NewLocalProvider: %v", err)
	}

	escapes := []string{
		"../../../../etc/cron.d/pwn",
		"../outside.txt",
		"a/../../../outside.txt",
		"/../../outside.txt",
	}
	for _, path := range escapes {
		if err := p.Upload(context.Background(), "user-1", path, []byte("x")); err == nil {
			t.Errorf("Upload(%q) succeeded, want rejection", path)
		}
	}

	// Nothing may exist outside the provider's base directory.
	if _, err := os.Stat(filepath.Join(filepath.Dir(base), "outside.txt")); err == nil {
		t.Fatal("a file was written outside the storage base path")
	}

	// Ordinary paths, including nested ones, must still work.
	if err := p.Upload(context.Background(), "user-1", "cv/report.pdf", []byte("ok")); err != nil {
		t.Fatalf("Upload of a legitimate nested path failed: %v", err)
	}
	got, err := p.Download(context.Background(), "user-1", "cv/report.pdf")
	if err != nil || string(got) != "ok" {
		t.Fatalf("Download round trip failed: %v, %q", err, got)
	}
}
