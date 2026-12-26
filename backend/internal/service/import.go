// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"strings"

	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// ImportCounts tracks the number of records imported per entity type.
type ImportCounts struct {
	ProfileUpdated    bool `json:"profile_updated"`
	Experiences       int  `json:"experiences"`
	ExperienceDetails int  `json:"experience_details"`
	Accomplishments   int  `json:"accomplishments"`
	Skills            int  `json:"skills"`
	Education         int  `json:"education"`
	Applications      int  `json:"applications"`
	GeneratedCVs      int  `json:"generated_cvs"`
	CustomSections    int  `json:"custom_sections"`
	CustomEntries     int  `json:"custom_section_entries"`

	// Skipped counts records that failed to import, and SkippedItems names the
	// first few of them.
	//
	// Every step of the import is best-effort: a failure is logged and the next
	// record is attempted, which is the right behaviour for restoring a partly
	// corrupt archive. What was wrong is that none of it reached the caller —
	// the handler reported "Import complete" whatever happened. That is how C4
	// stayed invisible: every profile import failed for months against a NOT
	// NULL constraint, and the API answered 200 "Import complete" each time.
	// The constraint bug is fixed; the silence that hid it is fixed here.
	Skipped      int      `json:"skipped"`
	SkippedItems []string `json:"skipped_items,omitempty"`
}

// maxSkippedItems bounds the detail list, so a large or deliberately malformed
// archive cannot turn one API response into megabytes of error text.
const maxSkippedItems = 20

// Skip records one failed record. The total is always incremented; the names
// stop accumulating past maxSkippedItems.
func (c *ImportCounts) Skip(what string) {
	c.Skipped++
	if len(c.SkippedItems) < maxSkippedItems {
		c.SkippedItems = append(c.SkippedItems, what)
	}
}

// ImportService handles importing user data from a previously exported data.json.
type ImportService struct {
	queries   *repository.Queries
	encryptor *crypto.Encryptor
}

// NewImportService creates a new import service.
func NewImportService(queries *repository.Queries, encryptor *crypto.Encryptor) *ImportService {
	return &ImportService{
		queries:   queries,
		encryptor: encryptor,
	}
}

