// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// TemplateSyncService clones/pulls a public git repository on startup and
// syncs prompt templates, CV templates, and banned words into the database.
// This service is read-only (no write-back to git, no authentication).
type TemplateSyncService struct {
	queries   *repository.Queries
	repoURL   string
	localPath string
	branch    string

	mu        sync.RWMutex
	lastError error
	lastSync  time.Time
}

// NewTemplateSyncService creates a new sync service. Pass empty repoURL to disable.
func NewTemplateSyncService(queries *repository.Queries, repoURL, localPath, branch string) *TemplateSyncService {
	if branch == "" {
		branch = "main"
	}
	return &TemplateSyncService{
		queries:   queries,
		repoURL:   repoURL,
		localPath: localPath,
		branch:    branch,
	}
}

// IsConfigured returns true if a repo URL was provided.
func (s *TemplateSyncService) IsConfigured() bool {
	return s.repoURL != ""
}

// LastError returns the error from the last sync attempt (nil = success).
func (s *TemplateSyncService) LastError() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastError
}

// LastSync returns the timestamp of the last sync attempt.
func (s *TemplateSyncService) LastSync() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastSync
}

// SyncOnStartup clones or pulls the repo, then syncs all content to the database.
func (s *TemplateSyncService) SyncOnStartup(ctx context.Context) error {
	if !s.IsConfigured() {
		return nil
	}

	slog.Info("template sync: starting", slog.String("repo", s.repoURL), slog.String("path", s.localPath))

	if err := s.cloneOrPull(ctx); err != nil {
		s.setResult(err)
		return err
	}

	promptCount, err := s.syncPrompts(ctx)
	if err != nil {
		s.setResult(err)
		return fmt.Errorf("syncing prompts: %w", err)
	}

	templateCount, err := s.syncCVTemplates(ctx)
	if err != nil {
		s.setResult(err)
		return fmt.Errorf("syncing CV templates: %w", err)
	}

	bannedWords, err := s.syncBannedWords(ctx)
	if err != nil {
		// Non-fatal — banned words are optional.
		slog.Warn("template sync: failed to sync banned words", slog.String("error", err.Error()))
	}

	slog.Info("template sync: completed",
		slog.Int("prompts", promptCount),
		slog.Int("cv_templates", templateCount),
		slog.Bool("banned_words", bannedWords),
	)

	s.setResult(nil)
	return nil
}

func (s *TemplateSyncService) setResult(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastError = err
	s.lastSync = time.Now()
}

// cloneOrPull clones the repo if not present, otherwise pulls latest.
func (s *TemplateSyncService) cloneOrPull(ctx context.Context) error {
	gitDir := filepath.Join(s.localPath, ".git")
	if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
		return s.pull(ctx)
	}
	return s.clone(ctx)
}

func (s *TemplateSyncService) clone(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "git",
		"-c", "safe.directory="+s.localPath,
		"clone", "--branch", s.branch, "--single-branch",
		s.repoURL, s.localPath,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git clone failed: %w\n%s", err, string(out))
	}
	slog.Info("template sync: repo cloned", slog.String("path", s.localPath))
	return nil
}

func (s *TemplateSyncService) pull(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, "git",
		"-c", "safe.directory="+s.localPath,
		"-C", s.localPath,
		"pull", "origin", s.branch,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git pull failed: %w\n%s", err, string(out))
	}
	slog.Info("template sync: repo pulled", slog.String("output", strings.TrimSpace(string(out))))
	return nil
}

// --- Prompt sync ---

type diskPromptMeta struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ModelHint   string `json:"model_hint"`
	IsActive    bool   `json:"is_active"`
}

