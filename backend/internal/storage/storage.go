// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package storage

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	slashpath "path"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/google/uuid"
)

// ProviderInfo describes the active storage provider.
type ProviderInfo struct {
	Provider  string // "local", "s3", "gdrive", "dropbox"
	BasePath  string // For local: the filesystem base path. For cloud: bucket/folder name.
	Available bool
}

// Config holds all storage-related configuration.
type Config struct {
	// Local filesystem base path (default storage backend).
	LocalBasePath string

	// S3-compatible storage.
	S3Bucket    string
	S3Region    string
	S3Endpoint  string
	S3AccessKey string
	S3SecretKey string

	// Google Drive OAuth.
	GDriveClientID     string
	GDriveClientSecret string

	// Dropbox OAuth.
	DropboxAppKey    string
	DropboxAppSecret string

	// OAuth redirect base URL (for cloud provider callbacks).
	OAuthRedirectBase string

	// StateSecret signs the OAuth state parameter. Without it the storage
	// callback would trust an attacker-supplied user identity.
	StateSecret string
}

// StorageProvider abstracts file storage for generated CVs and exports.
// Implementation is provided by build-tagged code.
type StorageProvider interface {
	// Upload stores data at the given path under the user's namespace.
	// The path is relative (e.g., "cvs/abc123.pdf"). The provider
	// ensures the user's directory structure exists.
	Upload(ctx context.Context, userID string, path string, data []byte) error

	// Download retrieves data from the given path under the user's namespace.
	Download(ctx context.Context, userID string, path string) ([]byte, error)

	// Delete removes data at the given path under the user's namespace.
	Delete(ctx context.Context, userID string, path string) error

	// List returns all file paths under the given prefix in the user's namespace.
	List(ctx context.Context, userID string, prefix string) ([]string, error)

	// Info returns metadata about the storage provider.
	Info() ProviderInfo
}

// ConnectResult holds the result of initiating a cloud storage connection.
type ConnectResult struct {
	AuthURL  string
	Provider string
}

// UserStorageInfo holds per-user storage provider information.
type UserStorageInfo struct {
	Provider     string // "platform", "gdrive", "dropbox"
	FolderName   string // User-chosen folder name (empty for platform)
	AccountEmail string // Cloud account the storage belongs to, when known (gdrive)
}

// Connector abstracts the cloud storage connect/disconnect flow.
// Implementation is provided by build-tagged code.
type Connector interface {
	// InitiateConnect generates an OAuth URL for the given provider.
	// The folderName is encoded in the OAuth state so it survives the redirect.
	InitiateConnect(ctx context.Context, userID string, provider string, folderName string) (*ConnectResult, error)

	// CompleteConnect exchanges an OAuth authorization code for tokens and
	// persists them. The provider must be "gdrive" or "dropbox".
	// The folderName is stored alongside the tokens in the database.
	CompleteConnect(ctx context.Context, userID string, provider string, code string, folderName string) error

	// GetUserStorageInfo returns the user's current storage provider and folder name.
	GetUserStorageInfo(ctx context.Context, userID string) (*UserStorageInfo, error)

	// Disconnect removes the user's cloud storage connection.
	Disconnect(ctx context.Context, userID string) error
}

// ErrNotAvailable is returned when cloud storage is not configured.
var ErrNotAvailable = fmt.Errorf("cloud storage is not available")

// ErrBlobNotFound is returned by Download when the requested file does not
// exist in the cloud storage. Callers can use errors.Is to distinguish
// "file not found" from other download failures (network, auth, etc.).
var ErrBlobNotFound = fmt.Errorf("blob not found in cloud storage")

// ErrHydrationRequired is returned by Disconnect when the user's PostgreSQL
// data has been purged and only the cloud copy remains. Clearing the OAuth
// token in that state leaves them with no way to reach either copy, so the
// restore has to happen first.
var ErrHydrationRequired = fmt.Errorf("restore your data from cloud storage before disconnecting")

// FinalSyncer flushes a user's pending edits to their cloud storage. The
// connector uses it to push a last sync before releasing the OAuth token, so
// unsynced work is not left out of the copy the user keeps.
//
// Declared here rather than in the enterprise files because the connector
// constructor is shared; *SyncService satisfies it in the enterprise build.
type FinalSyncer interface {
	SyncUser(ctx context.Context, userID uuid.UUID, storageProviderName string, rawToken string) error
}

