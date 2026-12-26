// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"
	"unicode"

	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type normalizedLanguage struct {
	Code  string
	Label string
}

var languageAliases = map[string]normalizedLanguage{
	"en":         {Code: "en", Label: "English"},
	"english":    {Code: "en", Label: "English"},
	"es":         {Code: "es", Label: "Spanish"},
	"spanish":    {Code: "es", Label: "Spanish"},
	"fr":         {Code: "fr", Label: "French"},
	"french":     {Code: "fr", Label: "French"},
	"de":         {Code: "de", Label: "German"},
	"german":     {Code: "de", Label: "German"},
	"it":         {Code: "it", Label: "Italian"},
	"italian":    {Code: "it", Label: "Italian"},
	"pt":         {Code: "pt", Label: "Portuguese"},
	"portuguese": {Code: "pt", Label: "Portuguese"},
	"nl":         {Code: "nl", Label: "Dutch"},
	"dutch":      {Code: "nl", Label: "Dutch"},
	"pl":         {Code: "pl", Label: "Polish"},
	"polish":     {Code: "pl", Label: "Polish"},
	"tr":         {Code: "tr", Label: "Turkish"},
	"turkish":    {Code: "tr", Label: "Turkish"},
	"ru":         {Code: "ru", Label: "Russian"},
	"russian":    {Code: "ru", Label: "Russian"},
	"uk":         {Code: "uk", Label: "Ukrainian"},
	"ukrainian":  {Code: "uk", Label: "Ukrainian"},
	"ar":         {Code: "ar", Label: "Arabic"},
	"arabic":     {Code: "ar", Label: "Arabic"},
	"he":         {Code: "he", Label: "Hebrew"},
	"hebrew":     {Code: "he", Label: "Hebrew"},
	"hi":         {Code: "hi", Label: "Hindi"},
	"hindi":      {Code: "hi", Label: "Hindi"},
	"zh":         {Code: "zh", Label: "Chinese"},
	"chinese":    {Code: "zh", Label: "Chinese"},
	"ja":         {Code: "ja", Label: "Japanese"},
	"japanese":   {Code: "ja", Label: "Japanese"},
	"ko":         {Code: "ko", Label: "Korean"},
	"korean":     {Code: "ko", Label: "Korean"},
	"sv":         {Code: "sv", Label: "Swedish"},
	"swedish":    {Code: "sv", Label: "Swedish"},
	"da":         {Code: "da", Label: "Danish"},
	"danish":     {Code: "da", Label: "Danish"},
	"fi":         {Code: "fi", Label: "Finnish"},
	"finnish":    {Code: "fi", Label: "Finnish"},
	"no":         {Code: "no", Label: "Norwegian"},
	"norwegian":  {Code: "no", Label: "Norwegian"},
	"ro":         {Code: "ro", Label: "Romanian"},
	"romanian":   {Code: "ro", Label: "Romanian"},
	"cs":         {Code: "cs", Label: "Czech"},
	"czech":      {Code: "cs", Label: "Czech"},
	"el":         {Code: "el", Label: "Greek"},
	"greek":      {Code: "el", Label: "Greek"},
	"hu":         {Code: "hu", Label: "Hungarian"},
	"hungarian":  {Code: "hu", Label: "Hungarian"},
	"bg":         {Code: "bg", Label: "Bulgarian"},
	"bulgarian":  {Code: "bg", Label: "Bulgarian"},
	"hr":         {Code: "hr", Label: "Croatian"},
	"croatian":   {Code: "hr", Label: "Croatian"},
	"sr":         {Code: "sr", Label: "Serbian"},
	"serbian":    {Code: "sr", Label: "Serbian"},
	"sl":         {Code: "sl", Label: "Slovenian"},
	"slovenian":  {Code: "sl", Label: "Slovenian"},
	"sk":         {Code: "sk", Label: "Slovak"},
	"slovak":     {Code: "sk", Label: "Slovak"},
	"lt":         {Code: "lt", Label: "Lithuanian"},
	"lithuanian": {Code: "lt", Label: "Lithuanian"},
	"lv":         {Code: "lv", Label: "Latvian"},
	"latvian":    {Code: "lv", Label: "Latvian"},
	"et":         {Code: "et", Label: "Estonian"},
	"estonian":   {Code: "et", Label: "Estonian"},
	"id":         {Code: "id", Label: "Indonesian"},
	"indonesian": {Code: "id", Label: "Indonesian"},
	"ms":         {Code: "ms", Label: "Malay"},
	"malay":      {Code: "ms", Label: "Malay"},
	"vi":         {Code: "vi", Label: "Vietnamese"},
	"vietnamese": {Code: "vi", Label: "Vietnamese"},
	"th":         {Code: "th", Label: "Thai"},
	"thai":       {Code: "th", Label: "Thai"},
}

func normalizeLanguage(input string) normalizedLanguage {
	v := strings.TrimSpace(strings.ToLower(input))
	if v == "" {
		return normalizedLanguage{}
	}
	if known, ok := languageAliases[v]; ok {
		return known
	}
	if strings.Contains(v, "english") {
		return normalizedLanguage{Code: "en", Label: "English"}
	}
	label := strings.TrimSpace(input)
	return normalizedLanguage{Code: slugLanguageCode(v), Label: label}
}

func slugLanguageCode(raw string) string {
	if raw == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		}
		if b.Len() >= 16 {
			break
		}
	}
	return b.String()
}

func resolveProfileOutputLanguage(ctx context.Context, queries *repository.Queries, userID uuid.UUID) normalizedLanguage {
	row, err := queries.GetProfileByUserID(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return normalizedLanguage{Code: "en", Label: "English"}
	}
	return resolveOutputLanguageFromProfileRow(row)
}

func resolveOutputLanguageFromProfileRow(row repository.GetProfileByUserIDRow) normalizedLanguage {
	mode := strings.TrimSpace(strings.ToLower(row.OutputLanguageMode))
	switch mode {
	case "english":
		return normalizedLanguage{Code: "en", Label: "English"}
	case "custom":
		if row.CustomOutputLanguageCode.Valid && row.CustomOutputLanguageCode.String != "" {
			label := row.CustomOutputLanguageLabel.String
			if !row.CustomOutputLanguageLabel.Valid || label == "" {
				label = row.CustomOutputLanguageCode.String
			}
			return normalizedLanguage{Code: row.CustomOutputLanguageCode.String, Label: label}
		}
		fallthrough
	default:
		if row.DetectedCvLanguageCode != "" {
			label := row.DetectedCvLanguageLabel
			if label == "" {
				label = row.DetectedCvLanguageCode
			}
			return normalizedLanguage{Code: row.DetectedCvLanguageCode, Label: label}
		}
		return normalizedLanguage{Code: "en", Label: "English"}
	}
}
