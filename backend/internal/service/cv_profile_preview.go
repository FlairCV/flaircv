// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
)

// ProfilePreviewItem identifies one rendered item (a role highlight, an
// accomplishment, an education or certification entry, or a custom section
// entry) and whether the user has hidden it from generated CVs.
type ProfilePreviewItem struct {
	ID     uuid.UUID
	Hidden bool
}

// ProfilePreviewExperience identifies one rendered work experience and its
// role highlights, in render order.
type ProfilePreviewExperience struct {
	ID      uuid.UUID
	Hidden  bool
	Details []ProfilePreviewItem
}

// ProfilePreviewMeta maps the rendered entries back to profile records. The
// lists are in the same order the template renders them, so a client can pair
// the n-th rendered element with the n-th meta entry.
type ProfilePreviewMeta struct {
	Experiences     []ProfilePreviewExperience
	Accomplishments []ProfilePreviewItem
	Education       []ProfilePreviewItem
	Certifications  []ProfilePreviewItem
	CustomSections  []ProfilePreviewCustomSection
}

// ProfilePreviewCustomSection identifies one rendered custom section and its
// entries, in render order.
type ProfilePreviewCustomSection struct {
	ID      uuid.UUID
	Hidden  bool
	Entries []ProfilePreviewItem
}

// ProfilePreviewResult holds the rendered full-profile CV preview.
type ProfilePreviewResult struct {
	HTML         string
	TemplateID   string
	TemplateName string
	Meta         ProfilePreviewMeta
}

// PreviewProfileCV renders the user's complete profile with the given template.
//
// Unlike RenderCV this does not depend on a job application or a generated CV:
// it reads the profile tables directly, selects every accomplishment and every
// role highlight (no AI selection, no caps), and stores nothing. Items hidden
// from generated CVs — including hidden custom sections — are still rendered;
// Meta marks them so the client can label them. An empty templateID selects the first template available to the
// user.
//
// The rendered text carries invisible markers (see markProfilePreview) so the
// client can locate each job, highlight, accomplishment and section in the
// output of any template, without the template having to cooperate.
func (s *CVTemplateService) PreviewProfileCV(ctx context.Context, userID uuid.UUID, templateID string) (*ProfilePreviewResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	if templateID == "" {
		templates, err := s.queries.ListCVTemplatesForUser(ctx, pgUserID)
		if err != nil {
			return nil, fmt.Errorf("listing cv templates: %w", err)
		}
		for _, t := range templates {
			if t.IsActive {
				templateID = t.ID
				break
			}
		}
		if templateID == "" {
			return nil, fmt.Errorf("%w: no CV template available", domain.ErrNotFound)
		}
	}

	// Visibility-checked lookup: default, platform, or the user's own template.
	tmplRow, err := s.queries.GetCVTemplatePreviewForUser(ctx, repository.GetCVTemplatePreviewForUserParams{
		ID:     templateID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: template not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading template for profile preview: %w", err)
	}

	accomplishments, err := s.queries.ListAccomplishmentsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("loading accomplishments: %w", err)
	}
	skills, err := s.queries.ListSkillsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("loading skills: %w", err)
	}
	workExperiences, err := s.queries.ListWorkExperiencesByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("loading work experiences: %w", err)
	}
	experienceDetails, err := s.queries.ListAllExperienceDetailsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("loading experience details: %w", err)
	}
	educationRows, err := s.queries.ListEducationByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("loading education: %w", err)
	}
	customSections, err := NewCustomSectionService(s.queries).ListAllSectionsWithEntries(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("loading custom sections: %w", err)
	}

	profileRow, profileErr := s.queries.GetProfileByUserID(ctx, pgUserID)
	if profileErr != nil && profileErr != pgx.ErrNoRows {
		return nil, fmt.Errorf("loading user profile: %w", profileErr)
	}
	hasProfile := profileErr == nil

	cvData, meta := assembleProfilePreview(
		profileRow, hasProfile, s.encryptor, userID,
		accomplishments, workExperiences, experienceDetails,
		skills, educationRows, customSections,
	)

	// Language labels and photo, resolved the same way RenderCV does.
	cvData.I18n = s.resolveTemplateI18n(ctx, userID, normalizedLanguage{Code: "en", Label: "English"})
	if hasProfile {
		cvData.I18n = s.resolveTemplateI18n(ctx, userID, resolveOutputLanguageFromProfileRow(profileRow))
		if profileRow.PhotoUrl.Valid && profileRow.PhotoUrl.String != "" {
			cvData.Contact.PhotoURL = template.URL(fetchPhotoAsDataURI(ctx, profileRow.PhotoUrl.String))
			containerCSS, imgCSS := computePhotoCSS(profileRow.PhotoSettings)
			cvData.Contact.PhotoCSS = template.CSS(containerCSS)
			cvData.Contact.PhotoImg = template.CSS(imgCSS)
		}
	}
	applyLocalizationToCVData(&cvData)

	// Last step before rendering, so nothing downstream sees the markers.
	markProfilePreview(&cvData)

	goTmpl, err := template.New("profile-preview").Parse(tmplRow.HtmlTemplate)
	if err != nil {
		return nil, fmt.Errorf("parsing template '%s': %w", templateID, err)
	}
	var buf bytes.Buffer
	if err := goTmpl.Execute(&buf, cvData); err != nil {
		return nil, fmt.Errorf("executing template '%s': %w", templateID, err)
	}

	return &ProfilePreviewResult{
		HTML:         buf.String(),
		TemplateID:   templateID,
		TemplateName: tmplRow.Name,
		Meta:         meta,
	}, nil
}