// NamespacePath normalises a caller-supplied relative path and rejects anything
// that would escape the user's namespace. It returns the cleaned, slash-separated
// path with no leading separator.
//
// Every provider must run its incoming path through this before composing a key,
// a filesystem path or a remote file name. Paths reaching the providers are not
// all trusted: the ZIP import handler feeds archive entry names straight through
// to Upload, and an entry named "../../../../etc/cron.d/pwn" is exactly the input
// this exists to stop. Validating in one place rather than per provider is what
// makes the guarantee hold for a backend nobody remembered to audit.
//
// The path is checked before normalisation collapses it: anything that still
// climbs after Clean was trying to escape, and deserves an error rather than
// having its path quietly rewritten into something it did not ask for.
func NamespacePath(relativePath string) (string, error) {
	slashed := strings.TrimPrefix(filepath.ToSlash(relativePath), "/")

	if raw := slashpath.Clean(slashed); raw == ".." || strings.HasPrefix(raw, "../") {
		return "", fmt.Errorf("%w: path escapes storage namespace: %s", domain.ErrValidation, relativePath)
	}

	// Clean("") is ".", which is not a useful relative path — normalise it away
	// so callers can test for the empty string to mean "the namespace root".
	clean := strings.TrimPrefix(slashpath.Clean("/"+slashed), "/")
	if clean == "." {
		return "", nil
	}

	return clean, nil
}

// stateTTL bounds how long a signed OAuth state stays valid. The window only
// needs to cover a user completing a consent screen.
const stateTTL = 15 * time.Minute

// SignState builds a tamper-evident OAuth state parameter.
//
// The state carries the identity of the user who started the flow, so it MUST
// NOT be forgeable: the callback is unauthenticated (the provider redirects the
// browser to it) and trusts whatever identity the state names. An attacker who
// could mint a state for someone else's user ID would be able to attach their
// own cloud account to that user — every subsequent sync would then upload the
// victim's files into the attacker's drive.
//
// Format: base64url(userID|folderName|expiry|nonce) + "." + base64url(HMAC)
func SignState(secret, userID, folderName string) (string, error) {
	nonceBytes := make([]byte, 16)
	if _, err := rand.Read(nonceBytes); err != nil {
		return "", fmt.Errorf("generating state nonce: %w", err)
	}

	payload := strings.Join([]string{
		userID,
		folderName,
		strconv.FormatInt(time.Now().Add(stateTTL).Unix(), 10),
		hex.EncodeToString(nonceBytes),
	}, "|")

	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return encoded + "." + base64.RawURLEncoding.EncodeToString(stateMAC(secret, encoded)), nil
}

// VerifyState checks a state's signature and expiry, returning the values it
// carries. Every failure path returns the same generic error so the endpoint
// does not become an oracle for which part was wrong.
func VerifyState(secret, state string) (userID, folderName string, err error) {
	encoded, sig, found := strings.Cut(state, ".")
	if !found {
		return "", "", fmt.Errorf("invalid state parameter")
	}

	gotMAC, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil {
		return "", "", fmt.Errorf("invalid state parameter")
	}
	if !hmac.Equal(gotMAC, stateMAC(secret, encoded)) {
		return "", "", fmt.Errorf("invalid state parameter")
	}

	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return "", "", fmt.Errorf("invalid state parameter")
	}

	parts := strings.Split(string(raw), "|")
	if len(parts) != 4 {
		return "", "", fmt.Errorf("invalid state parameter")
	}

	expiry, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || time.Now().Unix() > expiry {
		return "", "", fmt.Errorf("invalid state parameter")
	}

	return parts[0], parts[1], nil
}

// stateMAC computes the HMAC-SHA256 tag over the encoded payload.
func stateMAC(secret, encoded string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(encoded))
	return mac.Sum(nil)
}

// failsafeProvider is returned when storage initialization fails.
// It implements StorageProvider but returns the initialization error on all operations.
type failsafeProvider struct {
	err error
}

func (p *failsafeProvider) Upload(_ context.Context, _ string, _ string, _ []byte) error {
	return p.err
}
func (p *failsafeProvider) Download(_ context.Context, _ string, _ string) ([]byte, error) {
	return nil, p.err
}
func (p *failsafeProvider) Delete(_ context.Context, _ string, _ string) error {
	return p.err
}
func (p *failsafeProvider) List(_ context.Context, _ string, _ string) ([]string, error) {
	return nil, p.err
}
func (p *failsafeProvider) Info() ProviderInfo {
	return ProviderInfo{Provider: "local", Available: false}
}
