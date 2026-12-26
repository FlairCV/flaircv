// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"time"

	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// ExportFormatVersion is the data.json format version.
//
//	1 (absent): profile, experiences, accomplishments, skills, education and
//	            application metadata only.
//	2:          adds custom sections, accomplishment-skill links, the
//	            certification flag, cover letters, generated CVs, company
//	            research, application stage and output-language settings.
//
// Version-1 archives still import: every field added in 2 is optional.
const ExportFormatVersion = 2

// ExportData holds the complete user data export.
type ExportData struct {
	FormatVersion   int                    `json:"format_version,omitempty"`
	ExportedAt      time.Time              `json:"exported_at"`
	Profile         *ExportProfile         `json:"profile"`
	Experiences     []ExportExperience     `json:"experiences"`
	Accomplishments []ExportAccomplishment `json:"accomplishments"`
	Skills          []ExportSkill          `json:"skills"`
	Education       []ExportEducation      `json:"education"`
	Applications    []ExportJobApplication `json:"applications"`
	CustomSections  []ExportCustomSection  `json:"custom_sections,omitempty"`
}

// ExportProfile holds the exported profile data with PII decrypted.
type ExportProfile struct {
	Email               string          `json:"email"`
	Name                string          `json:"name"`
	Phone               string          `json:"phone,omitempty"`
	Address             string          `json:"address,omitempty"`
	ProfessionalSummary string          `json:"professional_summary,omitempty"`
	LinkedinURL         string          `json:"linkedin_url,omitempty"`
	GithubURL           string          `json:"github_url,omitempty"`
	PortfolioURL        string          `json:"portfolio_url,omitempty"`
	PhotoURL            string          `json:"photo_url,omitempty"`
	PhotoSettings       json.RawMessage `json:"photo_settings,omitempty"`

	// CV output language preference.
	OutputLanguageMode        string `json:"output_language_mode,omitempty"`
	CustomOutputLanguageCode  string `json:"custom_output_language_code,omitempty"`
	CustomOutputLanguageLabel string `json:"custom_output_language_label,omitempty"`

	CreatedAt string `json:"created_at"`
}

// ExportExperience holds an exported work experience.
type ExportExperience struct {
	ID          string                   `json:"id"`
	JobTitle    string                   `json:"job_title"`
	CompanyName string                   `json:"company_name"`
	Location    string                   `json:"location,omitempty"`
	StartDate   string                   `json:"start_date"`
	EndDate     string                   `json:"end_date,omitempty"`
	Description string                   `json:"description,omitempty"`
	Details     []ExportExperienceDetail `json:"details,omitempty"`
	SortOrder   int                      `json:"sort_order"`
	// IsVisible is a pointer so archives written before the flag existed
	// (field absent) import as visible rather than hidden.
	IsVisible *bool  `json:"is_visible,omitempty"`
	CreatedAt string `json:"created_at"`
}

// ExportExperienceDetail holds an exported experience detail (bullet point).
type ExportExperienceDetail struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	SortOrder int    `json:"sort_order"`
	IsVisible *bool  `json:"is_visible,omitempty"`
	CreatedAt string `json:"created_at"`
}

