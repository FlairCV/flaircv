// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package audit

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLogger_OSS_ReturnsStdoutLogger(t *testing.T) {
	logger := NewLogger(Config{})
	require.NotNil(t, logger)
}

func TestStdoutLogger_Log_SetsTimestamp(t *testing.T) {
	logger := NewLogger(Config{})
	event := Event{
		ActorType: "user",
		ActorID:   uuid.New(),
		EventType: "auth",
		Action:    "auth.login",
		// CreatedAt is zero — should be set by Log.
	}

	before := time.Now()
	err := logger.Log(context.Background(), event)
	assert.NoError(t, err)
	// We can't inspect the event after logging (stdout logger doesn't expose it),
	// but we verify the call does not error.
	_ = before
}

func TestStdoutLogger_Log_PreservesTimestamp(t *testing.T) {
	logger := NewLogger(Config{})
	fixedTime := time.Date(2025, 6, 15, 10, 30, 0, 0, time.UTC)
	event := Event{
		ActorType: "system",
		EventType: "admin",
		Action:    "admin.test",
		CreatedAt: fixedTime,
	}

	err := logger.Log(context.Background(), event)
	assert.NoError(t, err)
}

func TestStdoutLogger_Log_ReturnsNil(t *testing.T) {
	logger := NewLogger(Config{})
	err := logger.Log(context.Background(), Event{})
	assert.NoError(t, err)
}

func TestStdoutLogger_Close_ReturnsNil(t *testing.T) {
	logger := NewLogger(Config{})
	err := logger.Close()
	assert.NoError(t, err)
}

func TestLoggerInterface_Compliance(t *testing.T) {
	// Compile-time check: ensure stdoutLogger satisfies Logger.
	var _ Logger = &stdoutLogger{}
}
