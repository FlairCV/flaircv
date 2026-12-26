// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import "testing"

func TestChromeProbeRetriesUntilItSucceeds(t *testing.T) {
	calls := 0
	c := &chromeProbe{probe: func() bool { calls++; return calls > 1 }}

	if c.Ready() {
		t.Fatal("first probe fails, so Chrome is not ready")
	}
	if !c.Ready() || !c.Ready() {
		t.Fatal("a later probe succeeds and is remembered")
	}
	if calls != 2 {
		t.Fatalf("probed %d times, want 2", calls)
	}
}
