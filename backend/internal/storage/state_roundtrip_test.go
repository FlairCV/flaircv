// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package storage

import "testing"

func TestSignStateRoundTrip(t *testing.T) {
	const secret = "test-secret-at-least-32-chars-long!!"

	state, err := SignState(secret, "user-123", "My Folder")
	if err != nil {
		t.Fatalf("SignState: %v", err)
	}

	uid, folder, err := VerifyState(secret, state)
	if err != nil {
		t.Fatalf("VerifyState: %v", err)
	}
	if uid != "user-123" || folder != "My Folder" {
		t.Fatalf("round trip mismatch: got %q %q", uid, folder)
	}

	// A forged state (attacker naming someone else's user ID) must be rejected.
	forged, _ := SignState("wrong-secret", "victim-uuid", "f")
	if _, _, err := VerifyState(secret, forged); err == nil {
		t.Fatal("forged state with wrong secret was accepted")
	}

	// Tampering with the payload must invalidate the signature.
	if _, _, err := VerifyState(secret, "AAAA."+state[len(state)-10:]); err == nil {
		t.Fatal("tampered state was accepted")
	}

	// Two calls must differ (nonce), so states are not replayable by value.
	other, _ := SignState(secret, "user-123", "My Folder")
	if other == state {
		t.Fatal("state is deterministic; nonce not applied")
	}
}
