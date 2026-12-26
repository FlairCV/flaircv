// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package server

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/flaircv/flaircv/backend/internal/ai"
)

// aiProviderFailure explains a failed model call to the person who configured
// the provider. It never answers 401, which the web app reads as signed out.
func aiProviderFailure(err error) (int, string, bool) {
	var pe *ai.ProviderError
	if !errors.As(err, &pe) {
		return 0, "", false
	}
	if pe.Status == 0 {
		return http.StatusBadGateway, "Could not reach your AI provider. Check the endpoint under Settings > AI Provider.", true
	}
	return http.StatusBadGateway, fmt.Sprintf(
		"Your AI provider refused the request (HTTP %d). Check the key, model and endpoint under Settings > AI Provider.", pe.Status), true
}