// ExportAccomplishment holds an exported accomplishment.
type ExportAccomplishment struct {
	ID           string   `json:"id"`
	ExperienceID string   `json:"experience_id,omitempty"`
	Description  string   `json:"description"`
	Impact       string   `json:"impact,omitempty"`
	Category     string   `json:"category,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	SkillIDs     []string `json:"skill_ids,omitempty"`
	SortOrder    int      `json:"sort_order"`
	IsVisible    *bool    `json:"is_visible,omitempty"`
	CreatedAt    string   `json:"created_at"`
}

// ExportSkill holds an exported skill.
type ExportSkill struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Category        string `json:"category"`
	Proficiency     string `json:"proficiency,omitempty"`
	YearsExperience *int   `json:"years_experience,omitempty"`
	CreatedAt       string `json:"created_at"`
}

// ExportEducation holds an exported education entry.
type ExportEducation struct {
	ID              string `json:"id"`
	Institution     string `json:"institution"`
	Degree          string `json:"degree,omitempty"`
	FieldOfStudy    string `json:"field_of_study,omitempty"`
	StartDate       string `json:"start_date,omitempty"`
	EndDate         string `json:"end_date,omitempty"`
	GPA             string `json:"gpa,omitempty"`
	Description     string `json:"description,omitempty"`
	IsCertification bool   `json:"is_certification"`
	SortOrder       int    `json:"sort_order"`
	// IsVisible is a pointer so archives written before the flag existed
	// (field absent) import as visible rather than hidden.
	IsVisible *bool  `json:"is_visible,omitempty"`
	CreatedAt string `json:"created_at"`
}

// ExportJobApplication holds an exported job application.
type ExportJobApplication struct {
	ID             string `json:"id"`
	JobURL         string `json:"job_url,omitempty"`
	JobTitle       string `json:"job_title,omitempty"`
	CompanyName    string `json:"company_name,omitempty"`
	Location       string `json:"location,omitempty"`
	JobDescription string `json:"job_description,omitempty"`
	Status         string `json:"status"`
	GenerationStep string `json:"generation_step,omitempty"`
	HasCoverLetter bool   `json:"has_cover_letter"`
	CreatedAt      string `json:"created_at"`

	ApplicationStage   string              `json:"application_stage,omitempty"`
	CompanyResearch    json.RawMessage     `json:"company_research,omitempty"`
	CoverLetterContent string              `json:"cover_letter_content,omitempty"`
	GeneratedCVs       []ExportGeneratedCV `json:"generated_cvs,omitempty"`
}

// ExportGeneratedCV holds one generated CV of a job application. The selected
// IDs refer to accomplishment and experience-detail IDs elsewhere in the same
// archive.
type ExportGeneratedCV struct {
	ID                        string          `json:"id"`
	TemplateID                string          `json:"template_id"`
	CVContent                 json.RawMessage `json:"cv_content"`
	CVHTML                    string          `json:"cv_html,omitempty"`
	SelectedAccomplishmentIDs []string        `json:"selected_accomplishment_ids,omitempty"`
	SelectedDetailIDs         []string        `json:"selected_detail_ids,omitempty"`
	AIModelUsed               string          `json:"ai_model_used,omitempty"`
	CreatedAt                 string          `json:"created_at"`
}

// ExportCustomSection holds a user-defined CV section and its entries.
type ExportCustomSection struct {
	ID        string                     `json:"id"`
	Title     string                     `json:"title"`
	SortOrder int                        `json:"sort_order"`
	IsVisible bool                       `json:"is_visible"`
	Entries   []ExportCustomSectionEntry `json:"entries,omitempty"`
	CreatedAt string                     `json:"created_at"`
}

// ExportCustomSectionEntry holds one entry of a custom section.
type ExportCustomSectionEntry struct {
	ID          string `json:"id"`
	Title       string `json:"title,omitempty"`
	Subtitle    string `json:"subtitle,omitempty"`
	Description string `json:"description,omitempty"`
	StartDate   string `json:"start_date,omitempty"`
	EndDate     string `json:"end_date,omitempty"`
	URL         string `json:"url,omitempty"`
	SortOrder   int    `json:"sort_order"`
	IsVisible   *bool  `json:"is_visible,omitempty"`
	CreatedAt   string `json:"created_at"`
}

// ExportResult contains the generated export files.
type ExportResult struct {
	DataJSON           []byte // data.json — all user data
	AccomplishmentsCSV []byte // accomplishments.csv
	SkillsCSV          []byte // skills.csv
}

// ExportService aggregates all user data for export.
type ExportService struct {
	queries   *repository.Queries
	encryptor *crypto.Encryptor
}

// NewExportService creates a new export service.
func NewExportService(queries *repository.Queries, encryptor *crypto.Encryptor) *ExportService {
	return &ExportService{
		queries:   queries,
		encryptor: encryptor,
	}
}

// GenerateExport aggregates all user data and returns JSON + CSV files.
func (s *ExportService) GenerateExport(ctx context.Context, userID uuid.UUID) (*ExportResult, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// Gather all data in parallel would be nice, but sequential is simpler
	// and export is a rare, non-latency-critical operation.

	// 1. Profile.
	profile, err := s.exportProfile(ctx, pgUserID, userID)
	if err != nil {
		return nil, fmt.Errorf("exporting profile: %w", err)
	}

	// 2. Work experiences.
	experiences, err := s.exportExperiences(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("exporting experiences: %w", err)
	}

	// 3. Accomplishments.
	accomplishments, err := s.exportAccomplishments(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("exporting accomplishments: %w", err)
	}

	// 4. Skills.
	skills, err := s.exportSkills(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("exporting skills: %w", err)
	}

	// 5. Education.
	education, err := s.exportEducation(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("exporting education: %w", err)
	}

	// 6. Job applications.
	applications, err := s.exportApplications(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("exporting applications: %w", err)
	}

	// 7. Custom sections and their entries.
	customSections, err := s.exportCustomSections(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("exporting custom sections: %w", err)
	}

	// Build the aggregate export struct.
	exportData := ExportData{
		FormatVersion:   ExportFormatVersion,
		ExportedAt:      time.Now().UTC(),
		Profile:         profile,
		Experiences:     experiences,
		Accomplishments: accomplishments,
		Skills:          skills,
		Education:       education,
		Applications:    applications,
		CustomSections:  customSections,
	}

	// Marshal to JSON.
	dataJSON, err := json.MarshalIndent(exportData, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshalling export JSON: %w", err)
	}

	// Generate CSV files.
	accomplishmentsCSV, err := s.accomplishmentsToCSV(accomplishments)
	if err != nil {
		return nil, fmt.Errorf("generating accomplishments CSV: %w", err)
	}

	skillsCSV, err := s.skillsToCSV(skills)
	if err != nil {
		return nil, fmt.Errorf("generating skills CSV: %w", err)
	}

	return &ExportResult{
		DataJSON:           dataJSON,
		AccomplishmentsCSV: accomplishmentsCSV,
		SkillsCSV:          skillsCSV,
	}, nil
}

// exportProfile fetches and decrypts the user profile.
func (s *ExportService) exportProfile(ctx context.Context, pgUserID pgtype.UUID, userID uuid.UUID) (*ExportProfile, error) {
	row, err := s.queries.GetProfileByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	// A decrypt failure must fail the export rather than export an empty field.
	//
	// This is the user's backup. An export that silently drops their name, phone
	// and address is worse than one that refuses to run: they have no way to
	// tell, so they keep the file believing it is complete, and they find out
	// only when they try to restore from it — which is the one moment nothing
	// can be done about it. An error at least tells them now, while the data is
	// still in the database.
	//
	// An absent field is not a failure: Decrypt returns ("", nil) for empty
	// ciphertext, so a user who never set a phone number exports cleanly.
	name, err := s.encryptor.Decrypt(row.EncryptedName, userID)
	if err != nil {
		return nil, fmt.Errorf("decrypting profile name: %w", err)
	}
	phone, err := s.encryptor.Decrypt(row.EncryptedPhone, userID)
	if err != nil {
		return nil, fmt.Errorf("decrypting profile phone: %w", err)
	}
	address, err := s.encryptor.Decrypt(row.EncryptedAddress, userID)
	if err != nil {
		return nil, fmt.Errorf("decrypting profile address: %w", err)
	}

	return &ExportProfile{
		Email:               row.Email,
		Name:                name,
		Phone:               phone,
		Address:             address,
		ProfessionalSummary: row.ProfessionalSummary.String,
		LinkedinURL:         row.LinkedinUrl.String,
		GithubURL:           row.GithubUrl.String,
		PortfolioURL:        row.PortfolioUrl.String,
		PhotoURL:            row.PhotoUrl.String,
		PhotoSettings:       row.PhotoSettings,

		OutputLanguageMode:        row.OutputLanguageMode,
		CustomOutputLanguageCode:  row.CustomOutputLanguageCode.String,
		CustomOutputLanguageLabel: row.CustomOutputLanguageLabel.String,

		CreatedAt: formatTimestamptz(row.CreatedAt),
	}, nil
}

// exportExperiences fetches all work experiences and their details for the user.
func (s *ExportService) exportExperiences(ctx context.Context, pgUserID pgtype.UUID) ([]ExportExperience, error) {
	rows, err := s.queries.ListWorkExperiencesByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	// Fetch all experience details in one query and group by experience ID.
	allDetails, err := s.queries.ListAllExperienceDetailsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing experience details: %w", err)
	}
	detailsByExpID := make(map[string][]ExportExperienceDetail, len(rows))
	for _, d := range allDetails {
		expID := exportUUID(d.ExperienceID)
		detailsByExpID[expID] = append(detailsByExpID[expID], ExportExperienceDetail{
			ID:        exportUUID(d.ID),
			Content:   d.Content,
			SortOrder: int(d.SortOrder),
			IsVisible: boolPtr(d.IsVisible),
			CreatedAt: formatTimestamptz(d.CreatedAt),
		})
	}

	result := make([]ExportExperience, 0, len(rows))
	for _, row := range rows {
		expID := exportUUID(row.ID)
		exp := ExportExperience{
			ID:          expID,
			JobTitle:    row.JobTitle,
			CompanyName: row.CompanyName,
			Location:    row.Location.String,
			StartDate:   row.StartDate,
			Description: row.Description.String,
			Details:     detailsByExpID[expID],
			SortOrder:   int(row.SortOrder),
			IsVisible:   boolPtr(row.IsVisible),
			CreatedAt:   formatTimestamptz(row.CreatedAt),
		}
		if row.EndDate.Valid {
			exp.EndDate = row.EndDate.String
		}
		result = append(result, exp)
	}

	return result, nil
}

// exportAccomplishments fetches all accomplishments for the user.
func (s *ExportService) exportAccomplishments(ctx context.Context, pgUserID pgtype.UUID) ([]ExportAccomplishment, error) {
	rows, err := s.queries.ListAccomplishmentsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	links, err := s.queries.ListAllAccomplishmentSkillsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing accomplishment skills: %w", err)
	}
	skillsByAccID := make(map[string][]string, len(links))
	for _, l := range links {
		accID := exportUUID(l.AccomplishmentID)
		skillsByAccID[accID] = append(skillsByAccID[accID], exportUUID(l.SkillID))
	}

	result := make([]ExportAccomplishment, 0, len(rows))
	for _, row := range rows {
		a := ExportAccomplishment{
			ID:          exportUUID(row.ID),
			Description: row.Description,
			Impact:      row.Impact.String,
			Category:    row.Category.String,
			Tags:        row.Tags,
			SkillIDs:    skillsByAccID[exportUUID(row.ID)],
			SortOrder:   int(row.SortOrder),
			IsVisible:   boolPtr(row.IsVisible),
			CreatedAt:   formatTimestamptz(row.CreatedAt),
		}
		if row.ExperienceID.Valid {
			a.ExperienceID = exportUUID(row.ExperienceID)
		}
		result = append(result, a)
	}

	return result, nil
}

// exportSkills fetches all skills for the user.
func (s *ExportService) exportSkills(ctx context.Context, pgUserID pgtype.UUID) ([]ExportSkill, error) {
	rows, err := s.queries.ListSkillsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	result := make([]ExportSkill, 0, len(rows))
	for _, row := range rows {
		sk := ExportSkill{
			ID:          exportUUID(row.ID),
			Name:        row.Name,
			Category:    row.Category,
			Proficiency: row.Proficiency.String,
			CreatedAt:   formatTimestamptz(row.CreatedAt),
		}
		if row.YearsExperience.Valid {
			years := int(row.YearsExperience.Int32)
			sk.YearsExperience = &years
		}
		result = append(result, sk)
	}

	return result, nil
}

// exportEducation fetches all education entries for the user.
func (s *ExportService) exportEducation(ctx context.Context, pgUserID pgtype.UUID) ([]ExportEducation, error) {
	rows, err := s.queries.ListEducationByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	result := make([]ExportEducation, 0, len(rows))
	for _, row := range rows {
		ed := ExportEducation{
			ID:              exportUUID(row.ID),
			Institution:     row.Institution,
			Degree:          row.Degree.String,
			FieldOfStudy:    row.FieldOfStudy.String,
			GPA:             row.Gpa.String,
			Description:     row.Description.String,
			IsCertification: row.IsCertification,
			SortOrder:       int(row.SortOrder),
			IsVisible:       boolPtr(row.IsVisible),
			CreatedAt:       formatTimestamptz(row.CreatedAt),
		}
		if row.StartDate.Valid {
			ed.StartDate = row.StartDate.String
		}
		if row.EndDate.Valid {
			ed.EndDate = row.EndDate.String
		}
		result = append(result, ed)
	}

	return result, nil
}

// exportApplications fetches all job applications for the user.
func (s *ExportService) exportApplications(ctx context.Context, pgUserID pgtype.UUID) ([]ExportJobApplication, error) {
	rows, err := s.queries.ListJobApplicationsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	cvs, err := s.queries.ListAllGeneratedCVsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing generated CVs: %w", err)
	}
	cvsByAppID := make(map[string][]ExportGeneratedCV, len(rows))
	for _, cv := range cvs {
		appID := exportUUID(cv.JobApplicationID)
		cvsByAppID[appID] = append(cvsByAppID[appID], ExportGeneratedCV{
			ID:                        exportUUID(cv.ID),
			TemplateID:                cv.TemplateID,
			CVContent:                 cv.CvContent,
			CVHTML:                    cv.CvHtml.String,
			SelectedAccomplishmentIDs: exportUUIDs(cv.SelectedAccomplishmentIds),
			SelectedDetailIDs:         exportUUIDs(cv.SelectedDetailIds),
			AIModelUsed:               cv.AiModelUsed.String,
			CreatedAt:                 formatTimestamptz(cv.CreatedAt),
		})
	}

	result := make([]ExportJobApplication, 0, len(rows))
	for _, row := range rows {
		appID := exportUUID(row.ID)
		app := ExportJobApplication{
			ID:             appID,
			JobURL:         row.JobUrl.String,
			JobTitle:       row.JobTitle.String,
			CompanyName:    row.CompanyName.String,
			Location:       row.Location.String,
			JobDescription: row.JobDescription.String,
			Status:         row.Status,
			GenerationStep: row.GenerationStep,
			HasCoverLetter: row.CoverLetterContent.Valid && row.CoverLetterContent.String != "",
			CreatedAt:      formatTimestamptz(row.CreatedAt),

			ApplicationStage:   row.ApplicationStage,
			CompanyResearch:    row.CompanyResearch,
			CoverLetterContent: row.CoverLetterContent.String,
			GeneratedCVs:       cvsByAppID[appID],
		}
		result = append(result, app)
	}

	return result, nil
}

// exportCustomSections fetches all custom sections with their entries nested.
func (s *ExportService) exportCustomSections(ctx context.Context, pgUserID pgtype.UUID) ([]ExportCustomSection, error) {
	sections, err := s.queries.ListCustomSectionsByUserID(ctx, pgUserID)
	if err != nil {
		return nil, err
	}

	entries, err := s.queries.ListAllCustomSectionEntriesByUserID(ctx, pgUserID)
	if err != nil {
		return nil, fmt.Errorf("listing custom section entries: %w", err)
	}
	entriesBySectionID := make(map[string][]ExportCustomSectionEntry, len(sections))
	for _, e := range entries {
		sectionID := exportUUID(e.SectionID)
		entriesBySectionID[sectionID] = append(entriesBySectionID[sectionID], ExportCustomSectionEntry{
			ID:          exportUUID(e.ID),
			Title:       e.Title.String,
			Subtitle:    e.Subtitle.String,
			Description: e.Description.String,
			StartDate:   e.StartDate.String,
			EndDate:     e.EndDate.String,
			URL:         e.Url.String,
			SortOrder:   int(e.SortOrder),
			IsVisible:   boolPtr(e.IsVisible),
			CreatedAt:   formatTimestamptz(e.CreatedAt),
		})
	}

	result := make([]ExportCustomSection, 0, len(sections))
	for _, sec := range sections {
		secID := exportUUID(sec.ID)
		result = append(result, ExportCustomSection{
			ID:        secID,
			Title:     sec.Title,
			SortOrder: int(sec.SortOrder),
			IsVisible: sec.IsVisible,
			Entries:   entriesBySectionID[secID],
			CreatedAt: formatTimestamptz(sec.CreatedAt),
		})
	}

	return result, nil
}

// accomplishmentsToCSV generates a CSV file from accomplishments.
func (s *ExportService) accomplishmentsToCSV(accomplishments []ExportAccomplishment) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Write header.
	if err := w.Write([]string{"id", "experience_id", "description", "impact", "category", "tags", "sort_order", "created_at"}); err != nil {
		return nil, err
	}

	for _, a := range accomplishments {
		tags := ""
		if len(a.Tags) > 0 {
			tagsJSON, _ := json.Marshal(a.Tags)
			tags = string(tagsJSON)
		}
		if err := w.Write([]string{
			a.ID,
			a.ExperienceID,
			a.Description,
			a.Impact,
			a.Category,
			tags,
			fmt.Sprintf("%d", a.SortOrder),
			a.CreatedAt,
		}); err != nil {
			return nil, err
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// skillsToCSV generates a CSV file from skills.
func (s *ExportService) skillsToCSV(skills []ExportSkill) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Write header.
	if err := w.Write([]string{"id", "name", "category", "proficiency", "years_experience", "created_at"}); err != nil {
		return nil, err
	}

	for _, sk := range skills {
		yearsExp := ""
		if sk.YearsExperience != nil {
			yearsExp = fmt.Sprintf("%d", *sk.YearsExperience)
		}
		if err := w.Write([]string{
			sk.ID,
			sk.Name,
			sk.Category,
			sk.Proficiency,
			yearsExp,
			sk.CreatedAt,
		}); err != nil {
			return nil, err
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// exportUUID converts a pgtype.UUID to its string representation.
func exportUUID(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return uuid.UUID(id.Bytes).String()
}

// exportUUIDs converts a slice of pgtype.UUID to strings, dropping invalid ones.
func exportUUIDs(ids []pgtype.UUID) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id.Valid {
			out = append(out, exportUUID(id))
		}
	}
	return out
}

// formatTimestamptz formats a pgtype.Timestamptz as an ISO 8601 string.
func formatTimestamptz(ts pgtype.Timestamptz) string {
	if !ts.Valid {
		return ""
	}
	return ts.Time.UTC().Format(time.RFC3339)
}

// boolPtr returns a pointer to b.
func boolPtr(b bool) *bool { return &b }

// visibleOrDefault resolves an optional is_visible flag from an archive:
// absent means the archive predates the flag, so the item is visible.
func visibleOrDefault(v *bool) bool {
	if v == nil {
		return true
	}
	return *v
}
