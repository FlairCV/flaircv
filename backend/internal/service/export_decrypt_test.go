// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/flaircv/flaircv/backend/internal/repository"
)

// profileDB answers GetProfileByUserID with PII the test controls.
type profileDB struct{ encryptedName []byte }

func (d *profileDB) Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (d *profileDB) Query(context.Context, string, ...interface{}) (pgx.Rows, error) {
	return nil, pgx.ErrNoRows
}

func (d *profileDB) QueryRow(context.Context, string, ...interface{}) pgx.Row {
	return &profileRow{encryptedName: d.encryptedName}
}

// profileRow fills GetProfileByUserIDRow positionally. Only the columns
// exportProfile reads before the decrypt calls need real values; the decrypt
// inputs are what the test is about.
type profileRow struct{ encryptedName []byte }

func (r *profileRow) Scan(dest ...any) error {
	for _, d := range dest {
		if p, ok := d.(*[]byte); ok && len(*p) == 0 {
			// encrypted_name / _phone / _address all land here; giving them all
			// the same ciphertext is enough — any one failing must fail the export.
			*p = r.encryptedName
		}
		if p, ok := d.(*string); ok {
			*p = "user@example.com"
		}
		if p, ok := d.(*pgtype.UUID); ok {
			*p = pgtype.UUID{Bytes: uuid.New(), Valid: true}
		}
	}
	return nil
}

func exportServiceWithProfile(t *testing.T, encryptedName []byte) *ExportService {
	t.Helper()
	enc, err := crypto.NewEncryptor(strings.Repeat("a", 32))
	if err != nil {
		t.Fatal(err)
	}
	return NewExportService(repository.New(&profileDB{encryptedName: encryptedName}), enc)
}

// An export is the user's backup, and it silently shipped without their name,
// phone and address whenever those failed to decrypt.
//
// The three Decrypt calls discarded their error with `name, _ :=`, so a wrong
// master key, a rotated key, or a corrupted column produced an empty string
// that went into the archive as though the field had never been set. The user
// has no way to tell the difference, so they keep the file believing it is
// complete and discover otherwise only when they try to restore from it.
func TestExportFailsRatherThanDroppingUndecryptablePII(t *testing.T) {
	// Ciphertext long enough to get past the length check but not authentic, so
	// AES-GCM's tag check rejects it — the shape of a key mismatch.
	garbage := make([]byte, 64)
	for i := range garbage {
		garbage[i] = byte(i)
	}

	svc := exportServiceWithProfile(t, garbage)

	userID := uuid.New()
	_, err := svc.exportProfile(context.Background(),
		pgtype.UUID{Bytes: userID, Valid: true}, userID)

	if err == nil {
		t.Fatal("export succeeded with undecryptable PII: the archive the user is " +
			"about to rely on has an empty name, phone and address, and nothing says so")
	}
}

// The complement, so the fix cannot be "fail every export": a profile whose PII
// columns are empty is an ordinary user who has not filled those fields in, and
// must export cleanly. Decrypt returns ("", nil) for empty ciphertext precisely
// so this stays distinguishable from a failure.
func TestExportSucceedsWhenPIIIsSimplyAbsent(t *testing.T) {
	svc := exportServiceWithProfile(t, nil)

	userID := uuid.New()
	profile, err := svc.exportProfile(context.Background(),
		pgtype.UUID{Bytes: userID, Valid: true}, userID)

	if err != nil {
		t.Fatalf("export failed for a user with no name/phone/address set: %v", err)
	}
	if profile.Name != "" {
		t.Errorf("expected an empty name, got %q", profile.Name)
	}
}