// ProcessImport parses the exported data.json bytes and inserts records into the
// database for the given user. Existing data is NOT deleted — imported records are
// added alongside current data. Profile fields are updated only when the current
// value is empty.
func (s *ImportService) ProcessImport(ctx context.Context, userID uuid.UUID, dataJSON []byte) (*ImportCounts, error) {
	var exportData ExportData
	if err := json.Unmarshal(dataJSON, &exportData); err != nil {
		return nil, fmt.Errorf("parsing data.json: %w", err)
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	counts := &ImportCounts{}

	// 1. Profile — update only empty fields.
	if exportData.Profile != nil {
		updated, err := s.importProfile(ctx, pgUserID, userID, exportData.Profile)
		if err != nil {
			slog.Warn("import: skipping profile update", "error", err.Error())
			counts.Skip("profile")
		} else {
			counts.ProfileUpdated = updated
		}
	}

	// The archive's IDs are never written: every record gets a fresh
	// server-side UUID, and these maps translate the archive's cross-references
	// (accomplishment → experience, accomplishment ↔ skill, generated CV →
	// selected accomplishments/details, entry → section) to the new IDs.
	experienceIDMap := make(map[string]pgtype.UUID)
	detailIDMap := make(map[string]pgtype.UUID)
	accomplishmentIDMap := make(map[string]pgtype.UUID)
	skillIDMap := make(map[string]pgtype.UUID)

	// 2. Work experiences and their detail lines.
	for _, exp := range exportData.Experiences {
		newID, detailCount, err := s.importExperience(ctx, pgUserID, exp, detailIDMap)
		if err != nil {
			slog.Warn("import: skipping experience",
				"job_title", exp.JobTitle,
				"error", err.Error(),
			)
			counts.Skip(fmt.Sprintf("experience %q", exp.JobTitle))
			continue
		}
		if exp.ID != "" {
			experienceIDMap[exp.ID] = newID
		}
		counts.Experiences++
		counts.ExperienceDetails += detailCount
	}

	// 3. Skills — before accomplishments so the links can be resolved.
	//
	// Skill names are unique per user. A skill the account already has is
	// reused rather than reported as a failure, so importing into a
	// non-empty account still links accomplishments to it.
	existingSkills, err := s.queries.ListSkillsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing existing skills: %w", err)
	}
	skillByName := make(map[string]pgtype.UUID, len(existingSkills))
	for _, sk := range existingSkills {
		skillByName[sk.Name] = sk.ID
	}
	for _, sk := range exportData.Skills {
		if existing, ok := skillByName[sk.Name]; ok {
			if sk.ID != "" {
				skillIDMap[sk.ID] = existing
			}
			continue
		}
		newID, err := s.importSkill(ctx, pgUserID, sk)
		if err != nil {
			slog.Warn("import: skipping skill",
				"name", sk.Name,
				"error", err.Error(),
			)
			counts.Skip(fmt.Sprintf("skill %q", sk.Name))
			continue
		}
		skillByName[sk.Name] = newID
		if sk.ID != "" {
			skillIDMap[sk.ID] = newID
		}
		counts.Skills++
	}

	// 4. Accomplishments and their skill links.
	for _, acc := range exportData.Accomplishments {
		newID, err := s.importAccomplishment(ctx, pgUserID, acc, experienceIDMap, skillIDMap)
		if err != nil {
			slog.Warn("import: skipping accomplishment",
				"description", truncate(acc.Description, 60),
				"error", err.Error(),
			)
			counts.Skip(fmt.Sprintf("accomplishment %q", truncate(acc.Description, 60)))
			continue
		}
		if acc.ID != "" {
			accomplishmentIDMap[acc.ID] = newID
		}
		counts.Accomplishments++
	}

	// 5. Education and certifications.
	for _, ed := range exportData.Education {
		if err := s.importEducation(ctx, pgUserID, ed); err != nil {
			slog.Warn("import: skipping education",
				"institution", ed.Institution,
				"error", err.Error(),
			)
			counts.Skip(fmt.Sprintf("education %q", ed.Institution))
			continue
		}
		counts.Education++
	}

	// 6. Job applications, cover letters and generated CVs.
	for _, app := range exportData.Applications {
		newAppID, err := s.importApplication(ctx, pgUserID, app)
		if err != nil {
			slog.Warn("import: skipping application",
				"job_title", app.JobTitle,
				"error", err.Error(),
			)
			counts.Skip(fmt.Sprintf("application %q", app.JobTitle))
			continue
		}
		counts.Applications++

		for _, cv := range app.GeneratedCVs {
			if err := s.importGeneratedCV(ctx, pgUserID, newAppID, cv, accomplishmentIDMap, detailIDMap); err != nil {
				slog.Warn("import: skipping generated CV",
					"job_title", app.JobTitle,
					"error", err.Error(),
				)
				counts.Skip(fmt.Sprintf("generated CV for %q", app.JobTitle))
				continue
			}
			counts.GeneratedCVs++
		}
	}

	// 7. Custom sections and their entries.
	for _, sec := range exportData.CustomSections {
		entryCount, err := s.importCustomSection(ctx, pgUserID, sec, counts)
		if err != nil {
			slog.Warn("import: skipping custom section",
				"title", sec.Title,
				"error", err.Error(),
			)
			counts.Skip(fmt.Sprintf("custom section %q", sec.Title))
			continue
		}
		counts.CustomSections++
		counts.CustomEntries += entryCount
	}

	return counts, nil
}

