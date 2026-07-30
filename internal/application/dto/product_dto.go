package dto

import (
	"strings"
	"time"

	"keylice-api/internal/application/validation"
	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
)

type CreateProductRequest struct {
	Name        string `json:"name" validate:"required,min=3,max=255"`
	Code        string `json:"code" validate:"required,max=20"`
	Description string `json:"description" validate:"omitempty,max=255"`
}

func (r *CreateProductRequest) Validate() error {
	return validation.ValidateStruct("PRODUCT", r)
}

type UpdateProductRequest struct {
	Name        string `json:"name" validate:"omitempty,min=3,max=255"`
	Code        string `json:"code" validate:"omitempty,max=20"`
	Description string `json:"description" validate:"omitempty,max=255"`
}

func (r *UpdateProductRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" && strings.TrimSpace(r.Code) == "" && strings.TrimSpace(r.Description) == "" {
		return &domainerror.InvalidFieldError{Entity: "PRODUCT", Field: "UPDATE", Reason: "at least one field is required"}
	}
	return validation.ValidateStruct("PRODUCT", r)
}

type ProductResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type ProductLicensesResponse struct {
	Product  ProductResponse   `json:"product"`
	Licenses []LicenseResponse `json:"licenses"`
}

func NewProductResponse(product *entity.Product) *ProductResponse {
	return &ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Code:        product.Code,
		Description: product.Description,
		CreatedAt:   product.CreatedAt.Format(time.RFC3339Nano),
		UpdatedAt:   product.UpdatedAt.Format(time.RFC3339Nano),
	}
}
