package entity

import "time"

type Activation struct {
	ID                string           `json:"id" dynamodbav:"ID"`
	LicenseID         string           `json:"licenseID" dynamodbav:"LicenseID"`
	DeviceFingerprint string           `json:"deviceFingerprint" dynamodbav:"DeviceFingerprint"`
	DeviceName        string           `json:"deviceName" dynamodbav:"DeviceName"`
	Status            ActivationStatus `json:"status" dynamodbav:"Status"`
	ActivatedAt       time.Time        `json:"activatedAt" dynamodbav:"ActivatedAt"`
	LastValidationAt  time.Time        `json:"lastValidationAt" dynamodbav:"LastValidationAt"`
	DeactivatedAt     *time.Time       `json:"deactivatedAt,omitempty" dynamodbav:"DeactivatedAt"`
}

type ActivationStatus string

const (
	ActivationActive   ActivationStatus = "ACTIVE"
	ActivationInactive ActivationStatus = "INACTIVE"
)