// importProfile updates the user's profile with imported values, but only for
// fields that are currently empty. PII fields (name, phone, address) are encrypted
// before storage. Photo URL and photo settings are also restored if currently empty.
func (s *ImportService) importProfile(ctx context.Context, pgUserID pgtype.UUID, userID uuid.UUID, profile *ExportProfile) (bool, error) {
	// Fetch the current profile so we can do a fill-empty-only merge.
	current, err := s.queries.GetProfileByUserID(ctx, pgUserID)
	if err != nil {
		return false, fmt.Errorf("fetching current profile: %w", err)
	}

	// Decrypt current PII values so we can compare.
	currentName, _ := s.encryptor.Decrypt(current.EncryptedName, userID)
	currentPhone, _ := s.encryptor.Decrypt(current.EncryptedPhone, userID)
	currentAddress, _ := s.encryptor.Decrypt(current.EncryptedAddress, userID)

	// Merge: use import value only when current is empty.
	mergedName := mergeString(currentName, profile.Name)
	mergedPhone := mergeString(currentPhone, profile.Phone)
	mergedAddress := mergeString(currentAddress, profile.Address)
	mergedSummary := mergeString(current.ProfessionalSummary.String, profile.ProfessionalSummary)
	mergedLinkedin := mergeString(current.LinkedinUrl.String, profile.LinkedinURL)
	mergedGithub := mergeString(current.GithubUrl.String, profile.GithubURL)
	mergedPortfolio := mergeString(current.PortfolioUrl.String, profile.PortfolioURL)
	mergedPhotoURL := mergeString(current.PhotoUrl.String, profile.PhotoURL)

	// Photo settings: keep current unless it is empty. The column defaults to
	// '{}', so an untouched account holds "{}", not nothing — checking only the
	// length meant imported photo settings were never applied.
	mergedPhotoSettings := current.PhotoSettings
	photoSettingsChanged := false
	if emptyJSONObject(current.PhotoSettings) && !emptyJSONObject(profile.PhotoSettings) {
		mergedPhotoSettings = profile.PhotoSettings
		photoSettingsChanged = true
	}

	// Output language: the same fill-empty rule, where "empty" is the column
	// default ('detected' with no custom language). An unknown mode from a
	// hand-edited archive is ignored rather than tripping the CHECK constraint.
	mergedLangMode := current.OutputLanguageMode
	mergedLangCode := current.CustomOutputLanguageCode
	mergedLangLabel := current.CustomOutputLanguageLabel
	langChanged := false
	if current.OutputLanguageMode == "detected" && !current.CustomOutputLanguageCode.Valid &&
		validOutputLanguageMode(profile.OutputLanguageMode) && profile.OutputLanguageMode != "detected" {
		mergedLangMode = profile.OutputLanguageMode
		mergedLangCode = pgtext(profile.CustomOutputLanguageCode)
		mergedLangLabel = pgtext(profile.CustomOutputLanguageLabel)
		langChanged = true
	}

	// Detect whether anything actually changed.
	changed := mergedName != currentName ||
		mergedPhone != currentPhone ||
		mergedAddress != currentAddress ||
		mergedSummary != current.ProfessionalSummary.String ||
		mergedLinkedin != current.LinkedinUrl.String ||
		mergedGithub != current.GithubUrl.String ||
		mergedPortfolio != current.PortfolioUrl.String ||
		mergedPhotoURL != current.PhotoUrl.String ||
		photoSettingsChanged ||
		langChanged

	if !changed {
		return false, nil
	}

	// Encrypt PII fields for storage.
	encName, err := s.encryptor.Encrypt(mergedName, userID)
	if err != nil {
		return false, fmt.Errorf("encrypting name: %w", err)
	}
	encPhone, err := s.encryptor.Encrypt(mergedPhone, userID)
	if err != nil {
		return false, fmt.Errorf("encrypting phone: %w", err)
	}
	encAddress, err := s.encryptor.Encrypt(mergedAddress, userID)
	if err != nil {
		return false, fmt.Errorf("encrypting address: %w", err)
	}

	// UpdateProfile writes every profile column. The language settings are not
	// part of the export format, so they must be carried over from the current
	// row — omitting them sent output_language_mode = "", which violates
	// chk_users_output_language_mode and made every profile import fail. The
	// failure was swallowed upstream, so the API still reported success while
	// restoring nothing.
	if len(mergedPhotoSettings) == 0 {
		mergedPhotoSettings = []byte("{}") // column is JSONB NOT NULL
	}

	if _, err := s.queries.UpdateProfile(ctx, repository.UpdateProfileParams{
		ID:                        pgUserID,
		EncryptedName:             encName,
		EncryptedPhone:            encPhone,
		EncryptedAddress:          encAddress,
		EncryptionKeyID:           pgtype.Text{String: s.encryptor.KeyID(), Valid: true},
		ProfessionalSummary:       pgtext(mergedSummary),
		LinkedinUrl:               pgtext(mergedLinkedin),
		GithubUrl:                 pgtext(mergedGithub),
		PortfolioUrl:              pgtext(mergedPortfolio),
		PhotoUrl:                  pgtext(mergedPhotoURL),
		PhotoSettings:             mergedPhotoSettings,
		DetectedCvLanguageCode:    current.DetectedCvLanguageCode,
		DetectedCvLanguageLabel:   current.DetectedCvLanguageLabel,
		OutputLanguageMode:        mergedLangMode,
		CustomOutputLanguageCode:  mergedLangCode,
		CustomOutputLanguageLabel: mergedLangLabel,
	}); err != nil {
		return false, fmt.Errorf("updating profile: %w", err)
	}

	return true, nil
}