// assembleProfilePreview builds the template data for the full-profile preview
// together with the meta that maps rendered entries back to profile records.
//
// It goes through assembleCVContent and normalizeCVContent — the same path a
// generated CV takes — with every accomplishment and every role highlight
// selected, so dates, skills and sections are formatted identically. Hidden
// items are deliberately included: the preview shows the whole profile.
func assembleProfilePreview(
	profileRow repository.GetProfileByUserIDRow,
	hasProfile bool,
	encryptor *crypto.Encryptor,
	userID uuid.UUID,
	accomplishments []repository.Accomplishment,
	workExperiences []repository.WorkExperience,
	experienceDetails []repository.ExperienceDetail,
	skills []repository.Skill,
	educationRows []repository.Education,
	customSections []CustomSectionWithEntries,
) (CVData, ProfilePreviewMeta) {
	// Select everything: no AI selection and no caps in the preview.
	allAccomplishmentIDs := make([]string, 0, len(accomplishments))
	for _, a := range accomplishments {
		allAccomplishmentIDs = append(allAccomplishmentIDs, uuidFromPgtype(a.ID).String())
	}
	detailsByExpID := groupDetailsByExperienceID(experienceDetails)

	cvMap := assembleCVContent(
		profileRow, hasProfile, encryptor, userID,
		accomplishments, allAccomplishmentIDs,
		workExperiences, detailsByExpID,
		nil, // no per-experience selection: every role highlight is a bullet
		skills, educationRows, customSections,
		len(accomplishments),
	)
	cvData := normalizeCVContent(roundTripCVContent(cvMap))

	meta := ProfilePreviewMeta{
		Experiences:     make([]ProfilePreviewExperience, 0, len(workExperiences)),
		Accomplishments: make([]ProfilePreviewItem, 0, len(accomplishments)),
		Education:       make([]ProfilePreviewItem, 0, len(educationRows)),
		Certifications:  make([]ProfilePreviewItem, 0),
		CustomSections:  make([]ProfilePreviewCustomSection, 0, len(customSections)),
	}

	// normalizeCVContent drops accomplishments with an empty description, so
	// skip them here too to keep meta index-aligned with the rendered list.
	for _, a := range accomplishments {
		if a.Description == "" {
			continue
		}
		meta.Accomplishments = append(meta.Accomplishments, ProfilePreviewItem{
			ID:     uuidFromPgtype(a.ID),
			Hidden: !a.IsVisible,
		})
	}

	// Details per experience, in the same order groupDetailsByExperienceID
	// (and therefore the rendered bullets) uses.
	detailMeta := make(map[[16]byte][]ProfilePreviewItem, len(workExperiences))
	for _, d := range experienceDetails {
		detailMeta[d.ExperienceID.Bytes] = append(detailMeta[d.ExperienceID.Bytes], ProfilePreviewItem{
			ID:     uuidFromPgtype(d.ID),
			Hidden: !d.IsVisible,
		})
	}

	// assembleCVContent emits exactly one entry per work experience, in order,
	// so the i-th normalized entry is the i-th work experience.
	for _, experience := range workExperiences {
		expID := uuidFromPgtype(experience.ID)
		details := detailMeta[experience.ID.Bytes]
		if details == nil {
			details = []ProfilePreviewItem{}
		}
		meta.Experiences = append(meta.Experiences, ProfilePreviewExperience{
			ID:      expID,
			Hidden:  !experience.IsVisible,
			Details: details,
		})
	}

	// Education and certifications, mirroring splitEducationAndCertifications
	// and normalizeCVContent: every degree renders, a certification renders
	// only when it has a name. Rows keep their query order in both lists.
	for _, row := range educationRows {
		item := ProfilePreviewItem{ID: uuidFromPgtype(row.ID), Hidden: !row.IsVisible}
		if row.IsCertification {
			if row.Degree.Valid && row.Degree.String != "" {
				meta.Certifications = append(meta.Certifications, item)
			}
			continue
		}
		meta.Education = append(meta.Education, item)
	}

	// Custom sections: normalizeCVContent drops sections without a title and
	// keeps every entry, in order.
	for _, cs := range customSections {
		if cs.Section.Title == "" {
			continue
		}
		entries := make([]ProfilePreviewItem, 0, len(cs.Entries))
		for _, e := range cs.Entries {
			entries = append(entries, ProfilePreviewItem{ID: e.ID, Hidden: !e.IsVisible})
		}
		meta.CustomSections = append(meta.CustomSections, ProfilePreviewCustomSection{
			ID:      cs.Section.ID,
			Hidden:  !cs.Section.IsVisible,
			Entries: entries,
		})
	}

	return cvData, meta
}

