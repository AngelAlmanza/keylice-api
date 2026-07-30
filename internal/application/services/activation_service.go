package services

import (
	"context"
	"time"

	"github.com/google/uuid"

	"keylice-api/internal/application/dto"
	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
	"keylice-api/internal/domain/repository"
	"keylice-api/internal/shared/logger"
)

type ActivationService struct {
	activationRepo repository.ActivationRepository
	licenseRepo    repository.LicenseRepository
}

func NewActivationService(activationRepo repository.ActivationRepository, licenseRepo repository.LicenseRepository) *ActivationService {
	return &ActivationService{
		activationRepo: activationRepo,
		licenseRepo:    licenseRepo,
	}
}

func (s *ActivationService) Activate(ctx context.Context, input dto.ActivateLicenseRequest) (*dto.ActivationResponse, error) {
	license, err := s.licenseRepo.GetByKey(ctx, input.LicenseKey)
	if err != nil {
		return nil, err
	}

	if license.Status != entity.Active {
		return nil, &domainerror.BusinessError{Entity: "LICENSE", Reason: "NOT_ACTIVE", Message: "license is not active"}
	}

	if license.ExpiresAt != nil && license.ExpiresAt.Before(time.Now().UTC()) {
		return nil, &domainerror.BusinessError{Entity: "LICENSE", Reason: "EXPIRED", Message: "license has expired"}
	}

	existingActivations, err := s.activationRepo.GetByLicenseID(ctx, license.ID)
	if err != nil {
		return nil, err
	}

	activeActivations := 0
	for i := range existingActivations {
		if isActiveActivation(&existingActivations[i]) {
			activeActivations++
		}
	}

	if activeActivations >= license.MaxActivations {
		return nil, &domainerror.BusinessError{Entity: "ACTIVATION", Reason: "MAX_REACHED", Message: "maximum number of activations reached for this license"}
	}

	now := time.Now().UTC()
	activation := &entity.Activation{
		ID:                uuid.New().String(),
		LicenseID:         license.ID,
		DeviceFingerprint: input.DeviceFingerprint,
		DeviceName:        input.DeviceName,
		Status:            entity.ActivationActive,
		ActivatedAt:       now,
		LastValidationAt:  now,
	}

	logger.Info.Printf("activating license: key=%s, device=%s", input.LicenseKey, input.DeviceName)

	if err := s.activationRepo.Create(ctx, activation); err != nil {
		return nil, err
	}

	return dto.NewActivationResponse(activation), nil
}

func (s *ActivationService) GetByLicenseID(ctx context.Context, licenseID string) ([]dto.ActivationResponse, error) {
	activations, err := s.activationRepo.GetByLicenseID(ctx, licenseID)
	if err != nil {
		return nil, err
	}

	response := make([]dto.ActivationResponse, len(activations))
	for i, a := range activations {
		response[i] = *dto.NewActivationResponse(&a)
	}

	return response, nil
}

func (s *ActivationService) GetByID(ctx context.Context, id string) (*dto.ActivationResponse, error) {
	activation, err := s.activationRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return dto.NewActivationResponse(activation), nil
}

func (s *ActivationService) Deactivate(ctx context.Context, id string) error {
	activation, err := s.activationRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if !isActiveActivation(activation) {
		return nil
	}
	now := time.Now().UTC()
	activation.Status = entity.ActivationInactive
	activation.DeactivatedAt = &now
	logger.Info.Printf("deactivating activation: id=%s", id)
	return s.activationRepo.Update(ctx, activation)
}
