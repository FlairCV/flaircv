// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !enterprise

package storage

import "context"

type ossConnector struct{}

// NewConnector creates the OSS storage connector (returns ErrNotAvailable for all operations).
func NewConnector(_ Config, _ interface{}, _ ...interface{}) Connector {
	return &ossConnector{}
}

func (c *ossConnector) InitiateConnect(_ context.Context, _ string, _ string, _ string) (*ConnectResult, error) {
	return nil, ErrNotAvailable
}

func (c *ossConnector) CompleteConnect(_ context.Context, _ string, _ string, _ string, _ string) error {
	return ErrNotAvailable
}

func (c *ossConnector) GetUserStorageInfo(_ context.Context, _ string) (*UserStorageInfo, error) {
	return &UserStorageInfo{Provider: "platform"}, nil
}

func (c *ossConnector) Disconnect(_ context.Context, _ string) error {
	return ErrNotAvailable
}
