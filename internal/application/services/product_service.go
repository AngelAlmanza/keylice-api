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

type ProductService struct {
	productRepo repository.ProductRepository
	licenseRepo productLicenseReader
}

type productLicenseReader interface {
	GetByProductID(ctx context.Context, productID string) ([]entity.License, error)
}

func NewProductService(productRepo repository.ProductRepository, licenseRepo productLicenseReader) *ProductService {
	return &ProductService{productRepo: productRepo, licenseRepo: licenseRepo}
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

	if err := s.productRepo.Create(ctx, product); err != nil {
		return nil, err
	}

	return dto.NewProductResponse(product), nil
}

func (s *ProductService) GetByID(ctx context.Context, id string) (*dto.ProductResponse, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return dto.NewProductResponse(product), nil
}

func (s *ProductService) GetWithLicenses(ctx context.Context, id string) (*dto.ProductLicensesResponse, error) {
	product, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	licenses, err := s.licenseRepo.GetByProductID(ctx, id)
	if err != nil {
		return nil, err
	}

	licenseResponses := make([]dto.LicenseResponse, len(licenses))
	for i := range licenses {
		licenseResponses[i] = *dto.NewLicenseResponse(&licenses[i])
	}
	return &dto.ProductLicensesResponse{
		Product:  *dto.NewProductResponse(product),
		Licenses: licenseResponses,
	}, nil
}

func (s *ProductService) GetAll(ctx context.Context) ([]dto.ProductResponse, error) {
	products, err := s.productRepo.GetAll(ctx)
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
	existing, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.Code != "" {
		if input.Code != existing.Code {
			licenses, err := s.licenseRepo.GetByProductID(ctx, id)
			if err != nil {
				return nil, err
			}
			if len(licenses) > 0 {
				return nil, &domainerror.BusinessError{Entity: "PRODUCT", Reason: "HAS_LICENSES", Message: "product code cannot be changed while the product has licenses"}
			}
		}
		existing.Code = input.Code
	}
	if input.Description != "" {
		existing.Description = input.Description
	}
	existing.UpdatedAt = time.Now().UTC()

	logger.Info.Printf("updating product: id=%s", id)

	if err := s.productRepo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return dto.NewProductResponse(existing), nil
}

func (s *ProductService) Delete(ctx context.Context, id string) error {
	if _, err := s.productRepo.GetByID(ctx, id); err != nil {
		return err
	}
	licenses, err := s.licenseRepo.GetByProductID(ctx, id)
	if err != nil {
		return err
	}
	if len(licenses) > 0 {
		return &domainerror.BusinessError{Entity: "PRODUCT", Reason: "HAS_LICENSES", Message: "product cannot be deleted while it has licenses"}
	}
	logger.Info.Printf("deleting product: id=%s", id)
	return s.productRepo.Delete(ctx, id)
}
