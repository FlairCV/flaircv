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

	"github.com/flaircv/flaircv/backend/internal/audit"
	"github.com/flaircv/flaircv/backend/internal/crypto"
	"github.com/flaircv/flaircv/backend/internal/domain"
	"github.com/flaircv/flaircv/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ProfileData holds the decrypted profile data returned to the caller.
type ProfileData struct {
	ID                      uuid.UUID
	Email                   string
	Name                    string
	Phone                   string
	Address                 string
	ProfessionalSummary     string
	LinkedinURL             string
	GithubURL               string
	PortfolioURL            string
	DetectedCVLanguageCode  string
	DetectedCVLanguageLabel string
	OutputLanguageMode      string
	CustomOutputLanguage    string
	PhotoURL                string
	PhotoSettings           json.RawMessage // raw JSON — passed through to frontend/templates
	AiProvider              string
	CreditBalance           string
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

// UpdateProfileInput holds the input for updating a user's profile.
type UpdateProfileInput struct {
	Name                 *string
	Phone                *string
	Address              *string
	ProfessionalSummary  *string
	LinkedinURL          *string
	GithubURL            *string
	PortfolioURL         *string
	OutputLanguageMode   *string
	CustomOutputLanguage *string
	PhotoURL             *string
	PhotoSettings        json.RawMessage // nil means keep current
}

// ProfileService handles profile business logic: get and update profile with PII encryption.
type ProfileService struct {
	queries     *repository.Queries
	encryptor   *crypto.Encryptor
	auditLogger audit.Logger
}

// NewProfileService creates a new profile service.
func NewProfileService(queries *repository.Queries, encryptor *crypto.Encryptor, auditLogger audit.Logger) *ProfileService {
	return &ProfileService{
		queries:     queries,
		encryptor:   encryptor,
		auditLogger: auditLogger,
	}
}

// GetProfile retrieves the authenticated user's profile with PII decrypted.
func (s *ProfileService) GetProfile(ctx context.Context, userID uuid.UUID) (*ProfileData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	row, err := s.queries.GetProfileByUserID(ctx, pgUserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting profile: %w", err)
	}

	return s.profileRowToData(row.ID, row.Email, row.EncryptedName, row.EncryptedPhone,
		row.EncryptedAddress, row.ProfessionalSummary, row.LinkedinUrl, row.GithubUrl,
		row.PortfolioUrl, row.DetectedCvLanguageCode, row.DetectedCvLanguageLabel,
		row.OutputLanguageMode, row.CustomOutputLanguageLabel,
		row.PhotoUrl, row.PhotoSettings,
		row.AiProvider, row.CreditBalance, row.CreatedAt, row.UpdatedAt,
		userID)
}

// UpdateProfile updates the authenticated user's profile. PII fields are encrypted before storage.
func (s *ProfileService) UpdateProfile(ctx context.Context, userID uuid.UUID, input UpdateProfileInput) (*ProfileData, error) {
	pgUserID := pgtype.UUID{Bytes: userID, Valid: true}

	// First, get the current profile to merge with updates.
	current, err := s.queries.GetProfileByUserID(ctx, pgUserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("%w: user not found", domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting current profile: %w", err)
	}

	// Decrypt current PII to merge with updates.
	currentName, _ := s.encryptor.Decrypt(current.EncryptedName, userID)
	currentPhone, _ := s.encryptor.Decrypt(current.EncryptedPhone, userID)
	currentAddress, _ := s.encryptor.Decrypt(current.EncryptedAddress, userID)

	// Apply updates (nil means keep current value).
	newName := currentName
	if input.Name != nil {
		newName = *input.Name
	}
	newPhone := currentPhone
	if input.Phone != nil {
		newPhone = *input.Phone
	}
	newAddress := currentAddress
	if input.Address != nil {
		newAddress = *input.Address
	}

	// Encrypt PII fields.
	encryptedName, err := s.encryptor.Encrypt(newName, userID)
	if err != nil {
		return nil, fmt.Errorf("encrypting name: %w", err)
	}
	encryptedPhone, err := s.encryptor.Encrypt(newPhone, userID)
	if err != nil {
		return nil, fmt.Errorf("encrypting phone: %w", err)
	}
	encryptedAddress, err := s.encryptor.Encrypt(newAddress, userID)
	if err != nil {
		return nil, fmt.Errorf("encrypting address: %w", err)
	}

	// Merge non-PII fields.
	professionalSummary := current.ProfessionalSummary
	if input.ProfessionalSummary != nil {
		professionalSummary = pgtype.Text{String: *input.ProfessionalSummary, Valid: *input.ProfessionalSummary != ""}
	}
	linkedinURL := current.LinkedinUrl
	if input.LinkedinURL != nil {
		linkedinURL = pgtype.Text{String: *input.LinkedinURL, Valid: *input.LinkedinURL != ""}
	}
	githubURL := current.GithubUrl
	if input.GithubURL != nil {
		githubURL = pgtype.Text{String: *input.GithubURL, Valid: *input.GithubURL != ""}
	}
	portfolioURL := current.PortfolioUrl
	if input.PortfolioURL != nil {
		portfolioURL = pgtype.Text{String: *input.PortfolioURL, Valid: *input.PortfolioURL != ""}
	}
	outputLanguageMode := current.OutputLanguageMode
	if input.OutputLanguageMode != nil {
		mode := strings.TrimSpace(strings.ToLower(*input.OutputLanguageMode))
		switch mode {
		case "english", "custom":
			outputLanguageMode = mode
		default:
			outputLanguageMode = "detected"
		}
	}
	customOutputLanguageCode := current.CustomOutputLanguageCode
	customOutputLanguageLabel := current.CustomOutputLanguageLabel
	if input.CustomOutputLanguage != nil {
		norm := normalizeLanguage(*input.CustomOutputLanguage)
		customOutputLanguageCode = pgtype.Text{String: norm.Code, Valid: norm.Code != ""}
		customOutputLanguageLabel = pgtype.Text{String: norm.Label, Valid: norm.Label != ""}
	}
	photoURL := current.PhotoUrl
	if input.PhotoURL != nil {
		photoURL = pgtype.Text{String: *input.PhotoURL, Valid: *input.PhotoURL != ""}
	}
	photoSettings := current.PhotoSettings
	if input.PhotoSettings != nil {
		photoSettings = []byte(input.PhotoSettings)
	}

	row, err := s.queries.UpdateProfile(ctx, repository.UpdateProfileParams{
		ID:                        pgUserID,
		EncryptedName:             encryptedName,
		EncryptedPhone:            encryptedPhone,
		EncryptedAddress:          encryptedAddress,
		EncryptionKeyID:           pgtype.Text{String: s.encryptor.KeyID(), Valid: true},
		ProfessionalSummary:       professionalSummary,
		LinkedinUrl:               linkedinURL,
		GithubUrl:                 githubURL,
		PortfolioUrl:              portfolioURL,
		DetectedCvLanguageCode:    current.DetectedCvLanguageCode,
		DetectedCvLanguageLabel:   current.DetectedCvLanguageLabel,
		OutputLanguageMode:        outputLanguageMode,
		CustomOutputLanguageCode:  customOutputLanguageCode,
		CustomOutputLanguageLabel: customOutputLanguageLabel,
		PhotoUrl:                  photoURL,
		PhotoSettings:             photoSettings,
	})
	if err != nil {
		return nil, fmt.Errorf("updating profile: %w", err)
	}

	slog.Info("profile updated",
		slog.String("user_id", userID.String()),
	)

	_ = s.auditLogger.Log(ctx, audit.Event{
		ActorType:    "user",
		ActorID:      userID,
		ActorEmail:   current.Email,
		EventType:    "profile",
		Action:       "profile.updated",
		ResourceType: "user",
		ResourceID:   userID,
	})

	return s.profileRowToData(row.ID, row.Email, row.EncryptedName, row.EncryptedPhone,
		row.EncryptedAddress, row.ProfessionalSummary, row.LinkedinUrl, row.GithubUrl,
		row.PortfolioUrl, row.DetectedCvLanguageCode, row.DetectedCvLanguageLabel,
		row.OutputLanguageMode, row.CustomOutputLanguageLabel,
		row.PhotoUrl, row.PhotoSettings,
		row.AiProvider, row.CreditBalance, row.CreatedAt, row.UpdatedAt,
		userID)
}

// profileRowToData converts a database row to a ProfileData with PII decrypted.
func (s *ProfileService) profileRowToData(
	id pgtype.UUID, email string,
	encryptedName, encryptedPhone, encryptedAddress []byte,
	professionalSummary, linkedinURL, githubURL, portfolioURL pgtype.Text,
	detectedCVLanguageCode, detectedCVLanguageLabel string,
	outputLanguageMode string,
	customOutputLanguageLabel pgtype.Text,
	photoURL pgtype.Text,
	photoSettings []byte,
	aiProvider string, creditBalance pgtype.Numeric,
	createdAt, updatedAt pgtype.Timestamptz,
	userID uuid.UUID,
) (*ProfileData, error) {
	name, err := s.encryptor.Decrypt(encryptedName, userID)
	if err != nil {
		return nil, fmt.Errorf("decrypting name: %w", err)
	}
	phone, err := s.encryptor.Decrypt(encryptedPhone, userID)
	if err != nil {
		return nil, fmt.Errorf("decrypting phone: %w", err)
	}
	address, err := s.encryptor.Decrypt(encryptedAddress, userID)
	if err != nil {
		return nil, fmt.Errorf("decrypting address: %w", err)
	}

	return &ProfileData{
		ID:                      uuidFromPgtype(id),
		Email:                   email,
		Name:                    name,
		Phone:                   phone,
		Address:                 address,
		ProfessionalSummary:     professionalSummary.String,
		LinkedinURL:             linkedinURL.String,
		GithubURL:               githubURL.String,
		PortfolioURL:            portfolioURL.String,
		DetectedCVLanguageCode:  detectedCVLanguageCode,
		DetectedCVLanguageLabel: detectedCVLanguageLabel,
		OutputLanguageMode:      outputLanguageMode,
		CustomOutputLanguage:    customOutputLanguageLabel.String,
		PhotoURL:                photoURL.String,
		PhotoSettings:           photoSettings,
		AiProvider:              aiProvider,
		CreditBalance:           numericToString(creditBalance),
		CreatedAt:               createdAt.Time,
		UpdatedAt:               updatedAt.Time,
	}, nil
}
