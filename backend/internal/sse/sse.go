// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

// Package sse provides the ProgressNotifier interface for real-time generation
// progress updates. Implementation is provided by build-tagged code.
package sse

import "github.com/google/uuid"

// Step represents a named pipeline step for progress tracking.
type Step string

// Pipeline steps in execution order.
const (
	StepParsingJob               Step = "parsing_job"
	StepResearchingCompany       Step = "researching_company"
	StepSelectingAccomplishments Step = "selecting_accomplishments"
	StepSelectingDetails         Step = "selecting_details"
	StepAssemblingCV             Step = "assembling_cv"
	StepRendering                Step = "rendering"
)

// ProgressNotifier sends generation progress updates to connected clients.
// Implementation is provided by build-tagged code.
type ProgressNotifier interface {
	// Notify sends a progress update for the given job application.
	// Implementations must be non-blocking and safe for concurrent use.
	Notify(userID uuid.UUID, jobID uuid.UUID, step Step) error

	// Close releases resources held by the notifier.
	Close() error
}
