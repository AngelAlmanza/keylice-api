package repository

import (
	"context"

	"keylice-api/internal/domain/entity"
)

type ActivationRepository interface {
	Create(ctx context.Context, activation *entity.Activation) error
	GetByID(ctx context.Context, id string) (*entity.Activation, error)
	GetByLicenseID(ctx context.Context, licenseID string) ([]entity.Activation, error)
	Update(ctx context.Context, activation *entity.Activation) error
	Delete(ctx context.Context, id string) error
}
