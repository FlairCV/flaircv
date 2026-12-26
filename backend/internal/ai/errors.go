// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package ai

// ProviderError is a failed call to a model provider. Status is the HTTP status
// it answered with, or 0 when it could not be reached.
type ProviderError struct {
	Status int
	Err    error
}

func (e *ProviderError) Error() string { return e.Err.Error() }

func (e *ProviderError) Unwrap() error { return e.Err }