// roundTripCVContent gives the assembled CV map the shape a generated CV has
// when it is rendered.
//
// assembleCVContent returns Go-typed values (education and certification
// structs, skill items as []string). A generated CV is stored as JSONB and
// read back with json.Unmarshal before normalizeCVContent sees it, which turns
// those into the []interface{} / map[string]interface{} shapes the normalizer
// expects. The preview never stores anything, so it does the same round trip
// in memory; without it education, certifications and skill items are lost.
func roundTripCVContent(cvMap map[string]interface{}) map[string]interface{} {
	encoded, err := json.Marshal(cvMap)
	if err != nil {
		// Only plain strings, slices, maps and JSON-tagged structs are in the
		// map, so this cannot fail; fall back to the raw map just in case.
		return cvMap
	}
	var raw map[string]interface{}
	if err := json.Unmarshal(encoded, &raw); err != nil {
		return cvMap
	}
	return raw
}

// Invisible markers
//
// The preview has to find each job, role highlight, accomplishment and section
// in the rendered HTML: to add shortcuts, to collapse long highlight lists and
// to label hidden items. Templates are authored elsewhere (a separate
// templates repository, the platform admin, user imports), so the preview
// cannot rely on them carrying any particular markup.
//
// Instead the *data* is marked: each text the client needs to locate is
// prefixed with a token made only of zero-width characters. html/template
// passes them through untouched, they take no space and draw nothing, and the
// client strips them again after reading them. The token is only ever added
// to the preview render, never to a generated CV or its PDF.
//
// Token layout: U+2063, then 24 bits written as U+200B (0) / U+200C (1) —
// 4 bits kind, 10 bits index, 10 bits sub-index, most significant bit first —
// then U+2063. The frontend decoder (cv-preview/lib/decorate.ts) mirrors this.
const (
	previewMarkBoundary = '\u2063'
	previewMarkZero     = '\u200B'
	previewMarkOne      = '\u200C'

	// previewMarkMaxIndex is the largest index a 10-bit field can carry.
	// Items beyond it are simply left unmarked.
	previewMarkMaxIndex = 1<<10 - 1
)

