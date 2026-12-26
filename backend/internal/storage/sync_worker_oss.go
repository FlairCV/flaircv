// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package storage

import "context"

// SyncWorker is a no-op sync worker stub.
type SyncWorker struct{}

// NewSyncWorker returns a no-op sync worker.
func NewSyncWorker(_ *SyncService, _ interface{}) *SyncWorker {
	return &SyncWorker{}
}

// Run is a no-op — returns immediately.
func (w *SyncWorker) Run(_ context.Context) {}

// PurgeWorker is a no-op purge worker stub.
type PurgeWorker struct{}

// NewPurgeWorker returns a no-op purge worker.
func NewPurgeWorker(_ *SyncService, _ interface{}) *PurgeWorker {
	return &PurgeWorker{}
}

// Run is a no-op — returns immediately.
func (w *PurgeWorker) Run(_ context.Context) {}
