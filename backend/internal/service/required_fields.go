// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"fmt"
	"strings"

	"github.com/flaircv/flaircv/backend/internal/domain"
)

// requireNotEmptied rejects an update that would blank out a required field.
//
// Updates are partial: a nil value means "no change" and is always fine. A
// required field (a job title, a start date, an institution...) may be
// changed but never emptied, so a value that is empty after trimming is a
// validation error. Optional fields do not use this: for them an empty value
// clears the field.
func requireNotEmptied(field string, value *string) error {
	if value != nil && strings.TrimSpace(*value) == "" {
		return fmt.Errorf("%w: %s cannot be empty", domain.ErrValidation, field)
	}
	return nil
}
