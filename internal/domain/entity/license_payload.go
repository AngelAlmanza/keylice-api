package entity

import "time"

type LicensePayload struct {
	LicenseID string

	ProductCode string

	DeviceFingerprint string

	ExpiresAt *time.Time

	IssuedAt time.Time
}
