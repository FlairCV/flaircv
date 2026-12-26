// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/flaircv/flaircv/backend/internal/ai"
	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/email"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/flaircv/flaircv/backend/internal/sse"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// cvGenerationFallbackPrice is the fallback cost for a CV generation when the DB lookup fails.
const cvGenerationFallbackPrice = "0.2500"

// System defaults for accomplishment/detail selection when neither the request
// nor the user profile specifies a value.
const (
	defaultMaxAccomplishments   = 5
	defaultMaxExperienceDetails = 14
)

// GenerateCVOptions holds optional per-generation overrides passed from the
// request body. Zero values mean "use the user's saved default."
type GenerateCVOptions struct {
	MaxAccomplishments   int
	MaxExperienceDetails int
}

// GeneratedCVData holds generated CV data returned to the caller.
type GeneratedCVData struct {
	ID               uuid.UUID
	JobApplicationID uuid.UUID
	TemplateID       string
	CVContent        json.RawMessage
	CVHtml           string
	AIModelUsed      string
	InputTokens      int
	OutputTokens     int
	TotalCost        string
	GenerationTimeMs int
	CreatedAt        time.Time
}

// CVGenerationService handles the AI pipeline for CV generation.
type CVGenerationService struct {
	queries              *repository.Queries
	encryptor            *crypto.Encryptor
	notifier             sse.ProgressNotifier
	auditLogger          audit.Logger
	emailSender          email.Sender
	frontendURL          string
	customSectionService *CustomSectionService
	notificationService  *NotificationService
	creditGate           CreditGate
	decorator            CVDecorator
}

// SetDecorator installs the edition's CV decorator. Called once at startup.
func (s *CVGenerationService) SetDecorator(d CVDecorator) {
	if d != nil {
		s.decorator = d
	}
}

// NewCVGenerationService creates a new CV generation service.
func NewCVGenerationService(queries *repository.Queries, encryptor *crypto.Encryptor, notifier sse.ProgressNotifier, auditLogger audit.Logger, emailSender email.Sender, frontendURL string, customSectionService *CustomSectionService, notificationService *NotificationService, creditGate CreditGate) *CVGenerationService {
	return &CVGenerationService{
		queries:              queries,
		encryptor:            encryptor,
		notifier:             notifier,
		auditLogger:          auditLogger,
		emailSender:          emailSender,
		frontendURL:          frontendURL,
		customSectionService: customSectionService,
		notificationService:  notificationService,
		creditGate:           creditGate,
		decorator:            noopCVDecorator{},
	}
}

// staleGeneratingTimeout is the duration after which a job stuck in "generating"
// status is considered stale and automatically reset to "failed". This handles
// cases where the server crashed, a context was cancelled between status writes,
// or any other scenario that left the job in a permanent "generating" state.
const staleGeneratingTimeout = 5 * time.Minute

// GenerateCV validates inputs, sets status to "generating", and launches the AI
// pipeline in a background goroutine. The caller returns immediately — the
// frontend polls for status updates.
//
// Pipeline steps (run in background):
// 1. parse_job → 2. research_company → 3. select_accomplishments →
// 4. select_experience_details → 5. assemble_cv → 6. store → 7. update status
func (s *CVGenerationService) GenerateCV(ctx context.Context, userID uuid.UUID, jobID uuid.UUID, opts GenerateCVOptions) error {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}

	// 1. Load the job application.
	job, err := s.queries.GetJobApplicationByID(ctx, repository.GetJobApplicationByIDParams{
		ID:     pgJobID,
		UserID: pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return fmt.Errorf("%w: job application not found", domain.ErrNotFound)
		}
		return fmt.Errorf("getting job application: %w", err)
	}

	// Must have a job description.
	if !job.JobDescription.Valid || strings.TrimSpace(job.JobDescription.String) == "" {
		return fmt.Errorf("%w: job application has no job description — paste the text manually first", domain.ErrValidation)
	}

	// Allow generation from draft, failed, or completed status.
	// If stuck in "generating" for longer than staleGeneratingTimeout, auto-recover.
	if job.Status == "generating" {
		if job.UpdatedAt.Valid && time.Since(job.UpdatedAt.Time) > staleGeneratingTimeout {
			slog.Warn("auto-recovering stale generating job",
				slog.String("user_id", userID.String()),
				slog.String("job_id", jobID.String()),
				slog.Duration("stale_for", time.Since(job.UpdatedAt.Time)),
			)
			// Reset to failed so the guard below allows re-generation.
			_ = s.queries.UpdateJobApplicationStatus(ctx, repository.UpdateJobApplicationStatusParams{
				ID:     pgJobID,
				UserID: pgUserID,
				Status: "failed",
			})
			s.clearGenerationStep(ctx, userID, jobID)
			job.Status = "failed"
		} else {
			return fmt.Errorf("%w: CV generation already in progress", domain.ErrValidation)
		}
	}

	if job.Status != "draft" && job.Status != "failed" && job.Status != "completed" {
		return fmt.Errorf("%w: CV generation already in progress", domain.ErrValidation)
	}

	// 2. Resolve AI client (uses request context — fast DB lookup).
	aiClient, platformModel, maxTokens, err := s.resolveAIClient(ctx, userID)
	if err != nil {
		return err
	}

	// Check if using BYOK (user's own key) vs platform-managed AI.
	isBYOK := true
	userRow, err := s.queries.GetUserByID(ctx, pgUserID)
	if err == nil {
		isBYOK = userRow.AiProvider != "platform"
	}

	// 3. Credit check via CreditGate (no-op in OSS, enforced in enterprise).
	operationPrice, err := s.creditGate.Check(ctx, s.queries, pgUserID, "cv_generation", isBYOK, cvGenerationFallbackPrice)
	if err != nil {
		return err
	}

	// 4. Update status to generating.
	_ = s.queries.UpdateJobApplicationStatus(ctx, repository.UpdateJobApplicationStatusParams{
		ID:     pgJobID,
		UserID: pgUserID,
		Status: "generating",
	})

	slog.Info("starting CV generation pipeline",
		slog.String("user_id", userID.String()),
		slog.String("job_id", jobID.String()),
		slog.String("provider", string(aiClient.ProviderName())),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   userRow.Email,
		EventType:    "cv",
		Action:       "cv.generation_started",
		ResourceType: "job_application",
		ResourceID:   jobID,
		Metadata: map[string]interface{}{
			"provider": string(aiClient.ProviderName()),
			"is_byok":  isBYOK,
		},
	})

	// 5. Resolve CV generation preferences: per-request override → user saved default → system default.
	maxAccomplishments := opts.MaxAccomplishments
	maxExpDetails := opts.MaxExperienceDetails

	if maxAccomplishments <= 0 || maxExpDetails <= 0 {
		prefs, prefErr := s.queries.GetCVPreferences(ctx, pgUserID)
		if prefErr == nil {
			if maxAccomplishments <= 0 {
				maxAccomplishments = int(prefs.CvMaxAccomplishments)
			}
			if maxExpDetails <= 0 {
				maxExpDetails = int(prefs.CvMaxExperienceDetails)
			}
		}
	}
	// Final fallback to system defaults (guards against 0-valued DB rows from before the migration).
	if maxAccomplishments <= 0 {
		maxAccomplishments = defaultMaxAccomplishments
	}
	if maxExpDetails <= 0 {
		maxExpDetails = defaultMaxExperienceDetails
	}

	slog.Info("resolved CV generation preferences",
		slog.String("user_id", userID.String()),
		slog.String("job_id", jobID.String()),
		slog.Int("request_max_accomplishments", opts.MaxAccomplishments),
		slog.Int("request_max_details", opts.MaxExperienceDetails),
		slog.Int("resolved_max_accomplishments", maxAccomplishments),
		slog.Int("resolved_max_details", maxExpDetails),
	)

	// 6. Launch the AI pipeline in a background goroutine.
	// Uses context.Background() so it is NOT cancelled when the HTTP request finishes.
	// The frontend polls for status changes via GET /api/v1/jobs/{id}.
	go s.runGenerationPipeline(context.Background(), userID, userRow.Email, jobID, aiClient, platformModel, maxTokens, isBYOK, operationPrice, job, maxAccomplishments, maxExpDetails)

	return nil
}

