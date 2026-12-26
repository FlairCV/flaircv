// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package middleware

import (
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

// SlogLogger logs each HTTP request using the structured slog logger.
// Includes request_id, method, path, status, latency, and user_id (if authenticated).
func SlogLogger() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			err := next(c)
			if err != nil {
				c.Error(err)
			}

			latency := time.Since(start)
			request := c.Request()
			response := c.Response()

			attrs := []slog.Attr{
				slog.String("method", request.Method),
				slog.String("path", redactLoggedPath(request.URL.Path)),
				slog.Int("status", response.Status),
				slog.Duration("latency", latency),
				slog.String("remote_addr", request.RemoteAddr),
			}

			if requestID, ok := c.Get(RequestIDContextKey).(string); ok {
				attrs = append(attrs, slog.String("request_id", requestID))
			}

			if userID, ok := c.Get("user_id").(string); ok {
				attrs = append(attrs, slog.String("user_id", userID))
			}

			level := slog.LevelInfo
			if response.Status >= 500 {
				level = slog.LevelError
			} else if response.Status >= 400 {
				level = slog.LevelWarn
			}

			slog.LogAttrs(request.Context(), level, "http_request", attrs...)

			return nil
		}
	}
}

var (
	redactedPathsMu      sync.RWMutex
	redactedPathPrefixes []string
)

// RedactPathPrefix makes request logs hide whatever follows prefix in a path,
// for routes whose path carries a secret. Register at startup.
func RedactPathPrefix(prefix string) {
	redactedPathsMu.Lock()
	defer redactedPathsMu.Unlock()
	redactedPathPrefixes = append(redactedPathPrefixes, prefix)
}

// redactLoggedPath hides secrets carried in a request path: logged as is, the
// log would hold working secrets.
func redactLoggedPath(path string) string {
	redactedPathsMu.RLock()
	defer redactedPathsMu.RUnlock()
	for _, prefix := range redactedPathPrefixes {
		if strings.HasPrefix(path, prefix) {
			return prefix + "[redacted]"
		}
	}
	return path
}
