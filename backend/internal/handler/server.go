// Copyright 2026 FlairCV Contributors
// SPDX-License-Identifier: AGPL-3.0-or-later

package handler

import (
	"github.com/flaircv/flaircv/backend/internal/api"
	"github.com/labstack/echo/v4"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// ServerHandler implements api.ServerInterface by composing individual feature handlers.
// This is the single type registered with the generated route registration function.
type ServerHandler struct {
	health            *HealthHandler
	auth              *AuthHandler
	authConfig        *AuthConfigHandler
	registrar         Registrar
	oauthFlow         OAuthFlow
	passwordResetter  PasswordResetter
	emailVerification EmailVerifier
	loginVerifier     LoginVerifier
	profile           *ProfileHandler
	experience        *ExperienceHandler
	accomplishment    *AccomplishmentHandler
	skill             *SkillHandler
	education         *EducationHandler
	dashboard         *DashboardHandler
	aiProvider        *AIProviderHandler
	promptTemplate    *PromptTemplateHandler
	jobApplication    *JobApplicationHandler
	cvGeneration      *CVGenerationHandler
	credit            *CreditHandler
	cvTemplate        *CVTemplateHandler
	cvImport          *CVImportHandler
	billing           *BillingHandler
	storage           *StorageHandler
	account           *AccountHandler
	coverLetter       *CoverLetterHandler
	suggestions       *SuggestionsHandler
	experienceDetail  *ExperienceDetailHandler
	customSection     *CustomSectionHandler
	notification      *NotificationHandler
	cvPreferences     *CVPreferencesHandler
	vault             *VaultHandler
	feedback          FeedbackSubmitter
	experienceLinks   ExperienceLinkAPI
}

// Ensure ServerHandler implements the generated interface at compile time.
var _ api.ServerInterface = (*ServerHandler)(nil)

// NewServerHandler creates a composite handler from individual feature handlers.
func NewServerHandler(
	health *HealthHandler,
	auth *AuthHandler,
	authConfig *AuthConfigHandler,
	registrar Registrar,
	oauthFlow OAuthFlow,
	passwordResetter PasswordResetter,
	emailVerification EmailVerifier,
	loginVerifier LoginVerifier,
	profile *ProfileHandler,
	experience *ExperienceHandler,
	accomplishment *AccomplishmentHandler,
	skill *SkillHandler,
	education *EducationHandler,
	dashboard *DashboardHandler,
	aiProvider *AIProviderHandler,
	promptTemplate *PromptTemplateHandler,
	jobApplication *JobApplicationHandler,
	cvGeneration *CVGenerationHandler,
	credit *CreditHandler,
	cvTemplate *CVTemplateHandler,
	cvImport *CVImportHandler,
	billing *BillingHandler,
	storageHandler *StorageHandler,
	account *AccountHandler,
	coverLetter *CoverLetterHandler,
	suggestions *SuggestionsHandler,
	experienceDetail *ExperienceDetailHandler,
	customSection *CustomSectionHandler,
	notification *NotificationHandler,
	cvPreferences *CVPreferencesHandler,
	vault *VaultHandler,
	feedback FeedbackSubmitter,
	experienceLinks ExperienceLinkAPI,
) *ServerHandler {
	return &ServerHandler{
		health:            health,
		auth:              auth,
		authConfig:        authConfig,
		registrar:         registrar,
		oauthFlow:         oauthFlow,
		passwordResetter:  passwordResetter,
		emailVerification: emailVerification,
		loginVerifier:     loginVerifier,
		profile:           profile,
		experience:        experience,
		accomplishment:    accomplishment,
		skill:             skill,
		education:         education,
		dashboard:         dashboard,
		aiProvider:        aiProvider,
		promptTemplate:    promptTemplate,
		jobApplication:    jobApplication,
		cvGeneration:      cvGeneration,
		credit:            credit,
		cvTemplate:        cvTemplate,
		cvImport:          cvImport,
		billing:           billing,
		storage:           storageHandler,
		account:           account,
		coverLetter:       coverLetter,
		suggestions:       suggestions,
		experienceDetail:  experienceDetail,
		customSection:     customSection,
		notification:      notification,
		cvPreferences:     cvPreferences,
		vault:             vault,
		feedback:          feedback,
		experienceLinks:   experienceLinks,
	}
}

// --- Health endpoints ---

func (s *ServerHandler) GetHealthz(ctx echo.Context) error {
	return s.health.Healthz(ctx)
}

func (s *ServerHandler) GetReadyz(ctx echo.Context) error {
	return s.health.Readyz(ctx)
}

// --- Auth config endpoint ---

func (s *ServerHandler) GetAuthConfig(ctx echo.Context) error {
	return s.authConfig.GetAuthConfig(ctx)
}

// --- Auth endpoints ---

func (s *ServerHandler) Register(ctx echo.Context) error {
	return s.registrar.Register(ctx)
}

func (s *ServerHandler) Login(ctx echo.Context) error {
	return s.auth.Login(ctx)
}

func (s *ServerHandler) RefreshToken(ctx echo.Context) error {
	return s.auth.RefreshToken(ctx)
}

func (s *ServerHandler) Logout(ctx echo.Context) error {
	return s.auth.Logout(ctx)
}

// --- Password reset endpoints ---

func (s *ServerHandler) ForgotPassword(ctx echo.Context) error {
	return s.passwordResetter.ForgotPassword(ctx)
}

func (s *ServerHandler) ResetPassword(ctx echo.Context) error {
	return s.passwordResetter.ResetPassword(ctx)
}

// --- Email verification endpoints ---

func (s *ServerHandler) VerifyEmail(ctx echo.Context) error {
	return s.emailVerification.VerifyEmail(ctx)
}

func (s *ServerHandler) ResendVerification(ctx echo.Context) error {
	return s.emailVerification.ResendVerification(ctx)
}

// --- Login confirmation code endpoints ---

func (s *ServerHandler) VerifyLoginCode(ctx echo.Context) error {
	return s.loginVerifier.VerifyLoginCode(ctx)
}

func (s *ServerHandler) ResendLoginCode(ctx echo.Context) error {
	return s.loginVerifier.ResendLoginCode(ctx)
}

// --- Profile endpoints ---

func (s *ServerHandler) GetProfile(ctx echo.Context) error {
	return s.profile.GetProfile(ctx)
}

func (s *ServerHandler) UpdateProfile(ctx echo.Context) error {
	return s.profile.UpdateProfile(ctx)
}

func (s *ServerHandler) PolishProfileSummary(ctx echo.Context) error {
	return s.profile.PolishProfileSummary(ctx)
}

// --- OAuth endpoints ---

func (s *ServerHandler) OauthRedirect(ctx echo.Context, provider api.OauthRedirectParamsProvider) error {
	return s.oauthFlow.OauthRedirect(ctx, provider)
}

func (s *ServerHandler) OauthCallback(ctx echo.Context, provider api.OauthCallbackParamsProvider, params api.OauthCallbackParams) error {
	return s.oauthFlow.OauthCallback(ctx, provider, params)
}

// --- Experience endpoints ---

func (s *ServerHandler) ListExperiences(ctx echo.Context) error {
	return s.experience.ListExperiences(ctx)
}

func (s *ServerHandler) CreateExperience(ctx echo.Context) error {
	return s.experience.CreateExperience(ctx)
}

func (s *ServerHandler) GetExperience(ctx echo.Context, id openapi_types.UUID) error {
	return s.experience.GetExperience(ctx, id)
}

func (s *ServerHandler) UpdateExperience(ctx echo.Context, id openapi_types.UUID) error {
	return s.experience.UpdateExperience(ctx, id)
}

func (s *ServerHandler) DeleteExperience(ctx echo.Context, id openapi_types.UUID) error {
	return s.experience.DeleteExperience(ctx, id)
}

func (s *ServerHandler) BulkDeleteExperiences(ctx echo.Context) error {
	return s.experience.BulkDeleteExperiences(ctx)
}

func (s *ServerHandler) ReorderExperiences(ctx echo.Context) error {
	return s.experience.ReorderExperiences(ctx)
}

func (s *ServerHandler) PolishExperience(ctx echo.Context, id openapi_types.UUID) error {
	return s.experience.PolishExperience(ctx, id)
}

// --- Experience Detail endpoints ---

func (s *ServerHandler) ListExperienceDetails(ctx echo.Context, id openapi_types.UUID) error {
	return s.experienceDetail.ListExperienceDetails(ctx, id)
}

func (s *ServerHandler) CreateExperienceDetail(ctx echo.Context, id openapi_types.UUID) error {
	return s.experienceDetail.CreateExperienceDetail(ctx, id)
}

func (s *ServerHandler) BulkCreateExperienceDetails(ctx echo.Context, id openapi_types.UUID) error {
	return s.experienceDetail.BulkCreateExperienceDetails(ctx, id)
}

func (s *ServerHandler) ReorderExperienceDetails(ctx echo.Context, id openapi_types.UUID) error {
	return s.experienceDetail.ReorderExperienceDetails(ctx, id)
}

func (s *ServerHandler) SuggestExperienceDetails(ctx echo.Context, id openapi_types.UUID) error {
	return s.experienceDetail.SuggestExperienceDetails(ctx, id)
}

func (s *ServerHandler) PolishExperienceDetail(ctx echo.Context, id openapi_types.UUID, detailId openapi_types.UUID) error {
	return s.experienceDetail.PolishExperienceDetail(ctx, id, detailId)
}

func (s *ServerHandler) UpdateExperienceDetail(ctx echo.Context, id openapi_types.UUID, detailId openapi_types.UUID) error {
	return s.experienceDetail.UpdateExperienceDetail(ctx, id, detailId)
}

func (s *ServerHandler) DeleteExperienceDetail(ctx echo.Context, id openapi_types.UUID, detailId openapi_types.UUID) error {
	return s.experienceDetail.DeleteExperienceDetail(ctx, id, detailId)
}

// --- Accomplishment endpoints ---

func (s *ServerHandler) ListAccomplishments(ctx echo.Context, params api.ListAccomplishmentsParams) error {
	return s.accomplishment.ListAccomplishments(ctx, params)
}

func (s *ServerHandler) CreateAccomplishment(ctx echo.Context) error {
	return s.accomplishment.CreateAccomplishment(ctx)
}

func (s *ServerHandler) GetAccomplishment(ctx echo.Context, id openapi_types.UUID) error {
	return s.accomplishment.GetAccomplishment(ctx, id)
}

func (s *ServerHandler) UpdateAccomplishment(ctx echo.Context, id openapi_types.UUID) error {
	return s.accomplishment.UpdateAccomplishment(ctx, id)
}

func (s *ServerHandler) DeleteAccomplishment(ctx echo.Context, id openapi_types.UUID) error {
	return s.accomplishment.DeleteAccomplishment(ctx, id)
}

func (s *ServerHandler) BulkDeleteAccomplishments(ctx echo.Context) error {
	return s.accomplishment.BulkDeleteAccomplishments(ctx)
}

func (s *ServerHandler) PolishAccomplishment(ctx echo.Context, id openapi_types.UUID) error {
	return s.accomplishment.PolishAccomplishment(ctx, id)
}

// --- Skill endpoints ---

func (s *ServerHandler) ListSkills(ctx echo.Context, params api.ListSkillsParams) error {
	return s.skill.ListSkills(ctx, params)
}

func (s *ServerHandler) CreateSkill(ctx echo.Context) error {
	return s.skill.CreateSkill(ctx)
}

func (s *ServerHandler) GetSkill(ctx echo.Context, id openapi_types.UUID) error {
	return s.skill.GetSkill(ctx, id)
}

func (s *ServerHandler) UpdateSkill(ctx echo.Context, id openapi_types.UUID) error {
	return s.skill.UpdateSkill(ctx, id)
}

func (s *ServerHandler) DeleteSkill(ctx echo.Context, id openapi_types.UUID) error {
	return s.skill.DeleteSkill(ctx, id)
}

func (s *ServerHandler) BulkDeleteSkills(ctx echo.Context) error {
	return s.skill.BulkDeleteSkills(ctx)
}

func (s *ServerHandler) ListSkillAccomplishments(ctx echo.Context, id openapi_types.UUID) error {
	return s.skill.ListSkillAccomplishments(ctx, id)
}

func (s *ServerHandler) LinkSkillAccomplishment(ctx echo.Context, id openapi_types.UUID, accomplishmentId openapi_types.UUID) error {
	return s.skill.LinkSkillAccomplishment(ctx, id, accomplishmentId)
}

func (s *ServerHandler) UnlinkSkillAccomplishment(ctx echo.Context, id openapi_types.UUID, accomplishmentId openapi_types.UUID) error {
	return s.skill.UnlinkSkillAccomplishment(ctx, id, accomplishmentId)
}

// --- Education endpoints ---

func (s *ServerHandler) ListEducation(ctx echo.Context) error {
	return s.education.ListEducation(ctx)
}

func (s *ServerHandler) CreateEducation(ctx echo.Context) error {
	return s.education.CreateEducation(ctx)
}

func (s *ServerHandler) GetEducation(ctx echo.Context, id openapi_types.UUID) error {
	return s.education.GetEducation(ctx, id)
}

func (s *ServerHandler) UpdateEducation(ctx echo.Context, id openapi_types.UUID) error {
	return s.education.UpdateEducation(ctx, id)
}

func (s *ServerHandler) DeleteEducation(ctx echo.Context, id openapi_types.UUID) error {
	return s.education.DeleteEducation(ctx, id)
}

func (s *ServerHandler) BulkDeleteEducation(ctx echo.Context) error {
	return s.education.BulkDeleteEducation(ctx)
}

func (s *ServerHandler) PolishEducation(ctx echo.Context, id openapi_types.UUID) error {
	return s.education.PolishEducation(ctx, id)
}

// --- Dashboard endpoints ---

func (s *ServerHandler) GetDashboard(ctx echo.Context) error {
	return s.dashboard.GetDashboard(ctx)
}

// --- AI Provider endpoints ---

func (s *ServerHandler) GetAIProvider(ctx echo.Context) error {
	return s.aiProvider.GetAIProvider(ctx)
}

func (s *ServerHandler) UpdateAIProvider(ctx echo.Context) error {
	return s.aiProvider.UpdateAIProvider(ctx)
}

func (s *ServerHandler) DeleteAIProviderKey(ctx echo.Context) error {
	return s.aiProvider.DeleteAIProviderKey(ctx)
}

func (s *ServerHandler) ValidateAIProvider(ctx echo.Context) error {
	return s.aiProvider.ValidateAIProvider(ctx)
}

func (s *ServerHandler) TestAIEndpoint(ctx echo.Context) error {
	return s.aiProvider.TestAIEndpoint(ctx)
}

func (s *ServerHandler) ListAIModels(ctx echo.Context) error {
	return s.aiProvider.ListAIModels(ctx)
}

// --- Prompt Template endpoints ---

func (s *ServerHandler) ListPromptTemplates(ctx echo.Context) error {
	return s.promptTemplate.ListPromptTemplates(ctx)
}

func (s *ServerHandler) ListCustomTemplates(ctx echo.Context) error {
	return s.promptTemplate.ListCustomTemplates(ctx)
}

func (s *ServerHandler) CreateCustomTemplate(ctx echo.Context) error {
	return s.promptTemplate.CreateCustomTemplate(ctx)
}

func (s *ServerHandler) UpdateCustomTemplate(ctx echo.Context, id openapi_types.UUID) error {
	return s.promptTemplate.UpdateCustomTemplate(ctx, id)
}

func (s *ServerHandler) DeleteCustomTemplate(ctx echo.Context, id openapi_types.UUID) error {
	return s.promptTemplate.DeleteCustomTemplate(ctx, id)
}

func (s *ServerHandler) GetActiveTemplates(ctx echo.Context) error {
	return s.promptTemplate.GetActiveTemplates(ctx)
}

func (s *ServerHandler) GetActiveTemplateByStep(ctx echo.Context, step api.PipelineStep) error {
	return s.promptTemplate.GetActiveTemplateByStep(ctx, step)
}

func (s *ServerHandler) SetActiveTemplate(ctx echo.Context) error {
	return s.promptTemplate.SetActiveTemplate(ctx)
}

// --- Job Application endpoints ---

func (s *ServerHandler) ListJobApplications(ctx echo.Context, params api.ListJobApplicationsParams) error {
	return s.jobApplication.ListJobApplications(ctx, params)
}

func (s *ServerHandler) CreateJobApplication(ctx echo.Context) error {
	return s.jobApplication.CreateJobApplication(ctx)
}

func (s *ServerHandler) GetJobApplication(ctx echo.Context, id openapi_types.UUID) error {
	return s.jobApplication.GetJobApplication(ctx, id)
}

func (s *ServerHandler) UpdateJobApplication(ctx echo.Context, id openapi_types.UUID) error {
	return s.jobApplication.UpdateJobApplication(ctx, id)
}

func (s *ServerHandler) DeleteJobApplication(ctx echo.Context, id openapi_types.UUID) error {
	return s.jobApplication.DeleteJobApplication(ctx, id)
}

// --- CV Generation endpoints ---

func (s *ServerHandler) GenerateCV(ctx echo.Context, id openapi_types.UUID) error {
	return s.cvGeneration.GenerateCV(ctx, id)
}

func (s *ServerHandler) GetGeneratedCV(ctx echo.Context, id openapi_types.UUID) error {
	return s.cvGeneration.GetGeneratedCV(ctx, id)
}

// --- Credit endpoints ---

func (s *ServerHandler) GetCredits(ctx echo.Context, params api.GetCreditsParams) error {
	return s.credit.GetCredits(ctx, params)
}

func (s *ServerHandler) GetOperationPrices(ctx echo.Context) error {
	return s.credit.GetOperationPrices(ctx)
}

// --- Billing endpoints ---

func (s *ServerHandler) PurchaseCredits(ctx echo.Context) error {
	return s.billing.PurchaseCredits(ctx)
}


func (s *ServerHandler) HandleStripeWebhook(ctx echo.Context) error {
	return s.billing.HandleStripeWebhook(ctx)
}

// --- CV Template endpoints ---

func (s *ServerHandler) ListCVTemplates(ctx echo.Context) error {
	return s.cvTemplate.ListCVTemplates(ctx)
}

func (s *ServerHandler) ImportCVTemplate(ctx echo.Context) error {
	return s.cvTemplate.ImportCVTemplate(ctx)
}

func (s *ServerHandler) ExportCVTemplate(ctx echo.Context, id string) error {
	return s.cvTemplate.ExportCVTemplate(ctx, id)
}

func (s *ServerHandler) GetCVTemplateThumbnail(ctx echo.Context, id string) error {
	return s.cvTemplate.GetCVTemplateThumbnail(ctx, id)
}

func (s *ServerHandler) PreviewProfileCV(ctx echo.Context, params api.PreviewProfileCVParams) error {
	return s.cvTemplate.PreviewProfileCV(ctx, params)
}

func (s *ServerHandler) PreviewCVTemplate(ctx echo.Context, id string) error {
	return s.cvTemplate.PreviewCVTemplate(ctx, id)
}

func (s *ServerHandler) DeleteCVTemplate(ctx echo.Context, id string) error {
	return s.cvTemplate.DeleteCVTemplate(ctx, id)
}

func (s *ServerHandler) RenderCV(ctx echo.Context, id openapi_types.UUID) error {
	return s.cvTemplate.RenderCV(ctx, id)
}

func (s *ServerHandler) DownloadCV(ctx echo.Context, id openapi_types.UUID) error {
	return s.cvTemplate.DownloadCV(ctx, id)
}

// --- Storage endpoints ---

func (s *ServerHandler) GetStorageStatus(ctx echo.Context) error {
	return s.storage.GetStorageStatus(ctx)
}

func (s *ServerHandler) ExportData(ctx echo.Context) error {
	return s.storage.ExportData(ctx)
}

func (s *ServerHandler) ImportData(ctx echo.Context) error {
	return s.storage.ImportData(ctx)
}

func (s *ServerHandler) ConnectStorage(ctx echo.Context) error {
	return s.storage.ConnectStorage(ctx)
}

func (s *ServerHandler) DisconnectStorage(ctx echo.Context) error {
	return s.storage.DisconnectStorage(ctx)
}

// --- CV Import endpoints ---

func (s *ServerHandler) ImportCV(ctx echo.Context) error {
	return s.cvImport.ImportCV(ctx)
}

func (s *ServerHandler) GetCVImport(ctx echo.Context, id openapi_types.UUID) error {
	return s.cvImport.GetCVImport(ctx, id)
}

func (s *ServerHandler) ConfirmCVImport(ctx echo.Context, id openapi_types.UUID) error {
	return s.cvImport.ConfirmCVImport(ctx, id)
}

func (s *ServerHandler) CancelCVImport(ctx echo.Context, id openapi_types.UUID) error {
	return s.cvImport.CancelCVImport(ctx, id)
}

// --- Account deletion endpoints ---

func (s *ServerHandler) GetAccountDeletionStatus(ctx echo.Context) error {
	return s.account.GetAccountDeletionStatus(ctx)
}

func (s *ServerHandler) RequestAccountDeletion(ctx echo.Context) error {
	return s.account.RequestAccountDeletion(ctx)
}

func (s *ServerHandler) CancelAccountDeletion(ctx echo.Context) error {
	return s.account.CancelAccountDeletion(ctx)
}

// --- Cover Letter endpoints ---

func (s *ServerHandler) GenerateCoverLetter(ctx echo.Context, id openapi_types.UUID) error {
	return s.coverLetter.GenerateCoverLetter(ctx, id)
}

func (s *ServerHandler) GetCoverLetter(ctx echo.Context, id openapi_types.UUID) error {
	return s.coverLetter.GetCoverLetter(ctx, id)
}

// --- Suggestions endpoints ---

func (s *ServerHandler) SuggestAccomplishments(ctx echo.Context) error {
	return s.suggestions.SuggestAccomplishments(ctx)
}

func (s *ServerHandler) SuggestAccomplishmentTags(ctx echo.Context) error {
	return s.suggestions.SuggestAccomplishmentTags(ctx)
}

func (s *ServerHandler) SuggestSkills(ctx echo.Context) error {
	return s.suggestions.SuggestSkills(ctx)
}

func (s *ServerHandler) BulkCreateAccomplishments(ctx echo.Context) error {
	return s.suggestions.BulkCreateAccomplishments(ctx)
}

// --- Custom Section endpoints ---

func (s *ServerHandler) ListCustomSections(ctx echo.Context) error {
	return s.customSection.ListCustomSections(ctx)
}

func (s *ServerHandler) CreateCustomSection(ctx echo.Context) error {
	return s.customSection.CreateCustomSection(ctx)
}

func (s *ServerHandler) GetCustomSection(ctx echo.Context, id openapi_types.UUID) error {
	return s.customSection.GetCustomSection(ctx, id)
}

func (s *ServerHandler) UpdateCustomSection(ctx echo.Context, id openapi_types.UUID) error {
	return s.customSection.UpdateCustomSection(ctx, id)
}

func (s *ServerHandler) DeleteCustomSection(ctx echo.Context, id openapi_types.UUID) error {
	return s.customSection.DeleteCustomSection(ctx, id)
}

func (s *ServerHandler) BulkDeleteCustomSections(ctx echo.Context) error {
	return s.customSection.BulkDeleteCustomSections(ctx)
}

func (s *ServerHandler) ListCustomSectionEntries(ctx echo.Context, sectionId openapi_types.UUID) error {
	return s.customSection.ListCustomSectionEntries(ctx, sectionId)
}

func (s *ServerHandler) CreateCustomSectionEntry(ctx echo.Context, sectionId openapi_types.UUID) error {
	return s.customSection.CreateCustomSectionEntry(ctx, sectionId)
}

func (s *ServerHandler) GetCustomSectionEntry(ctx echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	return s.customSection.GetCustomSectionEntry(ctx, sectionId, entryId)
}

func (s *ServerHandler) UpdateCustomSectionEntry(ctx echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	return s.customSection.UpdateCustomSectionEntry(ctx, sectionId, entryId)
}

func (s *ServerHandler) DeleteCustomSectionEntry(ctx echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	return s.customSection.DeleteCustomSectionEntry(ctx, sectionId, entryId)
}

func (s *ServerHandler) BulkDeleteCustomSectionEntries(ctx echo.Context, sectionId openapi_types.UUID) error {
	return s.customSection.BulkDeleteCustomSectionEntries(ctx, sectionId)
}

func (s *ServerHandler) GrammarCheckCustomSectionEntry(ctx echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	return s.customSection.GrammarCheckCustomSectionEntry(ctx, sectionId, entryId)
}

func (s *ServerHandler) PolishCustomSectionEntry(ctx echo.Context, sectionId openapi_types.UUID, entryId openapi_types.UUID) error {
	return s.customSection.PolishCustomSectionEntry(ctx, sectionId, entryId)
}

// --- Notification endpoints ---

func (s *ServerHandler) GetNotifications(ctx echo.Context) error {
	return s.notification.GetNotifications(ctx)
}

func (s *ServerHandler) DismissNotification(ctx echo.Context, id string) error {
	return s.notification.DismissNotification(ctx, id)
}

func (s *ServerHandler) GetNotificationPreferences(ctx echo.Context) error {
	return s.notification.GetNotificationPreferences(ctx)
}

func (s *ServerHandler) UpdateNotificationPreferences(ctx echo.Context) error {
	return s.notification.UpdateNotificationPreferences(ctx)
}

// --- CV Preferences endpoints ---

func (s *ServerHandler) GetSkillGroupNames(ctx echo.Context) error {
	return s.cvTemplate.GetSkillGroupNames(ctx)
}

func (s *ServerHandler) UpdateSkillGroupNames(ctx echo.Context) error {
	return s.cvTemplate.UpdateSkillGroupNames(ctx)
}

func (s *ServerHandler) GetCVPreferences(ctx echo.Context) error {
	return s.cvPreferences.GetCVPreferences(ctx)
}

func (s *ServerHandler) UpdateCVPreferences(ctx echo.Context) error {
	return s.cvPreferences.UpdateCVPreferences(ctx)
}

// --- Vault / cloud sync endpoints ---
//
// These were registered by hand in main.go before D6 put them in the OpenAPI
// spec. Now that the spec covers them the generated router owns them, so the
// manual registrations are gone and this is the only place they are wired —
// one routing source rather than two that can disagree.

func (s *ServerHandler) UnlockVault(ctx echo.Context) error {
	return s.vault.UnlockVault(ctx)
}

func (s *ServerHandler) LockVault(ctx echo.Context) error {
	return s.vault.LockVault(ctx)
}

func (s *ServerHandler) GetVaultStatus(ctx echo.Context) error {
	return s.vault.GetVaultStatus(ctx)
}

func (s *ServerHandler) SetupVaultPassphrase(ctx echo.Context) error {
	return s.vault.SetupVaultPassphrase(ctx)
}

func (s *ServerHandler) GetSyncStatus(ctx echo.Context) error {
	return s.vault.GetSyncStatus(ctx)
}

func (s *ServerHandler) HydrateFromCloud(ctx echo.Context) error {
	return s.vault.HydrateFromCloud(ctx)
}

// --- Feedback endpoints (Enterprise only) ---

func (s *ServerHandler) SubmitFeedback(ctx echo.Context) error {
	return s.feedback.SubmitFeedback(ctx)
}

// --- Full experience link endpoints (Enterprise only) ---

func (s *ServerHandler) GetExperienceLinkSettings(ctx echo.Context) error {
	return s.experienceLinks.GetExperienceLinkSettings(ctx)
}

func (s *ServerHandler) UpdateExperienceLinkSettings(ctx echo.Context) error {
	return s.experienceLinks.UpdateExperienceLinkSettings(ctx)
}

func (s *ServerHandler) ListExperienceLinks(ctx echo.Context, id openapi_types.UUID) error {
	return s.experienceLinks.ListExperienceLinks(ctx, id)
}

func (s *ServerHandler) CreateExperienceLink(ctx echo.Context, id openapi_types.UUID, cvId openapi_types.UUID) error {
	return s.experienceLinks.CreateExperienceLink(ctx, id, cvId)
}

func (s *ServerHandler) UpdateApplicationExperienceLinkSettings(ctx echo.Context, id openapi_types.UUID) error {
	return s.experienceLinks.UpdateApplicationExperienceLinkSettings(ctx, id)
}

func (s *ServerHandler) DeleteExperienceLink(ctx echo.Context, linkId openapi_types.UUID) error {
	return s.experienceLinks.DeleteExperienceLink(ctx, linkId)
}

func (s *ServerHandler) PreviewExperienceLink(ctx echo.Context, linkId openapi_types.UUID) error {
	return s.experienceLinks.PreviewExperienceLink(ctx, linkId)
}
