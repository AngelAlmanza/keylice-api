package entity

import "time"

type License struct {
	ID string

	ProductID string

	Key string

	Type LicenseType

	ValidationMode ValidationMode

	Status LicenseStatus

	ExpiresAt *time.Time

	MaxActivations int

	CreatedAt time.Time
	UpdatedAt time.Time
}

type LicenseType string

const (
	Permanent    LicenseType = "PERMANENT"
	Subscription LicenseType = "SUBSCRIPTION"
)

type ValidationMode string

const (
	OfflineSigned ValidationMode = "OFFLINE_SIGNED"

	OnlinePeriodic ValidationMode = "ONLINE_PERIODIC"
)

type LicenseStatus string

const (
	Active  LicenseStatus = "ACTIVE"
	Revoked LicenseStatus = "REVOKED"
)