// mergeString returns current if non-empty, otherwise returns imported.
func mergeString(current, imported string) string {
	if current != "" {
		return current
	}
	return imported
}

// emptyJSONObject reports whether raw is absent, JSON null or an empty object.
func emptyJSONObject(raw []byte) bool {
	trimmed := strings.TrimSpace(string(raw))
	return trimmed == "" || trimmed == "null" || trimmed == "{}"
}

// validOutputLanguageMode mirrors chk_users_output_language_mode.
func validOutputLanguageMode(mode string) bool {
	switch mode {
	case "detected", "english", "custom":
		return true
	}
	return false
}

// importExperience inserts a single work experience and its details, recording
// each detail's old→new ID in detailIDMap. Returns the new pgtype.UUID and the
// number of details imported.
func (s *ImportService) importExperience(ctx context.Context, pgUserID pgtype.UUID, exp ExportExperience, detailIDMap map[string]pgtype.UUID) (pgtype.UUID, int, error) {
	newID := newPgUUID()

	if err := s.queries.HydrateWorkExperience(ctx, repository.HydrateWorkExperienceParams{
		ID:          newID,
		UserID:      pgUserID,
		JobTitle:    exp.JobTitle,
		CompanyName: exp.CompanyName,
		Location:    pgtext(exp.Location),
		StartDate:   exp.StartDate,
		EndDate:     pgtext(exp.EndDate),
		Description: pgtext(exp.Description),
		SortOrder:   int32(exp.SortOrder),
		IsVisible:   visibleOrDefault(exp.IsVisible),
	}); err != nil {
		return pgtype.UUID{}, 0, fmt.Errorf("hydrating work experience: %w", err)
	}

	// Import experience details (bullet points).
	detailCount := 0
	for _, detail := range exp.Details {
		detailID := newPgUUID()
		if err := s.queries.HydrateExperienceDetail(ctx, repository.HydrateExperienceDetailParams{
			ID:           detailID,
			ExperienceID: newID,
			UserID:       pgUserID,
			Content:      detail.Content,
			SortOrder:    int32(detail.SortOrder),
			IsVisible:    visibleOrDefault(detail.IsVisible),
		}); err != nil {
			slog.Warn("import: skipping experience detail",
				"experience_title", exp.JobTitle,
				"content", truncate(detail.Content, 60),
				"error", err.Error(),
			)
			continue
		}
		if detail.ID != "" {
			detailIDMap[detail.ID] = detailID
		}
		detailCount++
	}

	return newID, detailCount, nil
}

// importAccomplishment inserts a single accomplishment and links it to the
// imported skills it referenced. Returns the new ID.
func (s *ImportService) importAccomplishment(ctx context.Context, pgUserID pgtype.UUID, acc ExportAccomplishment, experienceIDMap, skillIDMap map[string]pgtype.UUID) (pgtype.UUID, error) {
	newID := newPgUUID()

	// Resolve the experience ID if the accomplishment was linked to one.
	var experienceID pgtype.UUID
	if acc.ExperienceID != "" {
		if mapped, ok := experienceIDMap[acc.ExperienceID]; ok {
			experienceID = mapped
		}
		// If the original experience wasn't imported, leave unlinked.
	}

	if err := s.queries.HydrateAccomplishment(ctx, repository.HydrateAccomplishmentParams{
		ID:           newID,
		UserID:       pgUserID,
		ExperienceID: experienceID,
		Description:  acc.Description,
		Impact:       pgtext(acc.Impact),
		Category:     pgtext(acc.Category),
		Tags:         acc.Tags,
		SortOrder:    int32(acc.SortOrder),
		IsVisible:    visibleOrDefault(acc.IsVisible),
	}); err != nil {
		return pgtype.UUID{}, fmt.Errorf("hydrating accomplishment: %w", err)
	}

	// A link to a skill that was not imported is dropped; the accomplishment
	// itself is still worth keeping.
	for _, oldSkillID := range acc.SkillIDs {
		skillID, ok := skillIDMap[oldSkillID]
		if !ok {
			continue
		}
		if err := s.queries.HydrateAccomplishmentSkill(ctx, repository.HydrateAccomplishmentSkillParams{
			AccomplishmentID: newID,
			SkillID:          skillID,
			UserID:           pgUserID,
		}); err != nil {
			slog.Warn("import: skipping accomplishment skill link",
				"description", truncate(acc.Description, 60),
				"error", err.Error(),
			)
		}
	}

	return newID, nil
}

