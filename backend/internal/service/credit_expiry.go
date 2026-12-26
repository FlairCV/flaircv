// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/email"
	"github.com/flaircv/flaircv/backend/internal/jobs"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

// creditExpiryRetryDelay is how soon a failed sweep is retried, instead of
// leaving expired credit unvoided until the next daily run.
const creditExpiryRetryDelay = 15 * time.Minute

// CreditExpiryJobID identifies this job on the System page and in the audit log.
const CreditExpiryJobID = "credit_expiry"

// creditExpiryMaxRunInterval is one daily run plus a margin. A longer gap means
// the job has missed a run.
const creditExpiryMaxRunInterval = 25 * time.Hour

// CreditExpiryWorker voids expired credit lots and sends expiry reminders. It
// runs as a goroutine of the server: every lot expires at 00:00 UTC on the 1st
// of a month, and the sweep selects purely on expires_at <= now(), so it expires
// everything overdue whenever it runs, even after an outage.
type CreditExpiryWorker struct {
	pool          *pgxpool.Pool // holds the session-level advisory lock
	db            TxBeginner    // per-user transactions; the same pool in production
	queries       *repository.Queries
	notifications *NotificationService
	emailSender   email.Sender
	auditLogger   audit.Logger
	cfg           *config.Holder

	// sweep is sweepAll in production. It is a field so tests can exercise the
	// scheduling logic without a database.
	sweep func(ctx context.Context, trigger string) error
}

// NewCreditExpiryWorker creates the worker.
func NewCreditExpiryWorker(
	pool *pgxpool.Pool,
	queries *repository.Queries,
	notifications *NotificationService,
	emailSender email.Sender,
	auditLogger audit.Logger,
	cfg *config.Holder,
) *CreditExpiryWorker {
	w := &CreditExpiryWorker{
		pool:          pool,
		db:            pool,
		queries:       queries,
		notifications: notifications,
		emailSender:   emailSender,
		auditLogger:   auditLogger,
		cfg:           cfg,
	}
	w.sweep = w.sweepAll
	return w
}

// Run sweeps once at boot, then daily at the configured time until ctx is done.
// The boot sweep catches up on any windows missed while the server was down.
func (w *CreditExpiryWorker) Run(ctx context.Context) {
	if !creditExpirySupported {
		return
	}

	failed := w.runSweep(ctx, jobs.TriggerBoot)
	for {
		hour, minute := w.cfg.Get().CreditExpiryRunClock()
		timer := time.NewTimer(nextSweepDelay(time.Now().UTC(), hour, minute, failed))

		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			trigger := jobs.TriggerSchedule
			if failed {
				trigger = jobs.TriggerRetry
			}
			failed = w.runSweep(ctx, trigger)
		}
	}
}

// runSweep reports whether the sweep failed and should be retried early.
func (w *CreditExpiryWorker) runSweep(ctx context.Context, trigger string) bool {
	if w.cfg.Get().CreditExpiryDisabled {
		return false
	}
	if err := w.sweep(ctx, trigger); err != nil {
		slog.Error("credit expiry sweep failed", slog.String("error", err.Error()))
		return true
	}
	return false
}

// Job describes this worker for the platform System page.
func (w *CreditExpiryWorker) Job() jobs.Definition {
	cfg := w.cfg.Get()
	hour, minute := cfg.CreditExpiryRunClock()
	return jobs.Definition{
		ID:             CreditExpiryJobID,
		Name:           "Credit expiry",
		Description:    "Voids expired credits, then sends the 30-day and 7-day expiry reminders.",
		Schedule:       fmt.Sprintf("Daily at %02d:%02d UTC and at server start", hour, minute),
		NextRun:        nextRunTime(time.Now().UTC(), hour, minute),
		MaxRunInterval: creditExpiryMaxRunInterval,
		Disabled:       cfg.CreditExpiryDisabled,
	}
}

// nextSweepDelay returns how long to wait before the next sweep: until the next
// scheduled run, or the retry delay if the last sweep failed and that is sooner.
func nextSweepDelay(now time.Time, hour, minute int, lastFailed bool) time.Duration {
	wait := nextRunTime(now, hour, minute).Sub(now)
	if lastFailed && wait > creditExpiryRetryDelay {
		return creditExpiryRetryDelay
	}
	return wait
}

// nextRunTime returns the next occurrence of hour:minute UTC strictly after now.
func nextRunTime(now time.Time, hour, minute int) time.Time {
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, time.UTC)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}
