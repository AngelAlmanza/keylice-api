package dynamodb

import "time"

const (
	EntityTypeProduct    = "Product"
	EntityTypeLicense    = "License"
	EntityTypeActivation = "Activation"

	EntityPrefixProduct    = "PRODUCT"
	EntityPrefixLicense    = "LICENSE"
	EntityPrefixActivation = "ACTIVATION"

	KeyPrefixLicense = "KEY"
)

type DynamoItem struct {
	PK   string `dynamodbav:"PK"`
	SK   string `dynamodbav:"SK"`
	Type string `dynamodbav:"Type"`

	GSI1PK string `dynamodbav:"GSI1PK,omitempty"`
	GSI1SK string `dynamodbav:"GSI1SK,omitempty"`
	GSI2PK string `dynamodbav:"GSI2PK,omitempty"`
	GSI2SK string `dynamodbav:"GSI2SK,omitempty"`

	ID          string    `dynamodbav:"ID"`
	Name        string    `dynamodbav:"Name,omitempty"`
	Code        string    `dynamodbav:"Code,omitempty"`
	Description string    `dynamodbav:"Description,omitempty"`
	CreatedAt   time.Time `dynamodbav:"CreatedAt"`
	UpdatedAt   time.Time `dynamodbav:"UpdatedAt"`

	ProductID      string     `dynamodbav:"ProductID,omitempty"`
	LicenseID      string     `dynamodbav:"LicenseID,omitempty"`
	Key            string     `dynamodbav:"Key,omitempty"`
	LicenseType    string     `dynamodbav:"LicenseType,omitempty"`
	ValidationMode string     `dynamodbav:"ValidationMode,omitempty"`
	Status         string     `dynamodbav:"Status,omitempty"`
	ExpiresAt      *time.Time `dynamodbav:"ExpiresAt,omitempty"`
	MaxActivations int        `dynamodbav:"MaxActivations,omitempty"`
	Revision       int        `dynamodbav:"Revision,omitempty"`

	DeviceFingerprint string     `dynamodbav:"DeviceFingerprint,omitempty"`
	DeviceName        string     `dynamodbav:"DeviceName,omitempty"`
	ActivatedAt       time.Time  `dynamodbav:"ActivatedAt,omitempty"`
	LastValidationAt  time.Time  `dynamodbav:"LastValidationAt,omitempty"`
	DeactivatedAt     *time.Time `dynamodbav:"DeactivatedAt,omitempty"`
}
