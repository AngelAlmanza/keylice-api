package dto

import (
	"errors"
	"testing"
	"time"

	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
)

func TestCreateProductRequestValidate(t *testing.T) {
	tests := []struct {
		name     string
		request  CreateProductRequest
		wantCode string
	}{
		{
			name:    "valid request",
			request: CreateProductRequest{Name: "POS", Code: "pos"},
		},
		{
			name:     "missing name",
			request:  CreateProductRequest{Code: "pos"},
			wantCode: "PRODUCT_NAME_INVALID",
		},
		{
			name:     "missing code",
			request:  CreateProductRequest{Name: "POS"},
			wantCode: "PRODUCT_CODE_INVALID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			assertDomainCode(t, err, tt.wantCode)
		})
	}
}

func TestUpdateProductRequestValidate(t *testing.T) {
	tests := []struct {
		name     string
		request  UpdateProductRequest
		wantCode string
	}{
		{
			name:     "empty update",
			request:  UpdateProductRequest{},
			wantCode: "PRODUCT_UPDATE_INVALID",
		},
		{
			name:    "name update",
			request: UpdateProductRequest{Name: "Gym"},
		},
		{
			name:    "code update",
			request: UpdateProductRequest{Code: "gym"},
		},
		{
			name:    "description update",
			request: UpdateProductRequest{Description: "Gym manager"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.request.Validate()
			assertDomainCode(t, err, tt.wantCode)
		})
	}
}

func TestNewProductResponseFormatsTimes(t *testing.T) {
	createdAt := time.Date(2026, 6, 17, 10, 11, 12, 345, time.UTC)
	updatedAt := createdAt.Add(time.Hour)

	response := NewProductResponse(&entity.Product{
		ID:          "product-1",
		Name:        "POS",
		Code:        "pos",
		Description: "Point of sale",
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	})

	if response.ID != "product-1" {
		t.Fatalf("ID = %q, want %q", response.ID, "product-1")
	}
	if response.CreatedAt != createdAt.Format(time.RFC3339Nano) {
		t.Fatalf("CreatedAt = %q, want %q", response.CreatedAt, createdAt.Format(time.RFC3339Nano))
	}
	if response.UpdatedAt != updatedAt.Format(time.RFC3339Nano) {
		t.Fatalf("UpdatedAt = %q, want %q", response.UpdatedAt, updatedAt.Format(time.RFC3339Nano))
	}
}

func assertDomainCode(t *testing.T, err error, wantCode string) {
	t.Helper()

	if wantCode == "" {
		if err != nil {
			t.Fatalf("Validate() error = %v, want nil", err)
		}
		return
	}

	if err == nil {
		t.Fatalf("Validate() error = nil, want %s", wantCode)
	}

	var domainErr domainerror.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("Validate() error type = %T, want domain error", err)
	}
	if domainErr.Code() != wantCode {
		t.Fatalf("Validate() code = %q, want %q", domainErr.Code(), wantCode)
	}
}