// importSkill inserts a single skill and returns its new ID.
func (s *ImportService) importSkill(ctx context.Context, pgUserID pgtype.UUID, sk ExportSkill) (pgtype.UUID, error) {
	newID := newPgUUID()

	var yearsExp pgtype.Int4
	if sk.YearsExperience != nil {
		yearsExp = pgtype.Int4{Int32: int32(*sk.YearsExperience), Valid: true}
	}

	if err := s.queries.HydrateSkill(ctx, repository.HydrateSkillParams{
		ID:              newID,
		UserID:          pgUserID,
		Name:            sk.Name,
		Category:        sk.Category,
		Proficiency:     pgtext(sk.Proficiency),
		YearsExperience: yearsExp,
	}); err != nil {
		return pgtype.UUID{}, fmt.Errorf("hydrating skill: %w", err)
	}

	return newID, nil
}

// importEducation inserts a single education entry.
func (s *ImportService) importEducation(ctx context.Context, pgUserID pgtype.UUID, ed ExportEducation) error {
	newID := newPgUUID()

	if err := s.queries.HydrateEducation(ctx, repository.HydrateEducationParams{
		ID:              newID,
		UserID:          pgUserID,
		Institution:     ed.Institution,
		Degree:          pgtext(ed.Degree),
		FieldOfStudy:    pgtext(ed.FieldOfStudy),
		StartDate:       pgtext(ed.StartDate),
		EndDate:         pgtext(ed.EndDate),
		Gpa:             pgtext(ed.GPA),
		Description:     pgtext(ed.Description),
		IsCertification: ed.IsCertification,
		SortOrder:       int32(ed.SortOrder),
		IsVisible:       visibleOrDefault(ed.IsVisible),
	}); err != nil {
		return fmt.Errorf("hydrating education: %w", err)
	}

	return nil
}

// importApplication inserts a single job application and returns its new ID.
func (s *ImportService) importApplication(ctx context.Context, pgUserID pgtype.UUID, app ExportJobApplication) (pgtype.UUID, error) {
	newID := newPgUUID()

	if err := s.queries.HydrateJobApplication(ctx, repository.HydrateJobApplicationParams{
		ID:                 newID,
		UserID:             pgUserID,
		JobUrl:             pgtext(app.JobURL),
		JobTitle:           pgtext(app.JobTitle),
		CompanyName:        pgtext(app.CompanyName),
		Location:           pgtext(app.Location),
		JobDescription:     pgtext(app.JobDescription),
		CompanyResearch:    jsonOrNil(app.CompanyResearch),
		FetchStatus:        "done",
		FetchError:         pgtype.Text{},
		Status:             coalesce(app.Status, "imported"),
		GenerationStep:     coalesce(app.GenerationStep, "idle"),
		CoverLetterContent: pgtext(app.CoverLetterContent),
		ApplicationStage:   validApplicationStageOr(app.ApplicationStage, "none"),
	}); err != nil {
		return pgtype.UUID{}, fmt.Errorf("hydrating job application: %w", err)
	}

	return newID, nil
}

