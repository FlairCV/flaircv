// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/jobs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parseUTC(t *testing.T, s string) time.Time {
	t.Helper()
	parsed, err := time.Parse("2006-01-02 15:04:05", s)
	require.NoError(t, err)
	return parsed
}

func TestNextRunTime(t *testing.T) {
	tests := []struct {
		name string
		now  string
		want string
	}{
		{"before the run on the 1st", "2026-02-01 00:00:00", "2026-02-01 00:03:00"},
		{"one second before the run", "2026-02-01 00:02:59", "2026-02-01 00:03:00"},
		{"exactly at the run time moves to tomorrow", "2026-02-01 00:03:00", "2026-02-02 00:03:00"},
		{"just after the run", "2026-02-01 00:03:01", "2026-02-02 00:03:00"},
		{"runs every day, not just on the 1st", "2026-02-14 12:00:00", "2026-02-15 00:03:00"},
		{"rolls over the year", "2026-12-31 23:59:00", "2027-01-01 00:03:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nextRunTime(parseUTC(t, tt.now), 0, 3)
			assert.True(t, got.Equal(parseUTC(t, tt.want)), "got %s", got)
		})
	}
}

func TestNextRunTime_HonoursConfiguredClock(t *testing.T) {
	got := nextRunTime(parseUTC(t, "2026-02-01 00:03:00"), 2, 30)

	assert.True(t, got.Equal(parseUTC(t, "2026-02-01 02:30:00")), "got %s", got)
}

func TestNextSweepDelay(t *testing.T) {
	tests := []struct {
		name       string
		now        string
		lastFailed bool
		want       time.Duration
	}{
		{"a healthy sweep waits for the next run", "2026-02-01 00:04:00", false, 23*time.Hour + 59*time.Minute},
		{"a failed sweep retries soon", "2026-02-01 00:04:00", true, creditExpiryRetryDelay},
		{"a failed sweep never waits past the next run", "2026-02-01 00:00:00", true, 3 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, nextSweepDelay(parseUTC(t, tt.now), 0, 3, tt.lastFailed))
		})
	}
}

func newSchedulerWorker(cfg *config.Config, sweep func(context.Context, string) error) *CreditExpiryWorker {
	return &CreditExpiryWorker{cfg: config.NewHolder(cfg, ""), sweep: sweep}
}

func TestCreditExpiryWorker_RunSweepReportsFailure(t *testing.T) {
	w := newSchedulerWorker(&config.Config{}, func(context.Context, string) error {
		return errors.New("database unreachable")
	})

	assert.True(t, w.runSweep(context.Background(), jobs.TriggerSchedule))
}

func TestCreditExpiryWorker_RunSweepSuccess(t *testing.T) {
	w := newSchedulerWorker(&config.Config{}, func(context.Context, string) error { return nil })

	assert.False(t, w.runSweep(context.Background(), jobs.TriggerSchedule))
}

func TestCreditExpiryWorker_DisabledSkipsSweep(t *testing.T) {
	swept := false
	w := newSchedulerWorker(&config.Config{CreditExpiryDisabled: true}, func(context.Context, string) error {
		swept = true
		return nil
	})

	assert.False(t, w.runSweep(context.Background(), jobs.TriggerSchedule))
	assert.False(t, swept)
}

// Run must sweep immediately at boot, so a server that was down over the 1st
// catches up as soon as it starts, and must stop when ctx is cancelled. In OSS it
// returns at once without sweeping.
func TestCreditExpiryWorker_RunSweepsAtBootAndStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var triggers []string
	w := newSchedulerWorker(&config.Config{}, func(_ context.Context, trigger string) error {
		triggers = append(triggers, trigger)
		cancel()
		return nil
	})

	done := make(chan struct{})
	go func() {
		w.Run(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop after ctx was cancelled")
	}

	if creditExpirySupported {
		assert.Equal(t, []string{jobs.TriggerBoot}, triggers)
	} else {
		assert.Empty(t, triggers)
	}
}

func TestCreditExpiryWorker_JobDefinition(t *testing.T) {
	w := newSchedulerWorker(&config.Config{CreditExpiryRunAt: "02:30"}, nil)

	def := w.Job()

	assert.Equal(t, CreditExpiryJobID, def.ID)
	assert.Equal(t, "Credit expiry", def.Name)
	assert.Equal(t, "Daily at 02:30 UTC and at server start", def.Schedule)
	assert.Equal(t, 25*time.Hour, def.MaxRunInterval)
	assert.True(t, def.NextRun.After(time.Now()))
	assert.False(t, def.Disabled)
}

func TestCreditExpiryWorker_JobDefinitionReflectsKillSwitch(t *testing.T) {
	w := newSchedulerWorker(&config.Config{CreditExpiryDisabled: true}, nil)

	assert.True(t, w.Job().Disabled)
}
