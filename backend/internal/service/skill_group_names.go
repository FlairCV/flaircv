// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// The user's own names for their skill groups on CVs. Automatic names
// (translated built-in categories, or the group's own name) aren't always
// right, so the user can set the text per CV language.

const (
	maxSkillGroupNameLen = 60
	maxSkillGroupNames   = 100
)

// SkillGroupName is one of the user's skill groups and its name on CVs.
type SkillGroupName struct {
	Key       string // skillGroupKey
	Category  string // the built-in category key, or the group's name as written
	Automatic string // the name CVs use without a name of the user's own
	Custom    string // the user's own name, empty when not set
}

// SkillGroupNames is the user's skill groups in their CV language.
type SkillGroupNames struct {
	LanguageCode  string
	LanguageLabel string
	Groups        []SkillGroupName
}

// loadSkillGroupNames returns the user's own names for one CV language. A
// failure leaves CVs with the automatic names.
func (s *CVTemplateService) loadSkillGroupNames(ctx context.Context, userID uuid.UUID, lang string) map[string]string {
	raw, err := s.queries.GetSkillGroupNames(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return nil
	}
	var all map[string]map[string]string
	if err := json.Unmarshal(raw, &all); err != nil {
		slog.Warn("skill group names: invalid stored value", slog.String("error", err.Error()))
		return nil
	}
	return all[lang]
}

// GetSkillGroupNames lists the user's skill groups with their names on CVs in
// the user's CV language.
func (s *CVTemplateService) GetSkillGroupNames(ctx context.Context, userID uuid.UUID) (*SkillGroupNames, error) {
	lang := s.userOutputLanguage(ctx, userID)
	i18n := s.resolveTemplateI18n(ctx, userID, lang)
	_, label := normalizeTemplateLang(lang)
	skills, err := s.queries.ListSkillsByUserID(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("listing skills: %w", err)
	}

	out := &SkillGroupNames{LanguageCode: i18n.Lang, LanguageLabel: label, Groups: []SkillGroupName{}}
	seen := map[string]bool{}
	for _, sk := range skills {
		category := cleanCategoryName(sk.Category)
		key := skillGroupKey(category)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		stored := category
		if builtin, ok := canonicalSkillCategory(category); ok {
			stored = builtin
		}
		out.Groups = append(out.Groups, SkillGroupName{
			Key:       key,
			Category:  stored,
			Automatic: automaticSkillGroupName(category, i18n.Labels),
			Custom:    strings.TrimSpace(i18n.SkillGroupNames[key]),
		})
	}
	return out, nil
}

// SetSkillGroupNames replaces the user's own names for their CV language.
// Empty names are dropped, so the group goes back to its automatic name.
func (s *CVTemplateService) SetSkillGroupNames(ctx context.Context, userID uuid.UUID, names map[string]string) (*SkillGroupNames, error) {
	clean := make(map[string]string, len(names))
	for key, name := range names {
		key = strings.ToLower(strings.TrimSpace(key))
		name = strings.TrimSpace(name)
		if key == "" || name == "" {
			continue
		}
		if utf8.RuneCountInString(name) > maxSkillGroupNameLen || utf8.RuneCountInString(key) > maxSkillGroupNameLen*2 {
			return nil, fmt.Errorf("%w: skill group names can be at most %d characters", domain.ErrValidation, maxSkillGroupNameLen)
		}
		clean[key] = name
	}
	if len(clean) > maxSkillGroupNames {
		return nil, fmt.Errorf("%w: at most %d skill group names", domain.ErrValidation, maxSkillGroupNames)
	}

	lang, _ := normalizeTemplateLang(s.userOutputLanguage(ctx, userID))
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	if len(clean) == 0 {
		if err := s.queries.ClearSkillGroupNamesForLanguage(ctx, repository.ClearSkillGroupNamesForLanguageParams{
			Lang: lang, UserID: pgUserID,
		}); err != nil {
			return nil, fmt.Errorf("clearing skill group names: %w", err)
		}
	} else {
		encoded, err := json.Marshal(clean)
		if err != nil {
			return nil, fmt.Errorf("encoding skill group names: %w", err)
		}
		if err := s.queries.SetSkillGroupNamesForLanguage(ctx, repository.SetSkillGroupNamesForLanguageParams{
			Lang: lang, Names: encoded, UserID: pgUserID,
		}); err != nil {
			return nil, fmt.Errorf("saving skill group names: %w", err)
		}
	}
	return s.GetSkillGroupNames(ctx, userID)
}

// userOutputLanguage is the user's CV language, as RenderCV resolves it.
func (s *CVTemplateService) userOutputLanguage(ctx context.Context, userID uuid.UUID) normalizedLanguage {
	row, err := s.queries.GetProfileByUserID(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return normalizedLanguage{Code: "en", Label: "English"}
	}
	return resolveOutputLanguageFromProfileRow(row)
}
