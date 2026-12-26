// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package jobs defines how background jobs describe themselves and report their
// runs, so the platform System page can show every job the same way. A new job
// implements Reporter, calls Record after each run, and is added to
// platform.Config.CronJobs in main.go.
package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/flaircv/flaircv/backend/internal/audit"
)

// EventType is the audit event category for job runs.
const EventType = "job"

// What started a run.
const (
	TriggerBoot     = "boot"
	TriggerSchedule = "schedule"
	TriggerRetry    = "retry"
)

// How a run ended. A warning means the job finished its main work but something
// secondary failed, such as sending an email.
const (
	StatusSuccess = "success"
	StatusWarning = "warning"
	StatusFailed  = "failed"
)

// Definition describes a job for the System page. It is rebuilt on every read so
// a hot-reloaded config shows immediately.
type Definition struct {
	ID          string // stable identifier, part of the audit action
	Name        string
	Description string
	Schedule    string // human readable, e.g. "Daily at 00:03 UTC"
	NextRun     time.Time
	// MaxRunInterval is how long the job may go without a recorded run before it
	// is reported as late.
	MaxRunInterval time.Duration
	Disabled       bool
}

// Check is a live health figure read at request time, independent of the run
// history, so it still works when the audit database is unavailable.
type Check struct {
	Label string
	Value string
	OK    bool
}

// Reporter is implemented by every job shown on the System page.
type Reporter interface {
	Job() Definition
	Checks(ctx context.Context) ([]Check, error)
}

// Run is the outcome of one job run.
type Run struct {
	JobID    string
	Trigger  string
	Status   string
	Duration time.Duration
	Summary  map[string]interface{} // job-specific counts; must not contain personal data
	Err      error
}

// Action returns the audit action that a job's runs are stored under.
func Action(jobID string) string {
	return "job." + jobID + ".run"
}

// Record writes a run to the logs and the audit database, so a run can be seen
// from any server instance and survives a restart. Audit writes are fire and
// forget, so a run can be missing from the history during an audit database
// outage even though the job ran.
func Record(ctx context.Context, logger audit.Logger, run Run) {
	metadata := map[string]interface{}{
		"job":         run.JobID,
		"status":      run.Status,
		"trigger":     run.Trigger,
		"duration_ms": run.Duration.Milliseconds(),
		"summary":     run.Summary,
	}
	if run.Err != nil {
		metadata["error"] = run.Err.Error()
	}

	slog.Info("job finished",
		slog.String("job", run.JobID),
		slog.String("status", run.Status),
		slog.String("trigger", run.Trigger),
		slog.Int64("duration_ms", run.Duration.Milliseconds()),
		slog.Any("summary", run.Summary),
	)

	if err := logger.Log(ctx, audit.Event{
		ActorType:    "worker",
		EventType:    EventType,
		Action:       Action(run.JobID),
		ResourceType: "job",
		Metadata:     metadata,
	}); err != nil {
		slog.Error("failed to record job run",
			slog.String("job", run.JobID),
			slog.String("error", err.Error()),
		)
	}
}
