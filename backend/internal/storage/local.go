// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

// LocalProvider implements StorageProvider using the local filesystem.
type LocalProvider struct {
	basePath string
}

// NewLocalProvider creates a local filesystem storage provider.
// The basePath directory is created if it does not exist.
func NewLocalProvider(basePath string) (*LocalProvider, error) {
	absPath, err := filepath.Abs(basePath)
	if err != nil {
		return nil, fmt.Errorf("resolving storage base path: %w", err)
	}

	if err := os.MkdirAll(absPath, 0o750); err != nil {
		return nil, fmt.Errorf("creating storage base directory: %w", err)
	}

	return &LocalProvider{basePath: absPath}, nil
}

// Upload stores data at the given path under the user's namespace.
func (p *LocalProvider) Upload(_ context.Context, userID string, path string, data []byte) error {
	fullPath, err := p.userPath(userID, path)
	if err != nil {
		return err
	}

	// Ensure parent directories exist.
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("creating directories for %s: %w", path, err)
	}

	if err := os.WriteFile(fullPath, data, 0o640); err != nil {
		return fmt.Errorf("writing file %s: %w", path, err)
	}

	return nil
}

// Download retrieves data from the given path under the user's namespace.
func (p *LocalProvider) Download(_ context.Context, userID string, path string) ([]byte, error) {
	fullPath, err := p.userPath(userID, path)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Wrap the sentinel: callers distinguish "no blob yet" from a real
			// failure with errors.Is, and a bare formatted string silently sent
			// every local-backed miss down the error branch instead.
			return nil, fmt.Errorf("%w: %s", ErrBlobNotFound, path)
		}
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}

	return data, nil
}

// Delete removes data at the given path under the user's namespace.
func (p *LocalProvider) Delete(_ context.Context, userID string, path string) error {
	fullPath, err := p.userPath(userID, path)
	if err != nil {
		return err
	}

	if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("deleting file %s: %w", path, err)
	}

	return nil
}

// List returns all file paths under the given prefix in the user's namespace.
func (p *LocalProvider) List(_ context.Context, userID string, prefix string) ([]string, error) {
	dir, err := p.userPath(userID, prefix)
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("listing directory %s: %w", prefix, err)
	}

	var paths []string
	for _, entry := range entries {
		if !entry.IsDir() {
			paths = append(paths, filepath.Join(prefix, entry.Name()))
		}
	}

	return paths, nil
}

// Info returns metadata about the local storage provider.
func (p *LocalProvider) Info() ProviderInfo {
	return ProviderInfo{
		Provider:  "local",
		BasePath:  p.basePath,
		Available: true,
	}
}

// userPath constructs the full filesystem path for a user's file, or an error
// if the result would escape the user's namespace.
//
// The previous implementation stripped a single leading "../" with TrimPrefix,
// which a repeated prefix walks straight past: an uploaded archive entry named
// "../../../../etc/cron.d/pwn" resolved outside the storage root and let any
// authenticated user write arbitrary files. Rather than try to scrub the input,
// resolve it and verify containment.
func (p *LocalProvider) userPath(userID string, relativePath string) (string, error) {
	root := filepath.Join(p.basePath, userID)

	rel, err := NamespacePath(relativePath)
	if err != nil {
		return "", err
	}

	full := filepath.Join(root, filepath.FromSlash(rel))

	// Belt and braces, and specific to this provider: NamespacePath works on the
	// path as text, while only the filesystem knows what a path finally resolves
	// to. Confirm the result is genuinely inside the namespace.
	r, err := filepath.Rel(root, full)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: path escapes storage namespace: %s", domain.ErrValidation, relativePath)
	}

	return full, nil
}
