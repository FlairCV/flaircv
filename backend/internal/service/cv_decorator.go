// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"

	"github.com/google/uuid"
)

// CVDecorator lets an edition add content to a generated CV without changing
// the stored template output. The OSS edition uses noopCVDecorator.
type CVDecorator interface {
	// AfterRender runs after a CV has been rendered and stored. Failures are
	// the decorator's to log: rendering has already succeeded.
	AfterRender(ctx context.Context, userID, jobID, cvID uuid.UUID, i18n CVI18n)
	// Decorate returns html with any edition-specific sections added. It runs
	// on every read that hands CV HTML to the browser or the PDF renderer, so
	// what it adds can change without a re-render. It must return html
	// unchanged when it has nothing to add or fails.
	Decorate(ctx context.Context, userID, cvID uuid.UUID, html string) string
}

// ApplicationDeletionHook is told when a job application has been deleted, so
// an edition can remove data it keeps outside the application's own rows.
type ApplicationDeletionHook interface {
	OnApplicationDeleted(ctx context.Context, userID, jobID uuid.UUID)
}

type noopCVDecorator struct{}

func (noopCVDecorator) AfterRender(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, CVI18n) {}

func (noopCVDecorator) Decorate(_ context.Context, _, _ uuid.UUID, html string) string {
	return html
}

type noopApplicationDeletionHook struct{}

func (noopApplicationDeletionHook) OnApplicationDeleted(context.Context, uuid.UUID, uuid.UUID) {}
