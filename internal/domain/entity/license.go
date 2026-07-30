package entity

import "time"

type License struct {
	ID             string         `json:"id" dynamodbav:"ID"`
	ProductID      string         `json:"productID" dynamodbav:"ProductID"`
	Key            string         `json:"key" dynamodbav:"Key"`
	Type           LicenseType    `json:"type" dynamodbav:"Type"`
	ValidationMode ValidationMode `json:"validationMode" dynamodbav:"ValidationMode"`
	Status         LicenseStatus  `json:"status" dynamodbav:"Status"`
	ExpiresAt      *time.Time     `json:"expiresAt,omitempty" dynamodbav:"ExpiresAt"`
	MaxActivations int            `json:"maxActivations" dynamodbav:"MaxActivations"`
	Revision       int            `json:"revision" dynamodbav:"Revision"`
	CreatedAt      time.Time      `json:"createdAt" dynamodbav:"CreatedAt"`
	UpdatedAt      time.Time      `json:"updatedAt" dynamodbav:"UpdatedAt"`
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
