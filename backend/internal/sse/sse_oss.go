// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package sse

import "github.com/google/uuid"

// noopNotifier is the OSS progress notifier. It does nothing — OSS clients
// poll GET /api/v1/jobs/:id every 2 seconds and read the generation_step
// column from the database to track progress.
type noopNotifier struct{}

// NewProgressNotifier returns a no-op notifier for the OSS build.
// Progress is tracked via the generation_step column in job_applications;
// the frontend polls the job endpoint to display step-by-step progress.
func NewProgressNotifier() ProgressNotifier {
	return &noopNotifier{}
}

// Notify is a no-op in OSS. The pipeline writes generation_step to the DB
// directly, and the client reads it via polling.
func (n *noopNotifier) Notify(_ uuid.UUID, _ uuid.UUID, _ Step) error {
	return nil
}

// Close is a no-op for the OSS notifier.
func (n *noopNotifier) Close() error {
	return nil
}
