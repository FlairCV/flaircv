// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package email

import (
	"context"
	"log/slog"
)

// stdoutSender is the OSS email sender that logs messages to stdout.
// Self-hosters can see reset tokens and other transactional emails in the
// application logs. This is intentional for self-hosted environments.
type stdoutSender struct {
	logger *slog.Logger
}

// NewSender returns a log-only email sender in the OSS build.
// Emails are printed to stdout as structured log entries.
func NewSender(_ Config) Sender {
	return &stdoutSender{
		logger: slog.Default(),
	}
}

// Send logs the email to stdout instead of delivering it.
func (s *stdoutSender) Send(_ context.Context, message Message) error {
	s.logger.Info("email_send [oss: logged to stdout]",
		slog.String("to", message.To),
		slog.String("subject", message.Subject),
		slog.String("text", message.Text),
	)
	return nil
}

// Reconfigure is a no-op for the OSS stdout sender.
func (s *stdoutSender) Reconfigure(_ Config) {}

// Close is a no-op for the OSS stdout sender.
func (s *stdoutSender) Close() {}