// importGeneratedCV inserts one generated CV under the new application ID,
// remapping its selected accomplishment and detail IDs. Usage figures (tokens,
// cost, timing) are billing history of the original account and are not
// carried over.
func (s *ImportService) importGeneratedCV(ctx context.Context, pgUserID, appID pgtype.UUID, cv ExportGeneratedCV, accomplishmentIDMap, detailIDMap map[string]pgtype.UUID) error {
	content := jsonOrNil(cv.CVContent)
	if content == nil {
		return fmt.Errorf("generated CV has no content")
	}

	return s.queries.HydrateGeneratedCV(ctx, repository.HydrateGeneratedCVParams{
		ID:                        newPgUUID(),
		JobApplicationID:          appID,
		UserID:                    pgUserID,
		TemplateID:                coalesce(cv.TemplateID, "default"),
		CvContent:                 content,
		CvHtml:                    pgtext(cv.CVHTML),
		SelectedAccomplishmentIds: remapIDs(cv.SelectedAccomplishmentIDs, accomplishmentIDMap),
		SelectedDetailIds:         remapIDs(cv.SelectedDetailIDs, detailIDMap),
		AiModelUsed:               pgtext(cv.AIModelUsed),
		TotalCost:                 pgtype.Numeric{Int: big.NewInt(0), Valid: true},
	})
}

// importCustomSection inserts a custom section and its entries. Returns the
// number of entries imported; failed entries are recorded on counts.
func (s *ImportService) importCustomSection(ctx context.Context, pgUserID pgtype.UUID, sec ExportCustomSection, counts *ImportCounts) (int, error) {
	if sec.Title == "" {
		return 0, fmt.Errorf("custom section has no title")
	}

	sectionID := newPgUUID()
	if err := s.queries.HydrateCustomSection(ctx, repository.HydrateCustomSectionParams{
		ID:        sectionID,
		UserID:    pgUserID,
		Title:     sec.Title,
		SortOrder: int32(sec.SortOrder),
		IsVisible: sec.IsVisible,
	}); err != nil {
		return 0, fmt.Errorf("hydrating custom section: %w", err)
	}

	entryCount := 0
	for _, e := range sec.Entries {
		if err := s.queries.HydrateCustomSectionEntry(ctx, repository.HydrateCustomSectionEntryParams{
			ID:          newPgUUID(),
			SectionID:   sectionID,
			UserID:      pgUserID,
			Title:       pgtext(e.Title),
			Subtitle:    pgtext(e.Subtitle),
			Description: pgtext(e.Description),
			StartDate:   pgtext(e.StartDate),
			EndDate:     pgtext(e.EndDate),
			Url:         pgtext(e.URL),
			SortOrder:   int32(e.SortOrder),
			IsVisible:   visibleOrDefault(e.IsVisible),
		}); err != nil {
			slog.Warn("import: skipping custom section entry",
				"section", sec.Title,
				"error", err.Error(),
			)
			counts.Skip(fmt.Sprintf("entry %q in section %q", truncate(e.Title, 60), sec.Title))
			continue
		}
		entryCount++
	}

	return entryCount, nil
}

// remapIDs translates archive IDs to the new IDs, dropping any that were not
// imported. Returns an empty (non-nil) slice so array columns stay '{}'.
func remapIDs(oldIDs []string, idMap map[string]pgtype.UUID) []pgtype.UUID {
	out := make([]pgtype.UUID, 0, len(oldIDs))
	for _, old := range oldIDs {
		if id, ok := idMap[old]; ok {
			out = append(out, id)
		}
	}
	return out
}

// jsonOrNil returns raw JSON, or nil for absent or JSON-null values so the
// column is stored as SQL NULL.
func jsonOrNil(raw json.RawMessage) []byte {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	return raw
}

// validApplicationStageOr returns stage if it is a known application stage,
// otherwise fallback.
func validApplicationStageOr(stage, fallback string) string {
	if ValidApplicationStages[stage] {
		return stage
	}
	return fallback
}

// newPgUUID generates a new random UUID as pgtype.UUID.
func newPgUUID() pgtype.UUID {
	id := uuid.New()
	return pgtype.UUID{Bytes: id, Valid: true}
}

// pgtext converts a string to pgtype.Text, marking empty strings as invalid.
func pgtext(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

// coalesce returns the first non-empty string, or fallback if val is empty.
func coalesce(val, fallback string) string {
	if val == "" {
		return fallback
	}
	return val
}

// truncate returns at most n characters of s for logging purposes.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