// Marker kinds. Values are part of the wire format shared with the frontend.
const (
	previewMarkProfile        = 0 // contact name
	previewMarkSummary        = 1 // professional summary
	previewMarkAccomplishment = 2 // accomplishment [index]
	previewMarkExperience     = 3 // job title of experience [index]
	previewMarkHighlight      = 4 // role highlight [sub] of experience [index]
	previewMarkSkills         = 5 // first skill group
	previewMarkEducation      = 6 // education entry [index]
	previewMarkCustomSection  = 7 // title of custom section [index]
	previewMarkCertification  = 8 // certification [index]
	previewMarkCustomEntry    = 9 // entry [sub] of custom section [index]

	// previewMarkBits is the token payload width: 4 bits kind + 10 + 10.
	previewMarkBits = 24
)

// previewMark returns the invisible token for the given kind and indices, or
// "" when an index does not fit the token.
func previewMark(kind, index, sub int) string {
	if index < 0 || sub < 0 || index > previewMarkMaxIndex || sub > previewMarkMaxIndex {
		return ""
	}
	value := kind<<20 | index<<10 | sub
	out := make([]rune, 0, previewMarkBits+2)
	out = append(out, previewMarkBoundary)
	for bit := previewMarkBits - 1; bit >= 0; bit-- {
		if value>>bit&1 == 1 {
			out = append(out, previewMarkOne)
		} else {
			out = append(out, previewMarkZero)
		}
	}
	out = append(out, previewMarkBoundary)
	return string(out)
}

// markProfilePreview prefixes the texts the preview client needs to locate
// with invisible tokens. Empty fields are left alone so that template
// conditionals such as {{if .Summary}} behave exactly as without markers.
func markProfilePreview(data *CVData) {
	mark := func(field *string, kind, index, sub int) bool {
		if *field == "" {
			return false
		}
		*field = previewMark(kind, index, sub) + *field
		return true
	}

	mark(&data.Contact.Name, previewMarkProfile, 0, 0)
	mark(&data.Summary, previewMarkSummary, 0, 0)

	for i := range data.Accomplishments {
		mark(&data.Accomplishments[i], previewMarkAccomplishment, i, 0)
	}

	for i := range data.Experience {
		exp := &data.Experience[i]
		if !mark(&exp.Title, previewMarkExperience, i, 0) {
			mark(&exp.Company, previewMarkExperience, i, 0)
		}
		for j := range exp.Bullets {
			mark(&exp.Bullets[j], previewMarkHighlight, i, j)
		}
	}

	if len(data.Skills) > 0 {
		if !mark(&data.Skills[0].Category, previewMarkSkills, 0, 0) {
			mark(&data.Skills[0].Items, previewMarkSkills, 0, 0)
		}
	}

	for i := range data.Education {
		edu := &data.Education[i]
		_ = mark(&edu.Degree, previewMarkEducation, i, 0) ||
			mark(&edu.Institution, previewMarkEducation, i, 0) ||
			mark(&edu.DateRange, previewMarkEducation, i, 0)
	}

	for i := range data.Certifications {
		cert := &data.Certifications[i]
		_ = mark(&cert.Name, previewMarkCertification, i, 0) ||
			mark(&cert.IssuingBody, previewMarkCertification, i, 0)
	}

	for i := range data.CustomSections {
		section := &data.CustomSections[i]
		mark(&section.Title, previewMarkCustomSection, i, 0)
		for j := range section.Entries {
			entry := &section.Entries[j]
			// The URL is never marked: it ends up in an href.
			_ = mark(&entry.Title, previewMarkCustomEntry, i, j) ||
				mark(&entry.Subtitle, previewMarkCustomEntry, i, j) ||
				mark(&entry.Description, previewMarkCustomEntry, i, j) ||
				mark(&entry.DateRange, previewMarkCustomEntry, i, j)
		}
	}
}
