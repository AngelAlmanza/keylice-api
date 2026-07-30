package dto

import (
	"testing"
	"time"

	"keylice-api/internal/domain/entity"
)

func TestCreateLicenseRequestValidate(t *testing.T) {
	future := time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339)
	past := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	validPermanent := CreateLicenseRequest{
		ProductID: "product-1", Type: string(entity.Permanent),
		ValidationMode: string(entity.OfflineSigned), MaxActivations: 1,
	}
	tests := []struct {
		name     string
		request  CreateLicenseRequest
		wantCode string
	}{
		{name: "valid permanent", request: validPermanent},
		{
			name: "valid subscription",
			request: CreateLicenseRequest{ProductID: "product-1", Type: string(entity.Subscription),
				ValidationMode: string(entity.OnlinePeriodic), ExpiresAt: future, MaxActivations: 1},
		},
		{name: "missing product ID", request: CreateLicenseRequest{Type: string(entity.Permanent), ValidationMode: string(entity.OfflineSigned), MaxActivations: 1}, wantCode: "LICENSE_PRODUCT_ID_INVALID"},
		{name: "missing type", request: CreateLicenseRequest{ProductID: "product-1", ValidationMode: string(entity.OfflineSigned), MaxActivations: 1}, wantCode: "LICENSE_TYPE_INVALID"},
		{name: "invalid type", request: CreateLicenseRequest{ProductID: "product-1", Type: "TRIAL", ValidationMode: string(entity.OfflineSigned), MaxActivations: 1}, wantCode: "LICENSE_TYPE_INVALID"},
		{name: "missing validation mode", request: CreateLicenseRequest{ProductID: "product-1", Type: string(entity.Permanent), MaxActivations: 1}, wantCode: "LICENSE_VALIDATION_MODE_INVALID"},
		{name: "invalid validation mode", request: CreateLicenseRequest{ProductID: "product-1", Type: string(entity.Permanent), ValidationMode: "LOCAL", MaxActivations: 1}, wantCode: "LICENSE_VALIDATION_MODE_INVALID"},
		{name: "zero activations", request: CreateLicenseRequest{ProductID: "product-1", Type: string(entity.Permanent), ValidationMode: string(entity.OfflineSigned)}, wantCode: "LICENSE_MAX_ACTIVATIONS_INVALID"},
		{name: "permanent with expiration", request: CreateLicenseRequest{ProductID: "product-1", Type: string(entity.Permanent), ValidationMode: string(entity.OfflineSigned), ExpiresAt: future, MaxActivations: 1}, wantCode: "LICENSE_EXPIRES_AT_INVALID"},
		{name: "subscription without expiration", request: CreateLicenseRequest{ProductID: "product-1", Type: string(entity.Subscription), ValidationMode: string(entity.OnlinePeriodic), MaxActivations: 1}, wantCode: "LICENSE_EXPIRES_AT_INVALID"},
		{name: "subscription with malformed expiration", request: CreateLicenseRequest{ProductID: "product-1", Type: string(entity.Subscription), ValidationMode: string(entity.OnlinePeriodic), ExpiresAt: "tomorrow", MaxActivations: 1}, wantCode: "LICENSE_EXPIRES_AT_INVALID"},
		{name: "subscription with past expiration", request: CreateLicenseRequest{ProductID: "product-1", Type: string(entity.Subscription), ValidationMode: string(entity.OnlinePeriodic), ExpiresAt: past, MaxActivations: 1}, wantCode: "LICENSE_EXPIRES_AT_INVALID"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.request.Validate()
			assertDomainCode(t, err, test.wantCode)
		})
	}
}

func TestCreateLicenseRequestValidateTrimsStrings(t *testing.T) {
	request := CreateLicenseRequest{
		ProductID: "  product-1  ", Type: "  PERMANENT  ",
		ValidationMode: "  OFFLINE_SIGNED  ", MaxActivations: 1,
	}
	if err := request.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if request.ProductID != "product-1" || request.Type != "PERMANENT" || request.ValidationMode != "OFFLINE_SIGNED" {
		t.Fatalf("normalized request = %+v", request)
	}
}

func TestUpdateLicenseRequestValidate(t *testing.T) {
	future := time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339)
	zero := 0
	two := 2
	tests := []struct {
		name     string
		request  UpdateLicenseRequest
		wantCode string
	}{
		{name: "empty update", request: UpdateLicenseRequest{}, wantCode: "LICENSE_UPDATE_INVALID"},
		{name: "type update", request: UpdateLicenseRequest{Type: string(entity.Permanent)}},
		{name: "validation mode update", request: UpdateLicenseRequest{ValidationMode: string(entity.OnlinePeriodic)}},
		{name: "expiration update", request: UpdateLicenseRequest{ExpiresAt: future}},
		{name: "max activations update", request: UpdateLicenseRequest{MaxActivations: &two}},
		{name: "invalid type", request: UpdateLicenseRequest{Type: "TRIAL"}, wantCode: "LICENSE_TYPE_INVALID"},
		{name: "invalid validation mode", request: UpdateLicenseRequest{ValidationMode: "LOCAL"}, wantCode: "LICENSE_VALIDATION_MODE_INVALID"},
		{name: "zero activations", request: UpdateLicenseRequest{MaxActivations: &zero}, wantCode: "LICENSE_MAX_ACTIVATIONS_INVALID"},
		{name: "malformed expiration", request: UpdateLicenseRequest{ExpiresAt: "tomorrow"}, wantCode: "LICENSE_EXPIRES_AT_INVALID"},
		{name: "permanent with expiration", request: UpdateLicenseRequest{Type: string(entity.Permanent), ExpiresAt: future}, wantCode: "LICENSE_EXPIRES_AT_INVALID"},
		{name: "whitespace only update", request: UpdateLicenseRequest{Type: "   "}, wantCode: "LICENSE_UPDATE_INVALID"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.request.Validate()
			assertDomainCode(t, err, test.wantCode)
		})
	}
}

func TestNewLicenseResponseFormatsTimes(t *testing.T) {
	createdAt := time.Date(2026, 6, 22, 10, 11, 12, 345, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	expiresAt := createdAt.Add(30 * 24 * time.Hour)

	response := NewLicenseResponse(&entity.License{
		ID: "license-1", ProductID: "product-1", Key: "signed-key",
		Type: entity.Subscription, ValidationMode: entity.OnlinePeriodic, Status: entity.Active,
		ExpiresAt: &expiresAt, MaxActivations: 2, Revision: 3,
		CreatedAt: createdAt, UpdatedAt: updatedAt,
	})

	if response.ID != "license-1" || response.Revision != 3 {
		t.Fatalf("response = %+v", response)
	}
	if response.CreatedAt != createdAt.Format(time.RFC3339Nano) || response.UpdatedAt != updatedAt.Format(time.RFC3339Nano) {
		t.Fatalf("response timestamps = %q/%q", response.CreatedAt, response.UpdatedAt)
	}
	if response.ExpiresAt == nil || *response.ExpiresAt != expiresAt.Format(time.RFC3339Nano) {
		t.Fatalf("response expiration = %v", response.ExpiresAt)
	}
}
