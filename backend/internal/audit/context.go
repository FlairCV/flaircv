// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package audit

import (
	"context"

	"github.com/google/uuid"
)

// RequestInfo carries per-request attribution that the service layer cannot
// reach on its own: it only receives a context.Context, not the HTTP request.
// The auth middleware populates this; Enrich folds it into outgoing events.
type RequestInfo struct {
	IPAddress string
	UserAgent string

	// ActingAdminID is the administrator acting on the authenticated user's
	// behalf, or uuid.Nil for an ordinary session. Only ever set in builds that
	// support admin act-as sessions.
	ActingAdminID uuid.UUID
}

type requestInfoKey struct{}

// WithRequestInfo returns a context carrying the given request attribution.
func WithRequestInfo(ctx context.Context, info RequestInfo) context.Context {
	return context.WithValue(ctx, requestInfoKey{}, info)
}

// RequestInfoFrom extracts request attribution from the context. It returns
// the zero value when nothing was recorded (background jobs, tests, workers).
func RequestInfoFrom(ctx context.Context) RequestInfo {
	info, _ := ctx.Value(requestInfoKey{}).(RequestInfo)
	return info
}

// Enrich fills in event fields the caller could not know from the context.
// Fields already set on the event win, so an explicit value is never
// overwritten. When an administrator is acting on the user's behalf the event
// gains an "acting_admin_id" metadata key, so the trail shows who really drove
// an action taken on a user's account.
func Enrich(ctx context.Context, event Event) Event {
	info := RequestInfoFrom(ctx)

	if event.IPAddress == "" {
		event.IPAddress = info.IPAddress
	}
	if event.UserAgent == "" {
		event.UserAgent = info.UserAgent
	}

	if info.ActingAdminID != uuid.Nil {
		if event.Metadata == nil {
			event.Metadata = map[string]interface{}{}
		}
		if _, exists := event.Metadata["acting_admin_id"]; !exists {
			event.Metadata["acting_admin_id"] = info.ActingAdminID.String()
		}
	}

	return event
}
