// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package handler

import (
	"net/http"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFeedback_OSS_ReturnsNotFound(t *testing.T) {
	sub := NewFeedbackSubmitter()
	require.NotNil(t, sub)

	c, _ := newTestEchoContext("POST", "/api/v1/feedback", "")
	err := sub.SubmitFeedback(c)
	require.Error(t, err)

	httpErr, ok := err.(*echo.HTTPError)
	require.True(t, ok, "expected *echo.HTTPError, got %T", err)
	assert.Equal(t, http.StatusNotFound, httpErr.Code)
}
