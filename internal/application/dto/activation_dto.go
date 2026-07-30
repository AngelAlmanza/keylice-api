package dto

import (
	"time"

	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
)

type ActivateLicenseRequest struct {
	LicenseKey        string `json:"licenseKey"`
	DeviceFingerprint string `json:"deviceFingerprint"`
	DeviceName        string `json:"deviceName"`
}

func (r *ActivateLicenseRequest) Validate() error {
	if r.LicenseKey == "" {
		return &domainerror.InvalidFieldError{Entity: "ACTIVATION", Field: "LICENSE_KEY", Reason: "licenseKey is required"}
	}
	if r.DeviceFingerprint == "" {
		return &domainerror.InvalidFieldError{Entity: "ACTIVATION", Field: "DEVICE_FINGERPRINT", Reason: "deviceFingerprint is required"}
	}
	if r.DeviceName == "" {
		return &domainerror.InvalidFieldError{Entity: "ACTIVATION", Field: "DEVICE_NAME", Reason: "deviceName is required"}
	}
	return nil
}

type ActivationResponse struct {
	ID                string  `json:"id"`
	LicenseID         string  `json:"licenseID"`
	DeviceFingerprint string  `json:"deviceFingerprint"`
	DeviceName        string  `json:"deviceName"`
	Status            string  `json:"status"`
	ActivatedAt       string  `json:"activatedAt"`
	LastValidationAt  string  `json:"lastValidationAt"`
	DeactivatedAt     *string `json:"deactivatedAt,omitempty"`
}

func NewActivationResponse(activation *entity.Activation) *ActivationResponse {
	response := &ActivationResponse{
		ID:                activation.ID,
		LicenseID:         activation.LicenseID,
		DeviceFingerprint: activation.DeviceFingerprint,
		DeviceName:        activation.DeviceName,
		Status:            string(activation.Status),
		ActivatedAt:       activation.ActivatedAt.Format(time.RFC3339Nano),
		LastValidationAt:  activation.LastValidationAt.Format(time.RFC3339Nano),
	}
	if activation.DeactivatedAt != nil {
		deactivatedAt := activation.DeactivatedAt.Format(time.RFC3339Nano)
		response.DeactivatedAt = &deactivatedAt
	}
	return response
}
