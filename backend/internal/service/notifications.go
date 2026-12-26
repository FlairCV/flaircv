// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/email"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// NotificationItem represents a single notification/hint for the user.
type NotificationItem struct {
	ID          string
	Type        string // "setup"
	Title       string
	Description string
	ActionURL   string
	Dismissable bool
}

// NotificationsResult holds the computed notifications for a user.
type NotificationsResult struct {
	Items       []NotificationItem
	UnreadCount int
}

// NotificationService computes and manages user notifications.
type NotificationService struct {
	queries *repository.Queries
}

// NewNotificationService creates a new notification service.
func NewNotificationService(queries *repository.Queries) *NotificationService {
	return &NotificationService{queries: queries}
}

// setupHint defines a potential setup hint and its condition.
type setupHint struct {
	ID          string
	Title       string
	Description string
	ActionURL   string
	Check       func(row repository.GetNotificationStateRow) bool
}

// sharedSetupHints defines setup hints common to all builds.
// Profile fields like phone, address, LinkedIn, GitHub are intentionally
// omitted — they are optional and surfaced as recommendations in the
// ProfileCompletenessWarning component on the CV generation page.
var sharedSetupHints = []setupHint{
	{
		ID:          "setup_name",
		Title:       "Add your name",
		Description: "Your name is used in generated CVs and cover letters.",
		ActionURL:   "/profile",
		Check:       func(row repository.GetNotificationStateRow) bool { return len(row.EncryptedName) == 0 },
	},
}

// allSetupHints returns the full list of hints for the current build.
// Additional hints (e.g. setup_storage) are provided by
// extraSetupHints() via build-tagged files.
func allSetupHints() []setupHint {
	return append(sharedSetupHints, extraSetupHints()...)
}

// GetNotifications computes the current notifications for a user.
func (s *NotificationService) GetNotifications(ctx context.Context, userID uuid.UUID) (*NotificationsResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetNotificationState(ctx, pgUserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting notification state: %w", err)
	}

	// Parse dismissed hints.
	dismissed := parseDismissedHints(row.DismissedHints)

	// Compute active setup hints.
	var items []NotificationItem
	for _, hint := range allSetupHints() {
		if !hint.Check(row) {
			continue // Condition not met — hint not needed.
		}
		if dismissed[hint.ID] {
			continue // User dismissed this hint.
		}
		items = append(items, NotificationItem{
			ID:          hint.ID,
			Type:        "setup",
			Title:       hint.Title,
			Description: hint.Description,
			ActionURL:   hint.ActionURL,
			Dismissable: true,
		})
	}

	if items == nil {
		items = []NotificationItem{}
	}

	return &NotificationsResult{
		Items:       items,
		UnreadCount: len(items),
	}, nil
}

// DismissNotification dismisses a notification hint for the user.
func (s *NotificationService) DismissNotification(ctx context.Context, userID uuid.UUID, hintID string) error {
	// Validate that the hint ID is known.
	valid := false
	for _, hint := range allSetupHints() {
		if hint.ID == hintID {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("%w: unknown notification ID: %s", domain.ErrValidation, hintID)
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	err := s.queries.DismissHint(ctx, repository.DismissHintParams{
		ID:      pgUserID,
		Column2: hintID,
	})
	if err != nil {
		return fmt.Errorf("dismissing hint: %w", err)
	}

	return nil
}

// NotificationPreferences holds the user's email notification opt-in flags.
type NotificationPreferences struct {
	CVGeneration bool `json:"cv_generation"`
	LowCredit    bool `json:"low_credit"`
	CreditExpiry bool `json:"credit_expiry"`
}

// DefaultNotificationPreferences returns the default preferences.
func DefaultNotificationPreferences() NotificationPreferences {
	return NotificationPreferences{
		CVGeneration: false,
		LowCredit:    false,
		CreditExpiry: true, // opt-out: users should hear about credits they are losing
	}
}

// GetNotificationPreferences returns the user's email notification preferences.
func (s *NotificationService) GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (*NotificationPreferences, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	data, err := s.queries.GetNotificationPreferences(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("getting notification preferences: %w", err)
	}

	prefs := DefaultNotificationPreferences()
	if len(data) > 0 {
		if err := json.Unmarshal(data, &prefs); err != nil {
			return nil, fmt.Errorf("parsing notification preferences: %w", err)
		}
	}

	return &prefs, nil
}

// UpdateNotificationPreferences updates the user's email notification preferences.
func (s *NotificationService) UpdateNotificationPreferences(ctx context.Context, userID uuid.UUID, prefs NotificationPreferences) error {
	data, err := json.Marshal(prefs)
	if err != nil {
		return fmt.Errorf("marshalling notification preferences: %w", err)
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	err = s.queries.UpdateNotificationPreferences(ctx, repository.UpdateNotificationPreferencesParams{
		ID:                      pgUserID,
		NotificationPreferences: data,
	})
	if err != nil {
		return fmt.Errorf("updating notification preferences: %w", err)
	}

	return nil
}

// IsEmailEnabled checks whether a specific email type is enabled for the user.
// templateName should be one of the email.Template* constants.
func (s *NotificationService) IsEmailEnabled(ctx context.Context, userID uuid.UUID, templateName string) bool {
	prefs, err := s.GetNotificationPreferences(ctx, userID)
	if err != nil {
		// On error, default to sending.
		return true
	}

	switch templateName {
	case "generation_complete":
		return prefs.CVGeneration
	case "low_credit":
		return prefs.LowCredit
	case email.TemplateCreditExpiring, email.TemplateCreditsExpired:
		return prefs.CreditExpiry
	default:
		// welcome, password_reset — always send.
		return true
	}
}

// parseDismissedHints parses the JSONB dismissed_hints column into a set.
func parseDismissedHints(data []byte) map[string]bool {
	result := make(map[string]bool)
	if len(data) == 0 {
		return result
	}

	var hints []string
	if err := json.Unmarshal(data, &hints); err != nil {
		return result
	}

	for _, h := range hints {
		result[h] = true
	}
	return result
}
