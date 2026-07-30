package dto

import (
	"time"

	"keylice-api/internal/application/validation"
	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
)

type CreateLicenseRequest struct {
	ProductID      string `json:"productID" validate:"required"`
	Type           string `json:"type" validate:"required,oneof=PERMANENT SUBSCRIPTION"`
	ValidationMode string `json:"validationMode" validate:"required,oneof=OFFLINE_SIGNED ONLINE_PERIODIC"`
	ExpiresAt      string `json:"expiresAt,omitempty"`
	MaxActivations int    `json:"maxActivations" validate:"gte=1"`
}

func (r *CreateLicenseRequest) Validate() error {
	if err := validation.ValidateStruct("LICENSE", r); err != nil {
		return err
	}

	switch entity.LicenseType(r.Type) {
	case entity.Permanent:
		if r.ExpiresAt != "" {
			return invalidLicenseField("EXPIRES_AT", "expiresAt is not allowed for PERMANENT licenses")
		}
	case entity.Subscription:
		if r.ExpiresAt == "" {
			return invalidLicenseField("EXPIRES_AT", "expiresAt is required for SUBSCRIPTION licenses")
		}
		expiresAt, err := r.ParseExpiresAt()
		if err != nil {
			return err
		}
		if !expiresAt.After(time.Now().UTC()) {
			return invalidLicenseField("EXPIRES_AT", "expiresAt must be in the future")
		}
	}

	return nil
}

func (r *CreateLicenseRequest) ParseExpiresAt() (*time.Time, error) {
	if r.ExpiresAt == "" {
		return nil, nil
	}
	return parseLicenseExpiration(r.ExpiresAt)
}

type UpdateLicenseRequest struct {
	Type           string `json:"type,omitempty" validate:"omitempty,oneof=PERMANENT SUBSCRIPTION"`
	ValidationMode string `json:"validationMode,omitempty" validate:"omitempty,oneof=OFFLINE_SIGNED ONLINE_PERIODIC"`
	ExpiresAt      string `json:"expiresAt,omitempty"`
	MaxActivations *int   `json:"maxActivations,omitempty" validate:"omitempty,gte=1"`
}

func (r *UpdateLicenseRequest) Validate() error {
	if err := validation.ValidateStruct("LICENSE", r); err != nil {
		return err
	}

	if r.Type == "" && r.ValidationMode == "" && r.ExpiresAt == "" && r.MaxActivations == nil {
		return invalidLicenseField("UPDATE", "at least one editable field is required")
	}
	if r.ExpiresAt != "" {
		if r.Type == string(entity.Permanent) {
			return invalidLicenseField("EXPIRES_AT", "expiresAt is not allowed for PERMANENT licenses")
		}
		if _, err := r.ParseExpiresAt(); err != nil {
			return err
		}
	}

	return nil
}

func (r *UpdateLicenseRequest) ParseExpiresAt() (*time.Time, error) {
	if r.ExpiresAt == "" {
		return nil, nil
	}
	return parseLicenseExpiration(r.ExpiresAt)
}

type LicenseResponse struct {
	ID             string  `json:"id"`
	ProductID      string  `json:"productID"`
	Key            string  `json:"key"`
	Type           string  `json:"type"`
	ValidationMode string  `json:"validationMode"`
	Status         string  `json:"status"`
	ExpiresAt      *string `json:"expiresAt,omitempty"`
	MaxActivations int     `json:"maxActivations"`
	Revision       int     `json:"revision"`
	CreatedAt      string  `json:"createdAt"`
	UpdatedAt      string  `json:"updatedAt"`
}

func NewLicenseResponse(license *entity.License) *LicenseResponse {
	resp := &LicenseResponse{
		ID:             license.ID,
		ProductID:      license.ProductID,
		Key:            license.Key,
		Type:           string(license.Type),
		ValidationMode: string(license.ValidationMode),
		Status:         string(license.Status),
		MaxActivations: license.MaxActivations,
		Revision:       license.Revision,
		CreatedAt:      license.CreatedAt.Format(time.RFC3339Nano),
		UpdatedAt:      license.UpdatedAt.Format(time.RFC3339Nano),
	}

	if license.ExpiresAt != nil {
		expiresAt := license.ExpiresAt.Format(time.RFC3339Nano)
		resp.ExpiresAt = &expiresAt
	}

	return resp
}

type BulkActivationsResponse struct {
	LicenseID string `json:"licenseID"`
	Affected  int    `json:"affected"`
}

func parseLicenseExpiration(value string) (*time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, invalidLicenseField("EXPIRES_AT", "expiresAt must be a valid RFC3339 date")
	}
	return &parsed, nil
}

func invalidLicenseField(field, reason string) error {
	return &domainerror.InvalidFieldError{Entity: "LICENSE", Field: field, Reason: reason}
}
