// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package main

import (
	"github.com/flaircv/flaircv/backend/internal/config"
	"github.com/flaircv/flaircv/backend/internal/email"
	"github.com/flaircv/flaircv/backend/internal/handler"
	"github.com/flaircv/flaircv/backend/internal/ratelimit"
)

// wireFeedbackSubmitter returns the OSS stub: feedback is Enterprise only.
func wireFeedbackSubmitter(_ *config.Holder, _ email.Sender, _ ratelimit.RateLimiter) handler.FeedbackSubmitter {
	return handler.NewFeedbackSubmitter()
}
