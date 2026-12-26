// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package ai

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The frontends keep hand-written copies of AllPipelineSteps(). Nothing links
// them to this package, so adding a step here does not add it there — and both
// prompt screens render strictly by iterating their own copy, so a step the
// copy omits is invisible rather than merely unstyled.
//
// That is not hypothetical. polish_education and polish_custom_section_entry
// were added to AllPipelineSteps(), given prompts in the templates repo and
// wired into the polish services, while the platform admin's STEP_CATEGORIES
// was never updated. The templates synced correctly and still could not be
// seen, activated or edited from the admin UI, alongside five older steps
// (polish_experience, polish_profile_summary, grammar_check_custom_section,
// recover_accomplishments, select_experience_details) that had drifted out the
// same way and gone unnoticed for as long.
//
// These tests read the frontend sources and fail the build when a step is
// missing from a copy, so the next added step is caught at CI time instead of
// by a user hitting "no active prompt template for <step>".

// --- Shared helpers (also used by the enterprise-only platform mirror test) ---

// monorepoRoot walks up from the package directory looking for the checkout
// root, identified as the directory holding both backend/ and apps/. Returns
// "" when there is no such ancestor, which means the Go module was checked out
// on its own and the frontend sources are simply not here to compare against.
func monorepoRoot() string {
	dir, err := filepath.Abs(".")
	if err != nil {
		return ""
	}
	for i := 0; i < 10; i++ {
		if isDir(filepath.Join(dir, "backend")) && isDir(filepath.Join(dir, "apps")) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// readMirrorSource reads a frontend file that mirrors AllPipelineSteps().
//
// A checkout without apps/ skips: there is nothing to drift against. A checkout
// with apps/ but without this particular file fails, because that means the
// file was moved or deleted and the drift check silently stopped guarding
// anything — the failure is the signal to repoint or remove it.
func readMirrorSource(t *testing.T, rel string) string {
	t.Helper()

	root := monorepoRoot()
	if root == "" {
		t.Skipf("no monorepo checkout above %s — skipping the %s drift check", ".", rel)
	}

	body, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("cannot read %s: %v\n\n"+
			"This file mirrors ai.AllPipelineSteps(). If it moved, repoint this test at the new path; "+
			"if the mirror is gone, delete the check that reads it.", rel, err)
	}
	return string(body)
}

// sourceBlock returns the text between the first occurrence of open and the
// first occurrence of close after it. Used to scope a search to one declaration
// so that, say, a step named only in a comment elsewhere in the file cannot
// satisfy an assertion about STEP_CATEGORIES.
func sourceBlock(t *testing.T, src, name, open, closing string) string {
	t.Helper()

	start := strings.Index(src, open)
	if start < 0 {
		t.Fatalf("could not locate %s: no %q in the source.\n\n"+
			"The declaration was renamed or reformatted. Update this test to match it — "+
			"do not delete the assertion, it is the only thing keeping the list honest.", name, open)
	}
	rest := src[start+len(open):]
	end := strings.Index(rest, closing)
	if end < 0 {
		t.Fatalf("could not locate the end of %s: no %q after %q.\n\n"+
			"The declaration was reformatted; update this test to match it.", name, closing, open)
	}
	return rest[:end]
}

// quotedStepRE matches the single-quoted step identifiers both frontends use.
var quotedStepRE = regexp.MustCompile(`'([a-z][a-z0-9_]*)'`)

// assertCoversEveryStep fails with the exact list of missing steps when block
// does not name every step in AllPipelineSteps(). The `contains` closure says
// how a step is spelled in this particular block — quoted in an array, or as a
// bare `step_name:` key in a Record.
func assertCoversEveryStep(t *testing.T, block, name string, contains func(step string) string) {
	t.Helper()

	var missing []string
	for _, step := range AllPipelineSteps() {
		if !strings.Contains(block, contains(string(step))) {
			missing = append(missing, string(step))
		}
	}
	if len(missing) > 0 {
		t.Errorf("%s is missing %d pipeline step(s): %s\n\n"+
			"Every step in ai.AllPipelineSteps() must appear here or it cannot be seen in the UI. "+
			"Add the missing step(s) to that declaration.", name, len(missing), strings.Join(missing, ", "))
	}
}

// assertNoUnknownSteps fails when a block names something that is not a real
// pipeline step — a typo, or an entry left behind after a step was renamed or
// removed on the Go side.
func assertNoUnknownSteps(t *testing.T, block, name string) {
	t.Helper()

	var unknown []string
	seen := map[string]bool{}
	for _, match := range quotedStepRE.FindAllStringSubmatch(block, -1) {
		candidate := match[1]
		if seen[candidate] || ValidPipelineStep(candidate) {
			continue
		}
		seen[candidate] = true
		unknown = append(unknown, candidate)
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		t.Errorf("%s names %d value(s) that are not pipeline steps: %s\n\n"+
			"Either the step was renamed or removed in ai.AllPipelineSteps() and this list was not "+
			"updated, or it is a typo — a step spelled wrong here resolves to no template at runtime.",
			name, len(unknown), strings.Join(unknown, ", "))
	}
}

// --- Web app (OSS): the user-facing custom prompt overrides page ---

// A step missing from this list cannot be overridden by the user: the page maps
// over PIPELINE_STEPS to render one card per step, so an absent step has no
// card, no editor and no way to reach the custom-template API for it.
func TestWebPromptsPageCoversEveryPipelineStep(t *testing.T) {
	const rel = "apps/web/src/app/routes/prompts/index.tsx"
	src := readMirrorSource(t, rel)

	// The PipelineStep union above this array is checked by tsc: an entry the
	// union does not list fails the typecheck, and a union member the array
	// omits is exactly what this assertion catches. So the array is the only
	// copy that needs reading here.
	block := sourceBlock(t, src, "PIPELINE_STEPS in "+rel, "const PIPELINE_STEPS: {", "\n];")

	assertCoversEveryStep(t, block, rel+" PIPELINE_STEPS", func(step string) string {
		return "step: '" + step + "'"
	})
	assertNoUnknownSteps(t, block, rel+" PIPELINE_STEPS")
}
