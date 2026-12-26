// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"context"
	"testing"

	"github.com/flaircv/flaircv/backend/internal/storage"
	"github.com/google/uuid"
)

// ossProvider is a minimal StorageProvider identity for the seam test.
type ossProvider struct{}

func (p *ossProvider) Upload(context.Context, string, string, []byte) error { return nil }
func (p *ossProvider) Download(context.Context, string, string) ([]byte, error) {
	return nil, storage.ErrBlobNotFound
}
func (p *ossProvider) Delete(context.Context, string, string) error { return nil }
func (p *ossProvider) List(context.Context, string, string) ([]string, error) {
	return nil, nil
}
func (p *ossProvider) Info() storage.ProviderInfo {
	return storage.ProviderInfo{Provider: "local", Available: true}
}

// The OSS seam must return the platform provider unconditionally.
//
// There is no bring-your-own storage in OSS, so the platform provider is the
// user's storage rather than a fallback — and unlike the enterprise path, it can
// never fail to resolve. If this ever starts returning an error, every OSS
// storage status, export and import breaks at once.
func TestOSSAlwaysResolvesToPlatformStorage(t *testing.T) {
	platform := &ossProvider{}

	got, err := resolveUserProvider(context.Background(), nil, platform, uuid.New())
	if err != nil {
		t.Fatalf("the OSS seam must never fail to resolve: %v", err)
	}
	if got != storage.StorageProvider(platform) {
		t.Fatal("the OSS seam did not return the platform provider")
	}
}
