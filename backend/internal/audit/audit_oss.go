// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"
)

// stdoutLogger is the OSS audit logger that writes events to stdout as
// structured JSON. Self-hosters can consume these with any log aggregator.
type stdoutLogger struct {
	logger *slog.Logger
}

// NewLogger returns a structured-log-only logger in the OSS build.
// Audit events are written to stdout as JSON — no separate database.
func NewLogger(_ Config) Logger {
	return &stdoutLogger{
		logger: slog.Default(),
	}
}

// Log writes an audit event to stdout as structured JSON.
func (l *stdoutLogger) Log(ctx context.Context, event Event) error {
	event = Enrich(ctx, event)
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now().UTC()
	}

	metadataJSON, err := json.Marshal(event.Metadata)
	if err != nil {
		metadataJSON = []byte("{}")
	}

	l.logger.Info("audit_event",
		slog.String("actor_type", event.ActorType),
		slog.String("actor_id", event.ActorID.String()),
		slog.String("actor_email", event.ActorEmail),
		slog.String("event_type", event.EventType),
		slog.String("action", event.Action),
		slog.String("resource_type", event.ResourceType),
		slog.String("resource_id", event.ResourceID.String()),
		slog.String("ip_address", event.IPAddress),
		slog.String("request_id", event.RequestID.String()),
		slog.String("metadata", string(metadataJSON)),
		slog.String("created_at", event.CreatedAt.Format(time.RFC3339)),
	)

	return nil
}

// Close is a no-op for the stdout logger.
func (l *stdoutLogger) Close() error {
	return nil
}
