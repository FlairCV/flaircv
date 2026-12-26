// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package domain

import "time"

// CreditExpiryTime returns the absolute expiry instant for credits added at `now`.
// The result is always 00:00:00 UTC on the 1st of the month that is
// (months + 1) months after the month of `now`, guaranteeing expiry on a month
// boundary and a lifespan between just over 12 months and at most 13 months.
func CreditExpiryTime(now time.Time, months int) time.Time {
	y, m, _ := now.UTC().Date()
	return time.Date(y, m+time.Month(months+1), 1, 0, 0, 0, 0, time.UTC)
}
