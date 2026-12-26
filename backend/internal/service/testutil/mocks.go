// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package testutil

import (
	"context"

	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/email"
)

// MockAuditLogger is a no-op audit logger for tests.
type MockAuditLogger struct {
	Events []audit.Event
}

func (m *MockAuditLogger) Log(_ context.Context, event audit.Event) error {
	m.Events = append(m.Events, event)
	return nil
}

func (m *MockAuditLogger) Close() error {
	return nil
}

// MockEmailSender is a no-op email sender for tests.
type MockEmailSender struct {
	SentMessages []email.Message
}

func (m *MockEmailSender) Send(_ context.Context, msg email.Message) error {
	m.SentMessages = append(m.SentMessages, msg)
	return nil
}

func (m *MockEmailSender) Reconfigure(_ email.Config) {}

func (m *MockEmailSender) Close() {}
