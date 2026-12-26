// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package audit

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestEvent_FieldsAreAccessible(t *testing.T) {
	e := Event{
		ActorType:    "user",
		ActorID:      uuid.New(),
		ActorEmail:   "test@example.com",
		EventType:    "auth",
		Action:       "auth.login",
		ResourceType: "user",
		ResourceID:   uuid.New(),
		IPAddress:    "127.0.0.1",
		UserAgent:    "TestAgent/1.0",
		RequestID:    uuid.New(),
		Metadata:     map[string]interface{}{"key": "value"},
	}

	assert.Equal(t, "user", e.ActorType)
	assert.Equal(t, "test@example.com", e.ActorEmail)
	assert.Equal(t, "auth", e.EventType)
	assert.Equal(t, "auth.login", e.Action)
	assert.Equal(t, "user", e.ResourceType)
	assert.Equal(t, "127.0.0.1", e.IPAddress)
	assert.Equal(t, "TestAgent/1.0", e.UserAgent)
	assert.NotNil(t, e.Metadata)
}
