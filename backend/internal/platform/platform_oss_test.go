// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package platform

import (
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRouter_OSS_ReturnsNoopRouter(t *testing.T) {
	router := NewRouter(nil, nil, Config{})
	require.NotNil(t, router)
}

func TestNoopRouter_Register_DoesNotPanic(t *testing.T) {
	router := NewRouter(nil, nil, Config{})
	e := echo.New()
	g := e.Group("/platform/api/v1")

	// Should not panic.
	assert.NotPanics(t, func() {
		router.Register(g)
	})
}
