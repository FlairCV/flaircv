// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package email

import "context"

// Attachment is a binary attachment carried by an email (e.g. user
// feedback screenshots). Enterprise SMTP senders deliver these as
// MIME multipart/mixed parts; other senders may ignore them.
type Attachment struct {
	Filename    string
	ContentType string // e.g. "image/jpeg"
	Data        []byte
}

// Message represents an email to be sent.
type Message struct {
	To      string
	Subject string
	HTML    string
	Text    string

	// ReplyTo is an optional address set as the Reply-To header
	// (e.g. a feedback reporter's address).
	ReplyTo string

	// Attachments, when non-empty, causes the message to be sent as
	// multipart/mixed with each attachment as a base64 part.
	Attachments []Attachment
}

// Sender defines the interface for sending emails.
// Implementation is provided by build-tagged code.
type Sender interface {
	// Send delivers an email message.
	Send(ctx context.Context, message Message) error

	// Reconfigure updates the sender's configuration at runtime.
	// This is called by the config hot-reload mechanism when the config
	// file changes. It is safe for concurrent use.
	Reconfigure(cfg Config)

	// Close gracefully shuts down the sender, flushing any queued emails.
	Close()
}

// Config holds SMTP configuration for the email sender.
type Config struct {
	// Host is the SMTP server hostname.
	Host string

	// Port is the SMTP server port (typically 587 for TLS, 465 for SSL).
	Port int

	// User is the SMTP authentication username.
	User string

	// Password is the SMTP authentication password.
	Password string

	// From is the sender email address.
	From string

	// FromName is the display name for the sender (e.g., "FlairCV").
	FromName string

	// Encryption is the connection security: "tls", "ssl", or "none".
	Encryption string

	// Enabled controls whether emails are actually sent.
	// When false, emails are logged to stdout instead.
	Enabled bool
}
