package services

import (
	"context"
	"time"

	"github.com/google/uuid"

	"keylice-api/internal/application/dto"
	"keylice-api/internal/domain/entity"
	"keylice-api/internal/domain/repository"
	"keylice-api/internal/shared/logger"
)

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Create(ctx context.Context, input dto.CreateProductRequest) (*dto.ProductResponse, error) {
	now := time.Now().UTC()
	product := &entity.Product{
		ID:          uuid.New().String(),
		Name:        input.Name,
		Code:        input.Code,
		Description: input.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	logger.Info.Printf("creating product: name=%s, code=%s", input.Name, input.Code)

	if err := s.repo.Create(ctx, product); err != nil {
		return nil, err
	}

	return dto.NewProductResponse(product), nil
}

func (s *ProductService) GetByID(ctx context.Context, id string) (*dto.ProductResponse, error) {
	product, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return dto.NewProductResponse(product), nil
}

func (s *ProductService) GetAll(ctx context.Context) ([]dto.ProductResponse, error) {
	products, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	response := make([]dto.ProductResponse, len(products))
	for i, p := range products {
		response[i] = *dto.NewProductResponse(&p)
	}

	return response, nil
}

func (s *ProductService) Update(ctx context.Context, id string, input dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.Code != "" {
		existing.Code = input.Code
	}
	if input.Description != "" {
		existing.Description = input.Description
	}
	existing.UpdatedAt = time.Now().UTC()

	logger.Info.Printf("updating product: id=%s", id)

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return dto.NewProductResponse(existing), nil
}

func (s *ProductService) Delete(ctx context.Context, id string) error {
	logger.Info.Printf("deleting product: id=%s", id)
	return s.repo.Delete(ctx, id)
}
