// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type ossFeedbackSubmitter struct{}

// NewFeedbackSubmitter returns a stub that rejects all feedback submissions.
// The feedback feature is Enterprise Edition only.
func NewFeedbackSubmitter() FeedbackSubmitter {
	return &ossFeedbackSubmitter{}
}

func (ossFeedbackSubmitter) SubmitFeedback(_ echo.Context) error {
	return echo.NewHTTPError(http.StatusNotFound,
		"Feedback is not available in this edition.")
}