// runGenerationPipeline executes the full AI pipeline in the background.
// All database writes use the provided (detached) context so they cannot be
// cancelled by client disconnect.
func (s *CVGenerationService) runGenerationPipeline(
	ctx context.Context,
	userID uuid.UUID,
	actorEmail string,
	jobID uuid.UUID,
	aiClient ai.Client,
	platformModel string,
	maxTokens int,
	isBYOK bool,
	operationPrice string,
	job repository.JobApplication,
	maxAccomplishments int,
	maxExperienceDetails int,
) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}

	startTime := time.Now()

	// Run the AI pipeline.
	result, err := s.runPipeline(ctx, userID, jobID, aiClient, platformModel, maxTokens, job, maxAccomplishments, maxExperienceDetails)
	if err != nil {
		// Pipeline failed — revert status and clear step using the background context.
		_ = s.queries.UpdateJobApplicationStatus(ctx, repository.UpdateJobApplicationStatusParams{
			ID:     pgJobID,
			UserID: pgUserID,
			Status: "failed",
		})
		s.clearGenerationStep(ctx, userID, jobID)

		slog.Error("CV generation pipeline failed",
			slog.String("user_id", userID.String()),
			slog.String("job_id", jobID.String()),
			slog.String("error", err.Error()),
		)

		_ = s.auditLogger.Log(ctx, audit.Event{
			ActorType:    "user",
			ActorID:      userID,
			ActorEmail:   actorEmail,
			EventType:    "cv",
			Action:       "cv.generation_failed",
			ResourceType: "job_application",
			ResourceID:   jobID,
			Metadata: map[string]interface{}{
				"error": err.Error(),
			},
		})
		return
	}

	// Store the generated CV.
	elapsedMs := int(time.Since(startTime).Milliseconds())

	cvContentJSON, err := json.Marshal(result.CVContent)
	if err != nil {
		slog.Error("failed to marshal CV content",
			slog.String("user_id", userID.String()),
			slog.String("job_id", jobID.String()),
			slog.String("error", err.Error()),
		)
		_ = s.queries.UpdateJobApplicationStatus(ctx, repository.UpdateJobApplicationStatusParams{
			ID:     pgJobID,
			UserID: pgUserID,
			Status: "failed",
		})
		s.clearGenerationStep(ctx, userID, jobID)
		return
	}

	totalCostNumeric := stringToNumeric(result.TotalCost)

	cvRow, err := s.queries.CreateGeneratedCV(ctx, repository.CreateGeneratedCVParams{
		JobApplicationID: pgJobID,
		UserID:           pgUserID,
		TemplateID:       "clean",
		CvContent:        cvContentJSON,
		AiModelUsed:      pgtype.Text{String: result.ModelUsed, Valid: result.ModelUsed != ""},
		InputTokens:      int32(result.TotalInputTokens),
		OutputTokens:     int32(result.TotalOutputTokens),
		TotalCost:        totalCostNumeric,
		GenerationTimeMs: pgtype.Int4{Int32: int32(elapsedMs), Valid: true},
	})
	if err != nil {
		slog.Error("failed to store generated CV",
			slog.String("user_id", userID.String()),
			slog.String("job_id", jobID.String()),
			slog.String("error", err.Error()),
		)
		_ = s.queries.UpdateJobApplicationStatus(ctx, repository.UpdateJobApplicationStatusParams{
			ID:     pgJobID,
			UserID: pgUserID,
			Status: "failed",
		})
		s.clearGenerationStep(ctx, userID, jobID)
		return
	}

	// Record credit transaction (no-op in OSS).
	s.creditGate.RecordCVConsumption(ctx, s.queries, userID, cvRow.ID, operationPrice, result.TotalInputTokens, result.TotalOutputTokens, result.TotalCost)

	// Update job status to completed and clear generation step.
	_ = s.queries.UpdateJobApplicationStatus(ctx, repository.UpdateJobApplicationStatusParams{
		ID:     pgJobID,
		UserID: pgUserID,
		Status: "completed",
	})
	s.clearGenerationStep(ctx, userID, jobID)

	cvID := uuidFromPgtype(cvRow.ID)

	slog.Info("CV generation completed",
		slog.String("user_id", userID.String()),
		slog.String("job_id", jobID.String()),
		slog.String("cv_id", cvID.String()),
		slog.Int("input_tokens", result.TotalInputTokens),
		slog.Int("output_tokens", result.TotalOutputTokens),
		slog.Int("elapsed_ms", elapsedMs),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   actorEmail,
		EventType:    "cv",
		Action:       "cv.generation_completed",
		ResourceType: "generated_cv",
		ResourceID:   cvID,
		Metadata: map[string]interface{}{
			"job_application_id": jobID.String(),
			"input_tokens":       result.TotalInputTokens,
			"output_tokens":      result.TotalOutputTokens,
			"elapsed_ms":         elapsedMs,
			"is_byok":            isBYOK,
		},
	})

	// Send generation-complete notification email.
	s.sendGenerationCompleteEmail(ctx, userID, cvID, job.JobTitle.String, job.CompanyName.String)
}

// GetGeneratedCV returns the most recent generated CV for a job application.
func (s *CVGenerationService) GetGeneratedCV(ctx context.Context, userID uuid.UUID, jobID uuid.UUID) (*GeneratedCVData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}

	row, err := s.queries.GetGeneratedCVByJobID(ctx, repository.GetGeneratedCVByJobIDParams{
		JobApplicationID: pgJobID,
		UserID:           pgUserID,
	})
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: no generated CV found for this job application", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting generated CV: %w", err)
	}

	cvHTML := row.CvHtml.String
	if cvHTML != "" {
		cvHTML = s.decorator.Decorate(ctx, userID, uuidFromPgtype(row.ID), cvHTML)
	}

	return &GeneratedCVData{
		ID:               uuidFromPgtype(row.ID),
		JobApplicationID: uuidFromPgtype(row.JobApplicationID),
		TemplateID:       row.TemplateID,
		CVContent:        row.CvContent,
		CVHtml:           cvHTML,
		AIModelUsed:      row.AiModelUsed.String,
		InputTokens:      int(row.InputTokens),
		OutputTokens:     int(row.OutputTokens),
		TotalCost:        numericToString(row.TotalCost),
		GenerationTimeMs: int(row.GenerationTimeMs.Int32),
		CreatedAt:        row.CreatedAt.Time,
	}, nil
}

