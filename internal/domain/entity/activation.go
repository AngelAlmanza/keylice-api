package entity

import "time"

type Activation struct {
	ID string

	LicenseID string

	DeviceFingerprint string

	DeviceName string

	ActivatedAt      time.Time
	LastValidationAt time.Time
}
