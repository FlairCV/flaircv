// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func utc(t *testing.T, s string) time.Time {
	t.Helper()
	parsed, err := time.Parse("2006-01-02 15:04:05", s)
	require.NoError(t, err)
	return parsed
}

func TestCreditExpiryTime_MonthBoundary(t *testing.T) {
	tests := []struct {
		name string
		now  string
		want string
	}{
		{"1st at midnight gets exactly 13 months", "2026-01-01 00:00:00", "2027-02-01 00:00:00"},
		{"2nd gets 12 months plus the rest of the month", "2026-01-02 14:30:00", "2027-02-01 00:00:00"},
		{"mid-month", "2026-01-15 09:00:00", "2027-02-01 00:00:00"},
		{"last second of the month gets just over 12 months", "2026-01-31 23:59:59", "2027-02-01 00:00:00"},
		{"December rolls into the second following year", "2026-12-15 12:00:00", "2028-01-01 00:00:00"},
		{"leap day", "2028-02-29 12:00:00", "2029-03-01 00:00:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CreditExpiryTime(utc(t, tt.now), 12)
			assert.True(t, got.Equal(utc(t, tt.want)), "got %s", got)
			assert.Equal(t, time.UTC, got.Location())
		})
	}
}

func TestCreditExpiryTime_NonUTCInput(t *testing.T) {
	auckland, err := time.LoadLocation("Pacific/Auckland")
	require.NoError(t, err)

	// 01:00 on Feb 1 in Auckland is still Jan 31 in UTC, so the UTC month wins.
	local := time.Date(2026, time.February, 1, 1, 0, 0, 0, auckland)

	assert.True(t, CreditExpiryTime(local, 12).Equal(utc(t, "2027-02-01 00:00:00")))
}

func TestCreditExpiryTime_RespectsConfiguredMonths(t *testing.T) {
	now := utc(t, "2026-03-10 08:00:00")

	assert.True(t, CreditExpiryTime(now, 1).Equal(utc(t, "2026-05-01 00:00:00")))
	assert.True(t, CreditExpiryTime(now, 24).Equal(utc(t, "2028-04-01 00:00:00")))
}

func TestCreditExpiryTime_LifespanBounds(t *testing.T) {
	const day = 24 * time.Hour
	end := utc(t, "2030-01-01 00:00:00")

	for now := utc(t, "2026-01-01 00:00:00"); now.Before(end); now = now.Add(37 * time.Minute) {
		got := CreditExpiryTime(now, 12)
		lifespan := got.Sub(now)

		require.Equal(t, 1, got.Day(), "added at %s", now)
		require.Zero(t, got.Hour()+got.Minute()+got.Second(), "added at %s", now)
		require.GreaterOrEqual(t, lifespan, 365*day, "added at %s", now)
		require.LessOrEqual(t, lifespan, 397*day, "added at %s", now)
	}
}
