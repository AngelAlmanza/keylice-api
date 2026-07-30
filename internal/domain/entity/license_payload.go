package entity

import "time"

type LicensePayload struct {
	Version        int            `json:"version"`
	Revision       int            `json:"revision"`
	LicenseID      string         `json:"licenseID"`
	ProductID      string         `json:"productID"`
	ProductCode    string         `json:"productCode"`
	Type           LicenseType    `json:"type"`
	ValidationMode ValidationMode `json:"validationMode"`
	ExpiresAt      *time.Time     `json:"expiresAt,omitempty"`
	MaxActivations int            `json:"maxActivations"`
	IssuedAt       time.Time      `json:"issuedAt"`
	KeyID          string         `json:"kid"`
}
