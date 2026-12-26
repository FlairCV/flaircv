// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package storage

import "testing"

// escapingPaths are the inputs every provider must reject. Archive entry names
// from the ZIP import handler reach Upload verbatim, so these are not
// hypothetical shapes — they are what an attacker puts in the zip.
var escapingPaths = []string{
	"../../../../etc/cron.d/pwn",
	"../outside.txt",
	"a/../../../outside.txt",
	"/../../outside.txt",
	"..",
	"a/b/../../../c",
}

// legitimatePaths must survive normalisation unchanged in meaning. A validator
// that rejects these is as broken as one that accepts the escapes.
var legitimatePaths = map[string]string{
	"cv-data.json":      "cv-data.json",
	"cv/report.pdf":     "cv/report.pdf",
	"/cv/report.pdf":    "cv/report.pdf",
	"./cv/report.pdf":   "cv/report.pdf",
	"cv//report.pdf":    "cv/report.pdf",
	"cv/./report.pdf":   "cv/report.pdf",
	"a/b/../report.pdf": "a/report.pdf",
	"":                  "",
}

func TestNamespacePathRejectsEscapes(t *testing.T) {
	for _, p := range escapingPaths {
		if got, err := NamespacePath(p); err == nil {
			t.Errorf("NamespacePath(%q) = %q, want rejection", p, got)
		}
	}
}

func TestNamespacePathNormalisesLegitimatePaths(t *testing.T) {
	for in, want := range legitimatePaths {
		got, err := NamespacePath(in)
		if err != nil {
			t.Errorf("NamespacePath(%q) rejected a legitimate path: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("NamespacePath(%q) = %q, want %q", in, got, want)
		}
	}
}
