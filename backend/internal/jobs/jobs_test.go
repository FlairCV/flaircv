// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package jobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/flaircv/flaircv/backend/internal/service/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAction(t *testing.T) {
	assert.Equal(t, "job.credit_expiry.run", Action("credit_expiry"))
}

func TestRecord_SuccessfulRun(t *testing.T) {
	logger := &testutil.MockAuditLogger{}

	Record(context.Background(), logger, Run{
		JobID:    "credit_expiry",
		Trigger:  TriggerBoot,
		Status:   StatusSuccess,
		Duration: 1500 * time.Millisecond,
		Summary:  map[string]interface{}{"users_expired": 3},
	})

	require.Len(t, logger.Events, 1)
	event := logger.Events[0]
	assert.Equal(t, "worker", event.ActorType)
	assert.Equal(t, EventType, event.EventType)
	assert.Equal(t, "job.credit_expiry.run", event.Action)
	assert.Equal(t, "job", event.ResourceType)
	assert.Equal(t, "credit_expiry", event.Metadata["job"])
	assert.Equal(t, StatusSuccess, event.Metadata["status"])
	assert.Equal(t, TriggerBoot, event.Metadata["trigger"])
	assert.Equal(t, int64(1500), event.Metadata["duration_ms"])
	assert.Equal(t, map[string]interface{}{"users_expired": 3}, event.Metadata["summary"])
	assert.NotContains(t, event.Metadata, "error")
}

func TestRecord_FailedRunKeepsTheError(t *testing.T) {
	logger := &testutil.MockAuditLogger{}

	Record(context.Background(), logger, Run{
		JobID:  "credit_expiry",
		Status: StatusFailed,
		Err:    errors.New("database unreachable"),
	})

	require.Len(t, logger.Events, 1)
	assert.Equal(t, "database unreachable", logger.Events[0].Metadata["error"])
}
