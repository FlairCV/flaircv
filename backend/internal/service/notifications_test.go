// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/email"
	"github.com/flaircv/flaircv/backend/internal/repository"

	"github.com/google/uuid"
	pgxmock "github.com/pashagolub/pgxmock/v4"
)

func TestDefaultNotificationPreferences(t *testing.T) {
	prefs := DefaultNotificationPreferences()
	assert.False(t, prefs.CVGeneration)
	assert.False(t, prefs.LowCredit)
	assert.True(t, prefs.CreditExpiry, "credit expiry reminders are opt-out")
}

func TestIsEmailEnabled_CreditExpiry(t *testing.T) {
	tests := []struct {
		name   string
		stored string
		want   bool
	}{
		{"stored JSON without the key keeps the default", `{"cv_generation": false, "low_credit": false}`, true},
		{"opted out", `{"cv_generation": false, "low_credit": false, "credit_expiry": false}`, false},
		{"opted in", `{"cv_generation": false, "low_credit": false, "credit_expiry": true}`, true},
	}

	for _, tt := range tests {
		for _, template := range []string{email.TemplateCreditExpiring, email.TemplateCreditsExpired} {
			t.Run(tt.name+"/"+template, func(t *testing.T) {
				mock, err := pgxmock.NewPool()
				require.NoError(t, err)
				t.Cleanup(mock.Close)
				mock.ExpectQuery("SELECT notification_preferences").
					WithArgs(pgxmock.AnyArg()).
					WillReturnRows(pgxmock.NewRows([]string{"notification_preferences"}).AddRow([]byte(tt.stored)))

				svc := NewNotificationService(repository.New(mock))

				assert.Equal(t, tt.want, svc.IsEmailEnabled(context.Background(), uuid.New(), template))
				assert.NoError(t, mock.ExpectationsWereMet())
			})
		}
	}
}

func TestNotificationPreferences_JSON(t *testing.T) {
	prefs := NotificationPreferences{
		CVGeneration: false,
		LowCredit:    false,
	}

	data, err := json.Marshal(prefs)
	require.NoError(t, err)

	var parsed NotificationPreferences
	err = json.Unmarshal(data, &parsed)
	require.NoError(t, err)

	assert.Equal(t, prefs.CVGeneration, parsed.CVGeneration)
	assert.Equal(t, prefs.LowCredit, parsed.LowCredit)
}

func TestParseDismissedHints(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected map[string]bool
	}{
		{
			name:     "nil input",
			input:    nil,
			expected: map[string]bool{},
		},
		{
			name:     "empty input",
			input:    []byte{},
			expected: map[string]bool{},
		},
		{
			name:     "invalid JSON",
			input:    []byte(`not json`),
			expected: map[string]bool{},
		},
		{
			name:     "valid hints",
			input:    []byte(`["setup_name", "setup_storage"]`),
			expected: map[string]bool{"setup_name": true, "setup_storage": true},
		},
		{
			name:     "empty array",
			input:    []byte(`[]`),
			expected: map[string]bool{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseDismissedHints(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNotificationItem_StructFields(t *testing.T) {
	item := NotificationItem{
		ID:          "setup_name",
		Type:        "setup",
		Title:       "Add your name",
		Description: "Your name is used in generated CVs.",
		ActionURL:   "/profile",
		Dismissable: true,
	}
	assert.Equal(t, "setup_name", item.ID)
	assert.Equal(t, "setup", item.Type)
	assert.True(t, item.Dismissable)
}

func TestNotificationsResult_StructFields(t *testing.T) {
	result := NotificationsResult{
		Items:       []NotificationItem{{ID: "a"}, {ID: "b"}},
		UnreadCount: 2,
	}
	assert.Len(t, result.Items, 2)
	assert.Equal(t, 2, result.UnreadCount)
}

func TestNotificationService_DismissNotification_UnknownHintID(t *testing.T) {
	svc := NewNotificationService(nil)

	err := svc.DismissNotification(nil, uuid.New(), "completely_unknown_hint")
	assert.ErrorIs(t, err, domain.ErrValidation)
}

func TestAllSetupHints(t *testing.T) {
	hints := allSetupHints()
	// Should have at least the shared "setup_name" hint.
	assert.GreaterOrEqual(t, len(hints), 1)

	found := false
	for _, h := range hints {
		if h.ID == "setup_name" {
			found = true
			assert.Equal(t, "Add your name", h.Title)
			assert.Equal(t, "/profile", h.ActionURL)
		}
	}
	assert.True(t, found, "setup_name hint should be present")
}