// updateGenerationStep persists the current pipeline step to the database and
// sends an SSE notification. Errors are logged
// but never returned — progress tracking must never block the pipeline.
func (s *CVGenerationService) updateGenerationStep(ctx context.Context, userID uuid.UUID, jobID uuid.UUID, step sse.Step) {
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	_ = s.queries.UpdateJobApplicationGenerationStep(ctx, repository.UpdateJobApplicationGenerationStepParams{
		ID:             pgJobID,
		UserID:         pgUserID,
		GenerationStep: string(step),
	})

	if err := s.notifier.Notify(userID, jobID, step); err != nil {
		slog.Warn("failed to send SSE progress notification",
			slog.String("step", string(step)),
			slog.String("error", err.Error()),
		)
	}
}

// clearGenerationStep resets the generation_step column after completion or failure.
func (s *CVGenerationService) clearGenerationStep(ctx context.Context, userID uuid.UUID, jobID uuid.UUID) {
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	_ = s.queries.UpdateJobApplicationGenerationStep(ctx, repository.UpdateJobApplicationGenerationStepParams{
		ID:             pgJobID,
		UserID:         pgUserID,
		GenerationStep: "",
	})
}

// --- Pipeline internals ---

// pipelineResult aggregates the results from all pipeline steps.
type pipelineResult struct {
	CVContent         interface{} // structured CV JSON
	ModelUsed         string
	TotalInputTokens  int
	TotalOutputTokens int
	TotalCost         string
}

