package services

import (
	"context"
	"time"

	"github.com/google/uuid"

	"keylice-api/internal/application/dto"
	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
	"keylice-api/internal/domain/repository"
	domainservice "keylice-api/internal/domain/service"
	"keylice-api/internal/shared/logger"
)

const licensePayloadVersion = 1

type LicenseService struct {
	licenseRepo    repository.LicenseRepository
	productRepo    repository.ProductRepository
	activationRepo repository.ActivationRepository
	signer         domainservice.LicenseSigner
}

func NewLicenseService(
	licenseRepo repository.LicenseRepository,
	productRepo repository.ProductRepository,
	activationRepo repository.ActivationRepository,
	signer domainservice.LicenseSigner,
) *LicenseService {
	return &LicenseService{
		licenseRepo:    licenseRepo,
		productRepo:    productRepo,
		activationRepo: activationRepo,
		signer:         signer,
	}
}

func (s *LicenseService) Create(ctx context.Context, input dto.CreateLicenseRequest) (*dto.LicenseResponse, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	product, err := s.productRepo.GetByID(ctx, input.ProductID)
	if err != nil {
		return nil, err
	}

	expiresAt, err := input.ParseExpiresAt()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	license := &entity.License{
		ID:             uuid.New().String(),
		ProductID:      product.ID,
		Type:           entity.LicenseType(input.Type),
		ValidationMode: entity.ValidationMode(input.ValidationMode),
		Status:         entity.Active,
		ExpiresAt:      expiresAt,
		MaxActivations: input.MaxActivations,
		Revision:       1,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	license.Key, err = s.signLicense(license, product.Code, now)
	if err != nil {
		return nil, err
	}

	logger.Info.Printf("creating license: id=%s, productID=%s, revision=%d", license.ID, product.ID, license.Revision)
	if err := s.licenseRepo.Create(ctx, license); err != nil {
		return nil, err
	}

	return dto.NewLicenseResponse(license), nil
}

func (s *LicenseService) GetByID(ctx context.Context, id string) (*dto.LicenseResponse, error) {
	license, err := s.licenseRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return dto.NewLicenseResponse(license), nil
}

func (s *LicenseService) GetByKey(ctx context.Context, key string) (*dto.LicenseResponse, error) {
	license, err := s.licenseRepo.GetByKey(ctx, key)
	if err != nil {
		return nil, err
	}
	return dto.NewLicenseResponse(license), nil
}

func (s *LicenseService) GetByProductID(ctx context.Context, productID string) ([]dto.LicenseResponse, error) {
	licenses, err := s.licenseRepo.GetByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}
	return mapLicenseResponses(licenses), nil
}

func (s *LicenseService) GetAll(ctx context.Context) ([]dto.LicenseResponse, error) {
	licenses, err := s.licenseRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return mapLicenseResponses(licenses), nil
}

func (s *LicenseService) Update(ctx context.Context, id string, input dto.UpdateLicenseRequest) (*dto.LicenseResponse, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	existing, err := s.licenseRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	activations, err := s.activationRepo.GetByLicenseID(ctx, id)
	if err != nil {
		return nil, err
	}
	if hasActiveActivation(activations) {
		return nil, &domainerror.BusinessError{Entity: "LICENSE", Reason: "IN_USE", Message: "license cannot be updated while it has active activations"}
	}

	if input.ExpiresAt != "" {
		expiresAt, err := input.ParseExpiresAt()
		if err != nil {
			return nil, err
		}
		existing.ExpiresAt = expiresAt
	}
	if input.Type != "" {
		existing.Type = entity.LicenseType(input.Type)
		if existing.Type == entity.Permanent {
			existing.ExpiresAt = nil
		}
	}
	if input.ValidationMode != "" {
		existing.ValidationMode = entity.ValidationMode(input.ValidationMode)
	}
	if input.MaxActivations != nil {
		existing.MaxActivations = *input.MaxActivations
	}

	now := time.Now().UTC()
	if err := validateLicenseConfiguration(existing, now); err != nil {
		return nil, err
	}

	product, err := s.productRepo.GetByID(ctx, existing.ProductID)
	if err != nil {
		return nil, err
	}
	if existing.Revision < 1 {
		existing.Revision = 1
	} else {
		existing.Revision++
	}
	existing.UpdatedAt = now
	existing.Key, err = s.signLicense(existing, product.Code, now)
	if err != nil {
		return nil, err
	}

	logger.Info.Printf("updating license: id=%s, revision=%d", id, existing.Revision)
	if err := s.licenseRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return dto.NewLicenseResponse(existing), nil
}

