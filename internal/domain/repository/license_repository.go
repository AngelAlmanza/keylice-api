package repository

import (
	"context"

	"keylice-api/internal/domain/entity"
)

type LicenseRepository interface {
	Create(ctx context.Context, license *entity.License) error
	GetByID(ctx context.Context, id string) (*entity.License, error)
	GetByKey(ctx context.Context, key string) (*entity.License, error)
	GetByProductID(ctx context.Context, productID string) ([]entity.License, error)
	GetAll(ctx context.Context) ([]entity.License, error)
	Update(ctx context.Context, license *entity.License) error
	Delete(ctx context.Context, id string) error
}