// runPipeline executes the AI pipeline steps sequentially.
func (s *CVGenerationService) runPipeline(ctx context.Context, userID uuid.UUID, jobID uuid.UUID, client ai.Client, platformModel string, maxTokens int, job repository.JobApplication, maxAccomplishments int, maxExperienceDetails int) (*pipelineResult, error) {
	var totalInput, totalOutput int
	var modelUsed string

	jobDescription := job.JobDescription.String
	companyName := job.CompanyName.String

	// Step 1: Parse job description.
	s.updateGenerationStep(ctx, userID, jobID, sse.StepParsingJob)
	parseTemplate, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepParseJob)
	if err != nil {
		return nil, fmt.Errorf("resolving parse_job template: %w", err)
	}

	parsePrompt := fillTemplate(parseTemplate.PromptBody, map[string]string{
		"job_description_raw": jobDescription,
	})

	parseModel := parseTemplate.ModelHint
	if parseModel == "" {
		parseModel = platformModel
	}

	parseResp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     parseModel,
		MaxTokens: applyMaxTokens(2000, maxTokens),
		Messages: []ai.Message{
			{Role: "system", Content: "You are an expert job description parser. Extract structured information from job descriptions. Always respond with valid JSON."},
			{Role: "user", Content: parsePrompt},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("parse_job step failed: %w", err)
	}
	totalInput += parseResp.InputTokens
	totalOutput += parseResp.OutputTokens
	modelUsed = parseResp.Model

	parsedJob := parseResp.Content

	slog.Debug("parse_job completed",
		slog.Int("input_tokens", parseResp.InputTokens),
		slog.Int("output_tokens", parseResp.OutputTokens),
	)

	// Backfill job_title, company_name, and location from the parsed result
	// when the user left them blank at creation time. Uses COALESCE in the
	// query so user-provided values are never overwritten.
	s.backfillJobMetadata(ctx, userID, jobID, parsedJob)

	// Step 2: Research company (light — from job description only).
	s.updateGenerationStep(ctx, userID, jobID, sse.StepResearchingCompany)
	researchTemplate, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepResearchCompany)
	if err != nil {
		return nil, fmt.Errorf("resolving research_company template: %w", err)
	}

	researchPrompt := fillTemplate(researchTemplate.PromptBody, map[string]string{
		"company_name":    companyName,
		"job_description": jobDescription,
	})

	researchModel := researchTemplate.ModelHint
	if researchModel == "" {
		researchModel = platformModel
	}

	researchResp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     researchModel,
		MaxTokens: applyMaxTokens(1000, maxTokens),
		Messages: []ai.Message{
			{Role: "system", Content: "You are a company research assistant. Extract company information from job descriptions. Always respond with valid JSON."},
			{Role: "user", Content: researchPrompt},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("research_company step failed: %w", err)
	}
	totalInput += researchResp.InputTokens
	totalOutput += researchResp.OutputTokens

	companyResearch := researchResp.Content

	slog.Debug("research_company completed",
		slog.Int("input_tokens", researchResp.InputTokens),
		slog.Int("output_tokens", researchResp.OutputTokens),
	)

	// Load user data from the database.
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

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

	customSections, err := s.customSectionService.ListVisibleSectionsWithEntries(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("loading custom sections: %w", err)
	}

	// Drop everything the user has hidden from generated CVs before any AI
	// step sees it: hidden items must never be offered for selection, and
	// must never reach the assembled CV through a fallback path.
	accomplishments = visibleAccomplishments(accomplishments)
	workExperiences = visibleWorkExperiences(workExperiences)
	experienceDetails = visibleExperienceDetails(experienceDetails, workExperiences)
	educationRows = visibleEducation(educationRows)
	// Hidden custom sections and hidden custom section entries are already
	// left out by ListVisibleSectionsWithEntries.

	detailsByExpID := groupDetailsByExperienceID(experienceDetails)

	// Step 3: Select top N accomplishments.
	s.updateGenerationStep(ctx, userID, jobID, sse.StepSelectingAccomplishments)

	accomplishmentsJSON, _ := json.Marshal(accomplishmentsToSimple(accomplishments))

	selectTemplate, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepSelectAccomplishments)
	if err != nil {
		return nil, fmt.Errorf("resolving select_accomplishments template: %w", err)
	}

	selectPrompt := fillTemplate(selectTemplate.PromptBody, map[string]string{
		"job_requirements":      parsedJob,
		"company_research_json": companyResearch,
		"accomplishments_json":  string(accomplishmentsJSON),
		"max_accomplishments":   fmt.Sprintf("%d", maxAccomplishments),
	})

	selectModel := selectTemplate.ModelHint
	if selectModel == "" {
		selectModel = platformModel
	}

	selectResp, err := client.Complete(ctx, ai.CompletionRequest{
		Model:     selectModel,
		MaxTokens: applyMaxTokens(1000, maxTokens),
		Messages: []ai.Message{
			{Role: "system", Content: "You are an expert CV consultant. Select the most relevant accomplishments for the target job. Respond with valid JSON only."},
			{Role: "user", Content: selectPrompt},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("select_accomplishments step failed: %w", err)
	}
	totalInput += selectResp.InputTokens
	totalOutput += selectResp.OutputTokens

	selectedAccomplishmentIDs := parseSelectedAccomplishmentIDs(selectResp.Content)

	slog.Debug("select_accomplishments completed",
		slog.Int("input_tokens", selectResp.InputTokens),
		slog.Int("output_tokens", selectResp.OutputTokens),
		slog.Int("selected_count", len(selectedAccomplishmentIDs)),
	)

	// Step 3.5: Select experience details — one AI call per work experience.
	s.updateGenerationStep(ctx, userID, jobID, sse.StepSelectingDetails)

	selectedDetailsByExpID, detailTokensIn, detailTokensOut, err := s.selectExperienceDetails(
		ctx, userID, client, platformModel, maxTokens, parsedJob, companyResearch, workExperiences, detailsByExpID, maxExperienceDetails,
	)
	if err != nil {
		return nil, fmt.Errorf("select_experience_details step failed: %w", err)
	}
	totalInput += detailTokensIn
	totalOutput += detailTokensOut

	// Step 4: Assemble the CV — no AI call.
	s.updateGenerationStep(ctx, userID, jobID, sse.StepAssemblingCV)

	profileRow, profileErr := s.queries.GetProfileByUserID(ctx, pgUserID)
	if profileErr != nil && profileErr != pgx.ErrNoRows {
		return nil, fmt.Errorf("loading user profile: %w", profileErr)
	}
	hasProfile := profileErr == nil

	cvContent := assembleCVContent(
		profileRow, hasProfile, s.encryptor, userID,
		accomplishments, selectedAccomplishmentIDs,
		workExperiences, detailsByExpID, selectedDetailsByExpID,
		skills, educationRows, customSections,
		maxAccomplishments,
	)

	totalCost := estimateCost(totalInput, totalOutput)

	return &pipelineResult{
		CVContent:         cvContent,
		ModelUsed:         modelUsed,
		TotalInputTokens:  totalInput,
		TotalOutputTokens: totalOutput,
		TotalCost:         totalCost,
	}, nil
}

// resolveAIClient resolves the AI client for the user.
func (s *CVGenerationService) resolveAIClient(ctx context.Context, userID uuid.UUID) (ai.Client, string, int, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetAIProviderSettings(ctx, pgUserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, "", 0, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return nil, "", 0, fmt.Errorf("getting AI provider settings: %w", err)
	}

	provider := ai.Provider(row.AiProvider)

	if provider == ai.ProviderPlatform {
		res, err := resolvePlatformAIClient(ctx, s.queries, s.encryptor)
		if err != nil {
			return nil, "", 0, err
		}
		return res.Client, res.DefaultModel, res.MaxTokens, nil
	}

	if len(row.AiApiKey) == 0 {
		return nil, "", 0, fmt.Errorf("%w: no API key configured — set one in Settings > AI Provider before generating CVs", domain.ErrValidation)
	}

	apiKey, err := s.encryptor.Decrypt(row.AiApiKey, userID)
	if err != nil {
		return nil, "", 0, fmt.Errorf("%w: failed to decrypt API key", domain.ErrInternal)
	}

	endpointURL := ""
	if row.AiEndpointUrl.Valid {
		endpointURL = row.AiEndpointUrl.String
	}

	client, err := ai.NewClientWithEndpoint(provider, apiKey, endpointURL)
	return client, row.AiModel, int(row.AiMaxTokens), err
}

// sendGenerationCompleteEmail looks up the user's email and sends a CV-ready notification.
func (s *CVGenerationService) sendGenerationCompleteEmail(ctx context.Context, userID uuid.UUID, cvID uuid.UUID, jobTitle string, companyName string) {
	// Check user's notification preferences before sending.
	if !s.notificationService.IsEmailEnabled(ctx, userID, "generation_complete") {
		return
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	user, err := s.queries.GetUserByID(ctx, pgUserID)
	if err != nil {
		slog.Error("failed to look up user for generation email",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
		return
	}

	cvURL := fmt.Sprintf("%s/applications?cv=%s", s.frontendURL, cvID.String())

	msg, err := email.BuildGenerationCompleteEmail(user.Email, email.GenerationCompleteData{
		JobTitle:    jobTitle,
		CompanyName: companyName,
		CVURL:       cvURL,
	})
	if err != nil {
		slog.Error("failed to build generation complete email",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
		return
	}

	if err := s.emailSender.Send(ctx, msg); err != nil {
		slog.Error("failed to send generation complete email",
			slog.String("user_id", userID.String()),
			slog.String("error", err.Error()),
		)
	}
}

// --- Helpers ---

// fillTemplate replaces {{variable}} placeholders in a template body.
func fillTemplate(body string, vars map[string]string) string {
	result := body
	for key, value := range vars {
		result = strings.ReplaceAll(result, "{{"+key+"}}", value)
	}
	return result
}

// loadGlobalBannedWords fetches the global banned words from platform_ai_settings
// and returns the raw comma-separated list. The prompt templates are responsible
// for wrapping this in appropriate XML tags (<banned_vocabulary>).
// Returns an empty string if the banned words cannot be loaded or are empty.
func loadGlobalBannedWords(ctx context.Context, queries *repository.Queries) string {
	words, err := queries.GetGlobalBannedWords(ctx)
	if err != nil || words == "" {
		return ""
	}
	return words
}

// extractJSON tries to extract a JSON object from text that might be wrapped in markdown code blocks.
func extractJSON(text string) string {
	// Try to find ```json ... ``` block.
	if idx := strings.Index(text, "```json"); idx >= 0 {
		start := idx + 7
		if end := strings.Index(text[start:], "```"); end >= 0 {
			return strings.TrimSpace(text[start : start+end])
		}
	}
	// Try to find ``` ... ``` block.
	if idx := strings.Index(text, "```"); idx >= 0 {
		start := idx + 3
		// Skip optional language identifier on the same line.
		if nlIdx := strings.Index(text[start:], "\n"); nlIdx >= 0 {
			start = start + nlIdx + 1
		}
		if end := strings.Index(text[start:], "```"); end >= 0 {
			return strings.TrimSpace(text[start : start+end])
		}
	}
	// Try to find a JSON object using balanced brace matching.
	if extracted := extractBalancedJSON(text, '{', '}'); extracted != "" {
		return extracted
	}
	// Fallback: try to find a JSON array using balanced bracket matching.
	if extracted := extractBalancedJSON(text, '[', ']'); extracted != "" {
		return extracted
	}
	return text
}

// extractBalancedJSON finds the first balanced JSON structure delimited by open/close chars.
// Unlike naive first-open/last-close matching, this correctly handles cases where the AI
// wraps JSON output with conversational text containing stray braces.
func extractBalancedJSON(text string, open, close byte) string {
	start := strings.IndexByte(text, open)
	if start < 0 {
		return ""
	}
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(text); i++ {
		ch := text[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' && inString {
			escaped = true
			continue
		}
		if ch == '"' {
			inString = !inString
			continue
		}
		if inString {
			continue
		}
		if ch == open {
			depth++
		} else if ch == close {
			depth--
			if depth == 0 {
				return text[start : i+1]
			}
		}
	}
	return ""
}

// estimateCost estimates the AI cost based on token counts.
// Uses rough Claude pricing: input $3/M tokens, output $15/M tokens for Sonnet; $0.80/$4 for Haiku.
// This is a rough estimate since we don't track per-step model usage precisely.
// This is a shared utility used for cost tracking in generated_cvs — not credit-specific.
func estimateCost(inputTokens, outputTokens int) string {
	// Use blended rate: ~$2/M input, ~$10/M output (mix of Haiku and Sonnet)
	inputCost := float64(inputTokens) * 2.0 / 1_000_000
	outputCost := float64(outputTokens) * 10.0 / 1_000_000
	total := inputCost + outputCost
	return fmt.Sprintf("%.6f", total)
}

// stringToNumeric converts a decimal string to pgtype.Numeric.
// This is a shared utility used by cost tracking — not credit-specific.
func stringToNumeric(s string) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(s)
	return n
}

// accomplishmentSimple is a simplified accomplishment for AI context.
type accomplishmentSimple struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Impact      string   `json:"impact,omitempty"`
	Category    string   `json:"category,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

func accomplishmentsToSimple(rows []repository.Accomplishment) []accomplishmentSimple {
	items := make([]accomplishmentSimple, 0, len(rows))
	for _, row := range rows {
		item := accomplishmentSimple{
			ID:          uuidFromPgtype(row.ID).String(),
			Description: row.Description,
			Tags:        row.Tags,
		}
		if row.Impact.Valid {
			item.Impact = row.Impact.String
		}
		if row.Category.Valid {
			item.Category = row.Category.String
		}
		items = append(items, item)
	}
	return items
}

// visibleAccomplishments returns the accomplishments the user has not hidden
// from generated CVs, preserving order.
func visibleAccomplishments(rows []repository.Accomplishment) []repository.Accomplishment {
	visible := make([]repository.Accomplishment, 0, len(rows))
	for _, row := range rows {
		if row.IsVisible {
			visible = append(visible, row)
		}
	}
	return visible
}

// visibleWorkExperiences returns the work experiences the user has not hidden
// from generated CVs, preserving order.
func visibleWorkExperiences(rows []repository.WorkExperience) []repository.WorkExperience {
	visible := make([]repository.WorkExperience, 0, len(rows))
	for _, row := range rows {
		if row.IsVisible {
			visible = append(visible, row)
		}
	}
	return visible
}

// visibleExperienceDetails returns the role highlights that may appear in a
// generated CV: the highlight itself must be visible and it must belong to
// one of the given (already filtered) work experiences. Order is preserved.
func visibleExperienceDetails(rows []repository.ExperienceDetail, experiences []repository.WorkExperience) []repository.ExperienceDetail {
	allowedExperience := make(map[[16]byte]bool, len(experiences))
	for _, experience := range experiences {
		allowedExperience[experience.ID.Bytes] = true
	}
	visible := make([]repository.ExperienceDetail, 0, len(rows))
	for _, row := range rows {
		if row.IsVisible && allowedExperience[row.ExperienceID.Bytes] {
			visible = append(visible, row)
		}
	}
	return visible
}

// visibleEducation returns the education and certification entries the user
// has not hidden from generated CVs, preserving order.
func visibleEducation(rows []repository.Education) []repository.Education {
	visible := make([]repository.Education, 0, len(rows))
	for _, row := range rows {
		if row.IsVisible {
			visible = append(visible, row)
		}
	}
	return visible
}

// experienceDetailSimple is a simplified experience detail for AI context.
type experienceDetailSimple struct {
	ID      string `json:"id"`
	Content string `json:"content"`
}

func groupDetailsByExperienceID(details []repository.ExperienceDetail) map[string][]experienceDetailSimple {
	grouped := make(map[string][]experienceDetailSimple)
	for _, d := range details {
		expID := uuidFromPgtype(d.ExperienceID).String()
		item := experienceDetailSimple{
			ID:      uuidFromPgtype(d.ID).String(),
			Content: d.Content,
		}
		grouped[expID] = append(grouped[expID], item)
	}
	return grouped
}

// parseSelectedAccomplishmentIDs extracts accomplishment UUIDs from the AI's
// JSON response. Expected format: {"selected_accomplishment_ids": ["uuid1", ...]}.
func parseSelectedAccomplishmentIDs(aiResponse string) []string {
	tryParse := func(raw string) []string {
		if strings.TrimSpace(raw) == "" {
			return nil
		}

		// Expected shape: {"selected_accomplishment_ids": ["uuid", ...]}
		var parsed struct {
			IDs               []string `json:"selected_accomplishment_ids"`
			AccomplishmentIDs []string `json:"accomplishment_ids"`
			IDsFallback       []string `json:"ids"`
		}
		if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
			ids := normalizeUUIDStrings(append(append(parsed.IDs, parsed.AccomplishmentIDs...), parsed.IDsFallback...))
			if len(ids) > 0 {
				return ids
			}
		}

		// Fallback shape: ["uuid", ...]
		var arr []string
		if err := json.Unmarshal([]byte(raw), &arr); err == nil {
			ids := normalizeUUIDStrings(arr)
			if len(ids) > 0 {
				return ids
			}
		}

		// Robust fallback for object arrays, e.g. {"selected_accomplishments":[{"id":"..."}]}
		var payload map[string]interface{}
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			return nil
		}

		collectIDs := func(v interface{}) []string {
			var out []string
			switch vv := v.(type) {
			case []interface{}:
				for _, item := range vv {
					switch x := item.(type) {
					case string:
						out = append(out, x)
					case map[string]interface{}:
						if id, ok := x["id"].(string); ok {
							out = append(out, id)
						}
						if id, ok := x["accomplishment_id"].(string); ok {
							out = append(out, id)
						}
					}
				}
			}
			return normalizeUUIDStrings(out)
		}

		for _, key := range []string{"selected_accomplishment_ids", "accomplishment_ids", "ids", "selected_accomplishments"} {
			if v, ok := payload[key]; ok {
				ids := collectIDs(v)
				if len(ids) > 0 {
					return ids
				}
			}
		}

		return nil
	}

	if ids := tryParse(aiResponse); len(ids) > 0 {
		return ids
	}
	if ids := tryParse(extractJSON(aiResponse)); len(ids) > 0 {
		return ids
	}

	slog.Warn("failed to parse selected accomplishment IDs from AI response")
	return nil
}

func normalizeUUIDStrings(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(ids))
	normalized := make([]string, 0, len(ids))
	for _, id := range ids {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" {
			continue
		}
		u, err := uuid.Parse(trimmed)
		if err != nil {
			continue
		}
		canon := u.String()
		if seen[canon] {
			continue
		}
		seen[canon] = true
		normalized = append(normalized, canon)
	}
	return normalized
}

// selectExperienceDetails runs one AI call per work experience to select the
// most relevant detail lines for the target job. Experiences with fewer detail
// lines than maxDetails skip the AI call — all lines are used.
// Returns a map of experience ID → selected detail line IDs, plus aggregate
// token counts.
func (s *CVGenerationService) selectExperienceDetails(
	ctx context.Context,
	userID uuid.UUID,
	client ai.Client,
	platformModel string,
	maxTokens int,
	parsedJobRequirements string,
	companyResearch string,
	workExperiences []repository.WorkExperience,
	detailsByExpID map[string][]experienceDetailSimple,
	maxDetails int,
) (map[string][]string, int, int, error) {
	selectedByExpID := make(map[string][]string)
	var totalInputTokens, totalOutputTokens int

	detailTemplate, err := ai.ResolveTemplate(ctx, s.queries, userID, ai.StepSelectExperienceDetails)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("resolving select_experience_details template: %w", err)
	}

	detailModel := detailTemplate.ModelHint
	if detailModel == "" {
		detailModel = platformModel
	}

	for _, experience := range workExperiences {
		experienceID := uuidFromPgtype(experience.ID).String()
		details, hasDetails := detailsByExpID[experienceID]
		if !hasDetails || len(details) == 0 {
			continue
		}

		// If the experience has few enough detail lines, use all of them.
		if len(details) <= maxDetails {
			allIDs := make([]string, 0, len(details))
			for _, detail := range details {
				allIDs = append(allIDs, detail.ID)
			}
			selectedByExpID[experienceID] = allIDs
			slog.Debug("experience has few details, using all",
				slog.String("company", experience.CompanyName),
				slog.String("title", experience.JobTitle),
				slog.Int("detail_count", len(details)),
			)
			continue
		}

		// Build the detail lines JSON for this experience.
		detailsJSON, _ := json.Marshal(details)

		prompt := fillTemplate(detailTemplate.PromptBody, map[string]string{
			"job_requirements":        parsedJobRequirements,
			"company_research_json":   companyResearch,
			"experience_title":        experience.JobTitle,
			"experience_company":      experience.CompanyName,
			"experience_details_json": string(detailsJSON),
			"max_details":             fmt.Sprintf("%d", maxDetails),
		})

		resp, err := client.Complete(ctx, ai.CompletionRequest{
			Model:     detailModel,
			MaxTokens: applyMaxTokens(1000, maxTokens),
			Messages: []ai.Message{
				{Role: "system", Content: "You are an expert CV consultant. Select the most relevant experience detail lines for the target job. Respond with valid JSON only."},
				{Role: "user", Content: prompt},
			},
		})
		if err != nil {
			slog.Warn("failed to select details for experience, using all",
				slog.String("company", experience.CompanyName),
				slog.String("title", experience.JobTitle),
				slog.String("error", err.Error()),
			)
			// Fallback: use all detail lines if the AI call fails.
			allIDs := make([]string, 0, len(details))
			for _, detail := range details {
				allIDs = append(allIDs, detail.ID)
			}
			selectedByExpID[experienceID] = allIDs
			continue
		}

		totalInputTokens += resp.InputTokens
		totalOutputTokens += resp.OutputTokens

		selectedIDs := parseSelectedDetailIDs(resp.Content)
		if len(selectedIDs) == 0 {
			// Fallback: if parsing failed, use all detail lines.
			slog.Warn("no detail IDs parsed from AI response, using all",
				slog.String("company", experience.CompanyName),
				slog.String("title", experience.JobTitle),
			)
			allIDs := make([]string, 0, len(details))
			for _, detail := range details {
				allIDs = append(allIDs, detail.ID)
			}
			selectedByExpID[experienceID] = allIDs
		} else {
			selectedByExpID[experienceID] = selectedIDs
		}

		slog.Debug("select_experience_details completed for experience",
			slog.String("company", experience.CompanyName),
			slog.String("title", experience.JobTitle),
			slog.Int("total_details", len(details)),
			slog.Int("selected_details", len(selectedByExpID[experienceID])),
			slog.Int("input_tokens", resp.InputTokens),
			slog.Int("output_tokens", resp.OutputTokens),
		)
	}

	return selectedByExpID, totalInputTokens, totalOutputTokens, nil
}

// parseSelectedDetailIDs extracts detail line UUIDs from the AI's JSON response.
// Expected format: {"selected_detail_ids": ["uuid1", ...]}.
func parseSelectedDetailIDs(aiResponse string) []string {
	var parsed struct {
		IDs []string `json:"selected_detail_ids"`
	}
	if err := json.Unmarshal([]byte(aiResponse), &parsed); err == nil && len(parsed.IDs) > 0 {
		return parsed.IDs
	}
	cleaned := extractJSON(aiResponse)
	if err := json.Unmarshal([]byte(cleaned), &parsed); err == nil && len(parsed.IDs) > 0 {
		return parsed.IDs
	}
	slog.Warn("failed to parse selected detail IDs from AI response")
	return nil
}

// assembleCVContent builds the final CV JSON map from database data and AI
// selection results. No AI call is made — the application assembles the CV
// directly from authoritative data.
func assembleCVContent(
	profileRow repository.GetProfileByUserIDRow,
	hasProfile bool,
	encryptor *crypto.Encryptor,
	userID uuid.UUID,
	accomplishments []repository.Accomplishment,
	selectedAccomplishmentIDs []string,
	workExperiences []repository.WorkExperience,
	detailsByExpID map[string][]experienceDetailSimple,
	selectedDetailsByExpID map[string][]string,
	skills []repository.Skill,
	educationRows []repository.Education,
	customSections []CustomSectionWithEntries,
	maxAccomplishments int,
) map[string]interface{} {
	cvMap := make(map[string]interface{})

	// Summary: use the user's professional_summary from their profile as-is.
	if hasProfile && profileRow.ProfessionalSummary.Valid {
		cvMap["summary"] = profileRow.ProfessionalSummary.String
	}

	// Accomplishments: look up selected accomplishment records from the full list.
	selectedIDSet := make(map[string]bool, len(selectedAccomplishmentIDs))
	for _, selectedID := range selectedAccomplishmentIDs {
		selectedIDSet[selectedID] = true
	}
	accomplishmentBullets := make([]interface{}, 0, len(selectedAccomplishmentIDs))
	for _, accomplishment := range accomplishments {
		accomplishmentID := uuidFromPgtype(accomplishment.ID).String()
		if !selectedIDSet[accomplishmentID] {
			continue
		}
		accomplishmentBullets = append(accomplishmentBullets, accomplishment.Description)
	}
	if len(accomplishmentBullets) == 0 && len(accomplishments) > 0 {
		fallbackCount := min(maxAccomplishments, len(accomplishments))
		for i := 0; i < fallbackCount; i++ {
			accomplishment := accomplishments[i]
			accomplishmentBullets = append(accomplishmentBullets, accomplishment.Description)
		}
		slog.Warn("no accomplishments selected by AI; using fallback accomplishments",
			slog.Int("fallback_count", fallbackCount),
			slog.Int("total_available", len(accomplishments)),
		)
	}
	cvMap["accomplishments"] = accomplishmentBullets

	// Experience: all work experiences, with selected detail lines as bullets.
	experienceEntries := make([]interface{}, 0, len(workExperiences))
	for _, experience := range workExperiences {
		experienceID := uuidFromPgtype(experience.ID).String()

		entry := map[string]interface{}{
			"company":    experience.CompanyName,
			"title":      experience.JobTitle,
			"start_date": experience.StartDate,
		}
		if experience.EndDate.Valid {
			entry["end_date"] = experience.EndDate.String
		} else {
			entry["end_date"] = "Present"
		}
		if experience.Location.Valid {
			entry["location"] = experience.Location.String
		}
		if experience.Description.Valid {
			entry["description"] = experience.Description.String
		}

		// Bullets: use selected detail lines for this experience.
		bullets := buildExperienceBullets(experienceID, detailsByExpID, selectedDetailsByExpID)
		entry["bullets"] = bullets

		experienceEntries = append(experienceEntries, entry)
	}
	cvMap["experience"] = experienceEntries

	// Skills: from the database, grouped by existing category.
	skillGroups := buildSkillGroups(skills)
	cvMap["skills"] = skillGroups

	// Education & Certifications: from the database — never AI-generated.
	// Split by is_certification flag so templates can render them separately.
	eduOnly, certOnly := splitEducationAndCertifications(educationRows)
	if len(eduOnly) > 0 {
		cvMap["education"] = eduOnly
	}
	if len(certOnly) > 0 {
		cvMap["certifications"] = certOnly
	}

	// Contact: from the user's encrypted profile — never AI-generated.
	if hasProfile {
		contact := buildContactInfo(profileRow, encryptor, userID)
		if len(contact) > 0 {
			cvMap["contact"] = contact
		}
	}

	// Custom sections: from the database — never AI-generated.
	if len(customSections) > 0 {
		csBlocks := make([]interface{}, 0, len(customSections))
		for _, cs := range customSections {
			entries := make([]interface{}, 0, len(cs.Entries))
			for _, e := range cs.Entries {
				entry := map[string]interface{}{
					"title":       e.Title,
					"subtitle":    e.Subtitle,
					"description": e.Description,
					"start_date":  e.StartDate,
					"end_date":    e.EndDate,
					"url":         e.URL,
				}
				entries = append(entries, entry)
			}
			csBlocks = append(csBlocks, map[string]interface{}{
				"title":   cs.Section.Title,
				"entries": entries,
			})
		}
		cvMap["custom_sections"] = csBlocks
	}

	return cvMap
}

// buildExperienceBullets returns the detail line texts for an experience,
// filtered to only the selected IDs. Uses polished_content if available.
func buildExperienceBullets(
	experienceID string,
	detailsByExpID map[string][]experienceDetailSimple,
	selectedDetailsByExpID map[string][]string,
) []interface{} {
	details, hasDetails := detailsByExpID[experienceID]
	if !hasDetails {
		return []interface{}{}
	}

	selectedIDs, hasSelection := selectedDetailsByExpID[experienceID]
	if !hasSelection || len(selectedIDs) == 0 {
		// No selection made — use all details as bullets.
		bullets := make([]interface{}, 0, len(details))
		for _, detail := range details {
			bullets = append(bullets, detail.Content)
		}
		return bullets
	}

	// Build a set of selected IDs for fast lookup.
	selectedSet := make(map[string]bool, len(selectedIDs))
	for _, selectedID := range selectedIDs {
		selectedSet[selectedID] = true
	}

	// Return details in their original sort order, filtered to selected.
	bullets := make([]interface{}, 0, len(selectedIDs))
	for _, detail := range details {
		if !selectedSet[detail.ID] {
			continue
		}
		bullets = append(bullets, detail.Content)
	}

	return bullets
}

// buildSkillGroups converts skill rows into the CV JSON skills format,
// grouping by existing category.
func buildSkillGroups(skills []repository.Skill) []interface{} {
	// Preserve insertion order of categories.
	var categoryOrder []string
	categoryItems := make(map[string][]string)

	for _, skill := range skills {
		category := skill.Category
		if _, exists := categoryItems[category]; !exists {
			categoryOrder = append(categoryOrder, category)
		}
		categoryItems[category] = append(categoryItems[category], skill.Name)
	}

	groups := make([]interface{}, 0, len(categoryOrder))
	for _, category := range categoryOrder {
		groups = append(groups, map[string]interface{}{
			"category": category,
			"items":    categoryItems[category],
		})
	}
	return groups
}

// buildContactInfo decrypts the user's profile fields and returns a contact map.
func buildContactInfo(profileRow repository.GetProfileByUserIDRow, encryptor *crypto.Encryptor, userID uuid.UUID) map[string]interface{} {
	contact := make(map[string]interface{})

	if len(profileRow.EncryptedName) > 0 {
		if name, decErr := encryptor.Decrypt(profileRow.EncryptedName, userID); decErr == nil {
			contact["name"] = name
		}
	}
	if profileRow.Email != "" {
		contact["email"] = profileRow.Email
	}
	if len(profileRow.EncryptedPhone) > 0 {
		if phone, decErr := encryptor.Decrypt(profileRow.EncryptedPhone, userID); decErr == nil {
			contact["phone"] = phone
		}
	}
	if len(profileRow.EncryptedAddress) > 0 {
		if addr, decErr := encryptor.Decrypt(profileRow.EncryptedAddress, userID); decErr == nil {
			contact["address"] = addr
		}
	}
	if profileRow.LinkedinUrl.Valid {
		contact["linkedin"] = profileRow.LinkedinUrl.String
	}
	if profileRow.GithubUrl.Valid {
		contact["github"] = profileRow.GithubUrl.String
	}
	if profileRow.PortfolioUrl.Valid {
		contact["portfolio"] = profileRow.PortfolioUrl.String
	}
	if profileRow.PhotoUrl.Valid && profileRow.PhotoUrl.String != "" {
		contact["photo_url"] = profileRow.PhotoUrl.String
	}

	return contact
}

// ensureAllExperiences guarantees that every work experience from the database
// appears in the AI-generated "experience" array. The AI sometimes omits older
// or less-relevant positions. For each missing experience we inject an entry
// with the authoritative metadata (company, title, dates, location, description)
// so it always shows on the final CV.
//
// A user may have held the same title at the same company in different time
// periods (e.g. "Senior DevOps" at "Autodata LTD" three separate times).
// Matching by company+title alone would incorrectly treat all three as present
// after finding just one. We therefore match on (company, title, start_date)
// which uniquely identifies each stint.
func ensureAllExperiences(cvMap map[string]interface{}, dbExperiences []repository.WorkExperience) {
	if len(dbExperiences) == 0 {
		return
	}

	// Extract the current AI-generated experience array.
	var aiExperiences []interface{}
	if exp, ok := cvMap["experience"].([]interface{}); ok {
		aiExperiences = exp
	} else if exp, ok := cvMap["work_experience"].([]interface{}); ok {
		aiExperiences = exp
	}

	// Build a set of (company, title, start_date) keys from the AI output.
	// All values are lowercased and trimmed for comparison.
	type experienceKey struct{ company, title, startDate string }

	// normalizeDate strips spaces, leading zeros in month, etc. to make
	// "03/2019", "3/2019", "03/2019 " all compare equal.
	normalizeDate := func(s string) string {
		s = strings.ToLower(strings.TrimSpace(s))
		// Remove common separators variations: "03/2019", "03-2019", "March 2019"
		// For reliable matching, just trim and lowercase is usually enough
		// since both DB and AI get the same source format.
		return s
	}

	extractKey := func(m map[string]interface{}) experienceKey {
		company := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", m["company"])))
		if company == "" || company == "<nil>" {
			company = strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", m["company_name"])))
		}
		title := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", m["title"])))
		if title == "" || title == "<nil>" {
			title = strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", m["job_title"])))
		}
		startDate := normalizeDate(fmt.Sprintf("%v", m["start_date"]))
		if startDate == "<nil>" {
			startDate = ""
		}
		return experienceKey{company, title, startDate}
	}

	// First pass: build a set of all (company, title, start_date) tuples the AI produced.
	aiPresent := make(map[experienceKey]bool)
	for _, entry := range aiExperiences {
		if m, ok := entry.(map[string]interface{}); ok {
			key := extractKey(m)
			aiPresent[key] = true
		}
	}

	// Second pass: for each DB experience, check if it's in the AI output.
	// Try exact match first (company+title+start_date). If start_date doesn't
	// match (AI may reformat the date), fall back to company+title and count
	// how many the DB expects vs how many the AI has.
	type companyTitle struct{ company, title string }
	aiCountByCT := make(map[companyTitle]int)
	for _, entry := range aiExperiences {
		if m, ok := entry.(map[string]interface{}); ok {
			key := extractKey(m)
			ct := companyTitle{key.company, key.title}
			aiCountByCT[ct]++
		}
	}
	dbCountByCT := make(map[companyTitle]int)
	for _, dbExp := range dbExperiences {
		ct := companyTitle{
			company: strings.ToLower(strings.TrimSpace(dbExp.CompanyName)),
			title:   strings.ToLower(strings.TrimSpace(dbExp.JobTitle)),
		}
		dbCountByCT[ct]++
	}

	// Track how many stubs we've injected per company+title so we don't
	// over-inject.
	injectedByCT := make(map[companyTitle]int)

	for _, dbExp := range dbExperiences {
		exactKey := experienceKey{
			company:   strings.ToLower(strings.TrimSpace(dbExp.CompanyName)),
			title:     strings.ToLower(strings.TrimSpace(dbExp.JobTitle)),
			startDate: normalizeDate(dbExp.StartDate),
		}

		// Exact match — this specific stint is present.
		if aiPresent[exactKey] {
			continue
		}

		// Fallback: check if the AI has enough entries for this company+title
		// pair (covers date reformatting by the AI).
		ct := companyTitle{exactKey.company, exactKey.title}
		aiCount := aiCountByCT[ct] + injectedByCT[ct]
		dbCount := dbCountByCT[ct]
		if aiCount >= dbCount {
			// AI has at least as many entries for this company+title as the DB,
			// so likely it just reformatted the date. Don't inject a duplicate.
			continue
		}

		// Build a stub experience entry from the database.
		stub := map[string]interface{}{
			"company":    dbExp.CompanyName,
			"title":      dbExp.JobTitle,
			"start_date": dbExp.StartDate,
			"bullets":    []interface{}{},
		}
		if dbExp.EndDate.Valid {
			stub["end_date"] = dbExp.EndDate.String
		} else {
			stub["end_date"] = "Present"
		}
		if dbExp.Location.Valid {
			stub["location"] = dbExp.Location.String
		}
		if dbExp.Description.Valid {
			stub["description"] = dbExp.Description.String
		}

		aiExperiences = append(aiExperiences, stub)
		injectedByCT[ct]++

		slog.Warn("injected missing work experience into CV",
			slog.String("company", dbExp.CompanyName),
			slog.String("title", dbExp.JobTitle),
			slog.String("start_date", dbExp.StartDate),
		)
	}

	cvMap["experience"] = aiExperiences
}

// educationSimple is a simplified education entry for AI context.
type educationSimple struct {
	Institution     string `json:"institution"`
	Degree          string `json:"degree,omitempty"`
	FieldOfStudy    string `json:"field_of_study,omitempty"`
	StartDate       string `json:"start_date,omitempty"`
	EndDate         string `json:"end_date,omitempty"`
	GPA             string `json:"gpa,omitempty"`
	Description     string `json:"description,omitempty"`
	IsCertification bool   `json:"is_certification,omitempty"`
}

func educationToSimple(rows []repository.Education) []educationSimple {
	items := make([]educationSimple, 0, len(rows))
	for _, row := range rows {
		item := educationSimple{
			Institution:     row.Institution,
			IsCertification: row.IsCertification,
		}
		if row.Degree.Valid {
			item.Degree = row.Degree.String
		}
		if row.FieldOfStudy.Valid {
			item.FieldOfStudy = row.FieldOfStudy.String
		}
		if row.StartDate.Valid {
			item.StartDate = row.StartDate.String
		}
		if row.EndDate.Valid {
			item.EndDate = row.EndDate.String
		}
		if row.Gpa.Valid {
			item.GPA = row.Gpa.String
		}
		if row.Description.Valid {
			item.Description = row.Description.String
		}
		items = append(items, item)
	}
	return items
}

// certificationSimple is the JSON shape for certifications in cv_content.
// Fields are named to match what normalizeCVContent() expects.
type certificationSimple struct {
	Name        string `json:"name"`
	IssuingBody string `json:"issuing_body,omitempty"`
	Date        string `json:"date,omitempty"`
	GPA         string `json:"gpa,omitempty"`
}

// splitEducationAndCertifications separates education rows into degree entries
// and certification entries based on the is_certification flag. Certifications
// are output with {name, issuing_body, date} shape matching the template data model.
func splitEducationAndCertifications(rows []repository.Education) ([]educationSimple, []certificationSimple) {
	var edu []educationSimple
	var certs []certificationSimple

	for _, row := range rows {
		if row.IsCertification {
			cert := certificationSimple{
				IssuingBody: row.Institution,
			}
			if row.Degree.Valid {
				cert.Name = row.Degree.String
			}
			if row.Gpa.Valid {
				cert.GPA = row.Gpa.String
			}
			// Use start_date as the date for certifications (when obtained).
			if row.StartDate.Valid {
				cert.Date = row.StartDate.String
			} else if row.EndDate.Valid {
				cert.Date = row.EndDate.String
			}
			if cert.Name != "" {
				certs = append(certs, cert)
			}
		} else {
			item := educationSimple{
				Institution: row.Institution,
			}
			if row.Degree.Valid {
				item.Degree = row.Degree.String
			}
			if row.FieldOfStudy.Valid {
				item.FieldOfStudy = row.FieldOfStudy.String
			}
			if row.StartDate.Valid {
				item.StartDate = row.StartDate.String
			}
			if row.EndDate.Valid {
				item.EndDate = row.EndDate.String
			}
			if row.Gpa.Valid {
				item.GPA = row.Gpa.String
			}
			if row.Description.Valid {
				item.Description = row.Description.String
			}
			edu = append(edu, item)
		}
	}
	return edu, certs
}

// buildProfileJSON constructs a JSON string with basic user profile info.
func buildProfileJSON(profile repository.GetProfileByUserIDRow, enc *crypto.Encryptor, userID uuid.UUID) string {
	info := map[string]string{
		"email": profile.Email,
	}

	// Decrypt PII fields if available.
	if len(profile.EncryptedName) > 0 {
		if name, err := enc.Decrypt(profile.EncryptedName, userID); err == nil {
			info["name"] = name
		}
	}
	if len(profile.EncryptedPhone) > 0 {
		if phone, err := enc.Decrypt(profile.EncryptedPhone, userID); err == nil {
			info["phone"] = phone
		}
	}
	if len(profile.EncryptedAddress) > 0 {
		if address, err := enc.Decrypt(profile.EncryptedAddress, userID); err == nil {
			info["address"] = address
		}
	}
	if profile.ProfessionalSummary.Valid {
		info["professional_summary"] = profile.ProfessionalSummary.String
	}
	if profile.LinkedinUrl.Valid {
		info["linkedin_url"] = profile.LinkedinUrl.String
	}
	if profile.GithubUrl.Valid {
		info["github_url"] = profile.GithubUrl.String
	}
	if profile.PortfolioUrl.Valid {
		info["portfolio_url"] = profile.PortfolioUrl.String
	}

	b, _ := json.Marshal(info)
	return string(b)
}

// backfillJobMetadata extracts job_title, company_name, and location from the
// parsed job description JSON and writes them back to the job application row
// when the user originally left those fields blank.
func (s *CVGenerationService) backfillJobMetadata(ctx context.Context, userID uuid.UUID, jobID uuid.UUID, parsedJobJSON string) {
	var parsed struct {
		JobTitle    string `json:"job_title"`
		CompanyName string `json:"company_name"`
		Location    string `json:"location"`
	}
	if err := json.Unmarshal([]byte(parsedJobJSON), &parsed); err != nil {
		slog.Warn("backfillJobMetadata: failed to parse AI response",
			slog.String("error", err.Error()),
		)
		return
	}

	// Nothing useful to backfill.
	if parsed.JobTitle == "" && parsed.CompanyName == "" && parsed.Location == "" {
		return
	}

	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}
	pgJobID := pgtype.UUID{Bytes: jobID, Valid: true}

	if err := s.queries.BackfillJobApplicationMetadata(ctx, repository.BackfillJobApplicationMetadataParams{
		ID:          pgJobID,
		UserID:      pgUserID,
		JobTitle:    pgtype.Text{String: parsed.JobTitle, Valid: parsed.JobTitle != ""},
		CompanyName: pgtype.Text{String: parsed.CompanyName, Valid: parsed.CompanyName != ""},
		Location:    pgtype.Text{String: parsed.Location, Valid: parsed.Location != ""},
	}); err != nil {
		slog.Warn("backfillJobMetadata: failed to update job application",
			slog.String("error", err.Error()),
		)
	}
}
