// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/flaircv/flaircv/backend/internal/middleware"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/service"
	"github.com/google/uuid"
	pgxmock "github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// storedPrefs matches the JSON written to the notification_preferences column.
type storedPrefs struct {
	want service.NotificationPreferences
}

func (m storedPrefs) Match(v interface{}) bool {
	data, ok := v.([]byte)
	if !ok {
		return false
	}
	var got service.NotificationPreferences
	return json.Unmarshal(data, &got) == nil && got == m.want
}

func TestUpdateNotificationPreferences_CreditExpiry(t *testing.T) {
	tests := []struct {
		name   string
		stored string
		body   string
		want   bool
	}{
		{
			name:   "an older client omitting the key keeps an opt-out",
			stored: `{"cv_generation": false, "low_credit": false, "credit_expiry": false}`,
			body:   `{"cv_generation": true, "low_credit": false}`,
			want:   false,
		},
		{
			name:   "an older client omitting the key keeps the default",
			stored: `{"cv_generation": false, "low_credit": false}`,
			body:   `{"cv_generation": true, "low_credit": false}`,
			want:   true,
		},
		{
			name:   "a request can opt out",
			stored: `{"cv_generation": false, "low_credit": false, "credit_expiry": true}`,
			body:   `{"cv_generation": true, "low_credit": false, "credit_expiry": false}`,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock, err := pgxmock.NewPool()
			require.NoError(t, err)
			t.Cleanup(mock.Close)

			mock.ExpectQuery("SELECT notification_preferences").
				WithArgs(pgxmock.AnyArg()).
				WillReturnRows(pgxmock.NewRows([]string{"notification_preferences"}).AddRow([]byte(tt.stored)))
			mock.ExpectExec("UPDATE users").
				WithArgs(pgxmock.AnyArg(), storedPrefs{want: service.NotificationPreferences{
					CVGeneration: true,
					CreditExpiry: tt.want,
				}}).
				WillReturnResult(pgxmock.NewResult("UPDATE", 1))

			h := NewNotificationHandler(service.NewNotificationService(repository.New(mock)))
			c, rec := newTestEchoContext(http.MethodPut, "/api/v1/settings/notification-preferences", tt.body)
			c.Set(middleware.UserIDContextKey, uuid.New())

			require.NoError(t, h.UpdateNotificationPreferences(c))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