func (s *TemplateSyncService) syncPrompts(ctx context.Context) (int, error) {
	promptsDir := filepath.Join(s.localPath, "templates", "prompts")
	entries, err := os.ReadDir(promptsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("reading prompts dir: %w", err)
	}

	synced := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		step := entry.Name()
		dir := filepath.Join(promptsDir, step)

		metaBytes, err := os.ReadFile(filepath.Join(dir, "meta.json"))
		if err != nil {
			slog.Warn("template sync: skipping prompt, cannot read meta.json",
				slog.String("step", step), slog.String("error", err.Error()))
			continue
		}

		var meta diskPromptMeta
		if err := json.Unmarshal(metaBytes, &meta); err != nil {
			slog.Warn("template sync: skipping prompt, malformed meta.json",
				slog.String("step", step), slog.String("error", err.Error()))
			continue
		}

		if meta.Name == "" {
			slog.Warn("template sync: skipping prompt, missing name", slog.String("step", step))
			continue
		}

		promptBytes, err := os.ReadFile(filepath.Join(dir, "prompt.txt"))
		if err != nil || len(promptBytes) == 0 {
			slog.Warn("template sync: skipping prompt, cannot read prompt.txt",
				slog.String("step", step))
			continue
		}

		desc := pgtype.Text{Valid: meta.Description != "", String: meta.Description}
		modelHint := pgtype.Text{Valid: meta.ModelHint != "", String: meta.ModelHint}

		existing, err := s.queries.PlatformGetPromptTemplateByStep(ctx, step)
		if err != nil && err != pgx.ErrNoRows {
			slog.Error("template sync: failed to check existing prompt",
				slog.String("step", step), slog.String("error", err.Error()))
			continue
		}

		if err == pgx.ErrNoRows {
			created, createErr := s.queries.PlatformCreatePromptTemplate(ctx, repository.PlatformCreatePromptTemplateParams{
				PipelineStep: step,
				Name:         meta.Name,
				Description:  desc,
				PromptBody:   string(promptBytes),
				ModelHint:    modelHint,
			})
			if createErr != nil {
				slog.Error("template sync: failed to create prompt",
					slog.String("step", step), slog.String("error", createErr.Error()))
				continue
			}
			if meta.IsActive {
				_ = s.queries.PlatformActivatePromptTemplate(ctx, created.ID)
			}
		} else {
			_, updateErr := s.queries.PlatformUpdatePromptTemplate(ctx, repository.PlatformUpdatePromptTemplateParams{
				ID:          existing.ID,
				Name:        meta.Name,
				Description: desc,
				PromptBody:  string(promptBytes),
				ModelHint:   modelHint,
			})
			if updateErr != nil {
				slog.Error("template sync: failed to update prompt",
					slog.String("step", step), slog.String("error", updateErr.Error()))
				continue
			}
			if meta.IsActive && !existing.IsActive {
				_ = s.queries.PlatformActivatePromptTemplate(ctx, existing.ID)
			} else if !meta.IsActive && existing.IsActive {
				_ = s.queries.PlatformDeactivateTemplatesForStep(ctx, step)
			}
		}
		synced++
	}

	return synced, nil
}

// --- CV template sync ---

type diskCVTemplateMeta struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int32  `json:"sort_order"`
	IsActive    bool   `json:"is_active"`
}

func (s *TemplateSyncService) syncCVTemplates(ctx context.Context) (int, error) {
	cvDir := filepath.Join(s.localPath, "templates", "cv")
	entries, err := os.ReadDir(cvDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("reading cv templates dir: %w", err)
	}

	synced := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		id := entry.Name()
		dir := filepath.Join(cvDir, id)

		metaBytes, err := os.ReadFile(filepath.Join(dir, "meta.json"))
		if err != nil {
			slog.Warn("template sync: skipping CV template, cannot read meta.json",
				slog.String("id", id), slog.String("error", err.Error()))
			continue
		}

		var meta diskCVTemplateMeta
		if err := json.Unmarshal(metaBytes, &meta); err != nil {
			slog.Warn("template sync: skipping CV template, malformed meta.json",
				slog.String("id", id), slog.String("error", err.Error()))
			continue
		}

		if meta.Name == "" {
			slog.Warn("template sync: skipping CV template, missing name", slog.String("id", id))
			continue
		}

		htmlBytes, err := os.ReadFile(filepath.Join(dir, "template.html"))
		if err != nil || len(htmlBytes) == 0 {
			slog.Warn("template sync: skipping CV template, cannot read template.html",
				slog.String("id", id))
			continue
		}

		desc := pgtype.Text{Valid: meta.Description != "", String: meta.Description}
		params := repository.UpdatePlatformCVTemplateParams{
			ID:           id,
			Name:         meta.Name,
			Description:  desc,
			HtmlTemplate: string(htmlBytes),
			IsActive:     meta.IsActive,
			SortOrder:    meta.SortOrder,
		}

		// Try update first; if no rows affected (doesn't exist), create.
		_, err = s.queries.UpdatePlatformCVTemplate(ctx, params)
		if err != nil {
			_, createErr := s.queries.CreatePlatformCVTemplate(ctx, repository.CreatePlatformCVTemplateParams{
				ID:           id,
				Name:         meta.Name,
				Description:  desc,
				HtmlTemplate: string(htmlBytes),
				IsActive:     meta.IsActive,
				SortOrder:    meta.SortOrder,
			})
			if createErr != nil {
				slog.Error("template sync: failed to sync CV template",
					slog.String("id", id), slog.String("error", createErr.Error()))
				continue
			}
		}
		synced++
	}

	return synced, nil
}

// --- Banned words sync ---

func (s *TemplateSyncService) syncBannedWords(ctx context.Context) (bool, error) {
	path := filepath.Join(s.localPath, "templates", "banned_words.txt")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("reading banned_words.txt: %w", err)
	}

	words := strings.TrimSpace(string(data))
	if words == "" {
		return false, nil
	}

	if err := s.queries.UpdateGlobalBannedWords(ctx, words); err != nil {
		return false, fmt.Errorf("updating banned words in DB: %w", err)
	}

	slog.Info("template sync: banned words synced", slog.Int("length", len(words)))
	return true, nil
}