func (s *LicenseService) Delete(ctx context.Context, id string) error {
	if _, err := s.licenseRepo.GetByID(ctx, id); err != nil {
		return err
	}
	activations, err := s.activationRepo.GetByLicenseID(ctx, id)
	if err != nil {
		return err
	}
	if len(activations) > 0 {
		return &domainerror.BusinessError{Entity: "LICENSE", Reason: "HAS_ACTIVATIONS", Message: "license cannot be deleted while it has activations"}
	}

	logger.Info.Printf("deleting license: id=%s", id)
	return s.licenseRepo.Delete(ctx, id)
}

func (s *LicenseService) DeactivateAll(ctx context.Context, licenseID string) (*dto.BulkActivationsResponse, error) {
	if _, err := s.licenseRepo.GetByID(ctx, licenseID); err != nil {
		return nil, err
	}
	activations, err := s.activationRepo.GetByLicenseID(ctx, licenseID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	affected := 0
	for i := range activations {
		if !isActiveActivation(&activations[i]) {
			continue
		}
		activations[i].Status = entity.ActivationInactive
		activations[i].DeactivatedAt = &now
		if err := s.activationRepo.Update(ctx, &activations[i]); err != nil {
			return nil, err
		}
		affected++
	}

	return &dto.BulkActivationsResponse{LicenseID: licenseID, Affected: affected}, nil
}

func (s *LicenseService) DeleteAllActivations(ctx context.Context, licenseID string) (*dto.BulkActivationsResponse, error) {
	if _, err := s.licenseRepo.GetByID(ctx, licenseID); err != nil {
		return nil, err
	}
	activations, err := s.activationRepo.GetByLicenseID(ctx, licenseID)
	if err != nil {
		return nil, err
	}

	for i := range activations {
		if err := s.activationRepo.Delete(ctx, activations[i].ID); err != nil {
			return nil, err
		}
	}
	return &dto.BulkActivationsResponse{LicenseID: licenseID, Affected: len(activations)}, nil
}

func (s *LicenseService) signLicense(license *entity.License, productCode string, issuedAt time.Time) (string, error) {
	return s.signer.Sign(entity.LicensePayload{
		Version:        licensePayloadVersion,
		Revision:       license.Revision,
		LicenseID:      license.ID,
		ProductID:      license.ProductID,
		ProductCode:    productCode,
		Type:           license.Type,
		ValidationMode: license.ValidationMode,
		ExpiresAt:      license.ExpiresAt,
		MaxActivations: license.MaxActivations,
		IssuedAt:       issuedAt,
		KeyID:          s.signer.KeyID(),
	})
}

func validateLicenseConfiguration(license *entity.License, now time.Time) error {
	if license.MaxActivations < 1 {
		return &domainerror.InvalidFieldError{Entity: "LICENSE", Field: "MAX_ACTIVATIONS", Reason: "maxActivations must be greater than zero"}
	}
	switch license.Type {
	case entity.Permanent:
		if license.ExpiresAt != nil {
			return &domainerror.InvalidFieldError{Entity: "LICENSE", Field: "EXPIRES_AT", Reason: "expiresAt is not allowed for PERMANENT licenses"}
		}
	case entity.Subscription:
		if license.ExpiresAt == nil {
			return &domainerror.InvalidFieldError{Entity: "LICENSE", Field: "EXPIRES_AT", Reason: "expiresAt is required for SUBSCRIPTION licenses"}
		}
		if !license.ExpiresAt.After(now) {
			return &domainerror.InvalidFieldError{Entity: "LICENSE", Field: "EXPIRES_AT", Reason: "expiresAt must be in the future"}
		}
	default:
		return &domainerror.InvalidFieldError{Entity: "LICENSE", Field: "TYPE", Reason: "type must be PERMANENT or SUBSCRIPTION"}
	}
	return nil
}

func mapLicenseResponses(licenses []entity.License) []dto.LicenseResponse {
	responses := make([]dto.LicenseResponse, len(licenses))
	for i := range licenses {
		responses[i] = *dto.NewLicenseResponse(&licenses[i])
	}
	return responses
}

func hasActiveActivation(activations []entity.Activation) bool {
	for i := range activations {
		if isActiveActivation(&activations[i]) {
			return true
		}
	}
	return false
}

func isActiveActivation(activation *entity.Activation) bool {
	return activation.Status == "" || activation.Status == entity.ActivationActive
}
