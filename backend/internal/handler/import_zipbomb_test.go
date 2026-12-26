// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"archive/zip"
	"bytes"
	"errors"
	"testing"
)

// buildZip returns an in-memory archive with the given members.
func buildZip(t *testing.T, members map[string][]byte) *zip.Reader {
	t.Helper()

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, content := range members {
		f, err := w.Create(name)
		if err != nil {
			t.Fatalf("creating %s: %v", name, err)
		}
		if _, err := f.Write(content); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("closing archive: %v", err)
	}

	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("reading archive back: %v", err)
	}
	return r
}

// The import endpoint reads the whole archive into memory, and until now
// nothing bounded how large it could become once expanded.
//
// The 50 MB upload limit applies to the compressed bytes. DEFLATE reaches past
// 1000:1 on repetitive input, so an upload well inside every existing limit
// expands to tens of gigabytes — an out-of-process-memory kill, for every user
// on the instance, from a single authenticated request.
//
// This builds a real bomb rather than asserting on constants: a highly
// compressible member whose expanded size is over the per-entry cap.
func TestImportRefusesADecompressionBomb(t *testing.T) {
	bomb := make([]byte, maxImportEntryBytes+(1<<20)) // zeroes: compresses to almost nothing
	archive := buildZip(t, map[string][]byte{"data.json": bomb})

	// The compressed archive really is small enough to sail past the upload
	// limit — that is the whole point of the attack.
	var compressed int64
	for _, f := range archive.File {
		compressed += int64(f.CompressedSize64)
	}
	if compressed > maxImportSize {
		t.Fatalf("test bomb compresses to %d bytes, above the %d upload limit; it would "+
			"have been rejected before reaching the code under test", compressed, maxImportSize)
	}

	budget := &zipBudget{remaining: maxImportTotalBytes}
	_, err := budget.read(archive.File[0])

	if err == nil {
		t.Fatalf("a %d-byte member was expanded into memory from a %d-byte archive",
			len(bomb), compressed)
	}
	if !errors.Is(err, errImportTooLarge) {
		t.Fatalf("expected errImportTooLarge so the handler can answer 400, got: %v", err)
	}
}

// Per-entry limits alone are not enough: many members that are each legal can
// still add up to an OOM. The budget is shared across the whole archive.
func TestImportBudgetIsSharedAcrossEntries(t *testing.T) {
	const entryBytes = 8 << 20

	// A budget with room for two of these and no more.
	budget := &zipBudget{remaining: 2 * entryBytes}
	archive := buildZip(t, map[string][]byte{
		"a": make([]byte, entryBytes),
		"b": make([]byte, entryBytes),
		"c": make([]byte, entryBytes),
	})

	failures := 0
	for _, f := range archive.File {
		if _, err := budget.read(f); err != nil {
			if !errors.Is(err, errImportTooLarge) {
				t.Fatalf("unexpected error for %s: %v", f.Name, err)
			}
			failures++
		}
	}

	if failures == 0 {
		t.Fatal("every member was expanded: the allowance is per-entry only, so an " +
			"archive of individually-legal members has no bound at all")
	}
	if budget.remaining < 0 {
		t.Fatalf("budget overspent to %d: the accounting is wrong and the limit is "+
			"advisory", budget.remaining)
	}
}

// The limit is enforced on bytes actually produced, not on the header.
//
// This member's declared size is comfortably inside the per-entry cap, so the
// cheap header check cannot be what rejects it — only the LimitReader over the
// decompressed stream can. That matters because the header is written by
// whoever built the archive: a guard that reads UncompressedSize64 and stops
// there is asking the attacker how big their payload is.
func TestImportEnforcesTheLimitOnBytesRead(t *testing.T) {
	const entryBytes = 4 << 20
	archive := buildZip(t, map[string][]byte{"big": make([]byte, entryBytes)})
	f := archive.File[0]

	if f.UncompressedSize64 > uint64(maxImportEntryBytes) {
		t.Fatal("test member is large enough to trip the header check, so this would " +
			"not exercise the reader")
	}

	budget := &zipBudget{remaining: 1 << 20} // 1 MB left, member is 4 MB
	_, err := budget.read(f)

	if err == nil {
		t.Fatalf("a %d-byte member was expanded with only %d bytes of budget left: the "+
			"limit is being read off the header rather than enforced on the stream",
			entryBytes, 1<<20)
	}
	if !errors.Is(err, errImportTooLarge) {
		t.Fatalf("expected errImportTooLarge, got: %v", err)
	}
}

// The complement, so the limits cannot pass by rejecting everything: an
// ordinary export — JSON and CSV, which compress well — must import cleanly.
func TestImportAcceptsARealisticArchive(t *testing.T) {
	archive := buildZip(t, map[string][]byte{
		"data.json":           bytes.Repeat([]byte(`{"experiences":[]}`), 512),
		"accomplishments.csv": bytes.Repeat([]byte("a,b,c\n"), 4096),
		"files/photo.png":     make([]byte, 256<<10),
	})

	budget := &zipBudget{remaining: maxImportTotalBytes}
	for _, f := range archive.File {
		if _, err := budget.read(f); err != nil {
			t.Fatalf("a legitimate export member %q was rejected: %v", f.Name, err)
		}
	}
}
