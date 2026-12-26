// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import "github.com/labstack/echo/v4"

// FeedbackSubmitter handles user-submitted feedback (bug reports,
// suggestions). Implementation is provided by build-tagged code:
// the enterprise edition emails the report to the configured feedback
// address; the OSS edition rejects it as unavailable.
type FeedbackSubmitter interface {
	SubmitFeedback(c echo.Context) error
}
