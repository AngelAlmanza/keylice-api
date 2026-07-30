package dynamodb

import (
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"keylice-api/internal/domain/entity"
)

func TestLicenseToItem(t *testing.T) {
	now := time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)
	license := &entity.License{
		ID: "license-1", ProductID: "product-1", Key: "signed.payload.signature",
		Type: entity.Permanent, ValidationMode: entity.OfflineSigned, Status: entity.Active,
		MaxActivations: 2, Revision: 3, CreatedAt: now, UpdatedAt: now,
	}

	item := licenseToItem(license)
	if item.PK != "LICENSE#license-1" || item.GSI1PK != "KEY#signed.payload.signature" || item.GSI2PK != "PRODUCT#product-1" {
		t.Fatalf("license indexes = PK:%q GSI1PK:%q GSI2PK:%q", item.PK, item.GSI1PK, item.GSI2PK)
	}
	if item.Revision != 3 {
		t.Fatalf("item revision = %d", item.Revision)
	}

}

func TestItemToLicense(t *testing.T) {
	now := time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)
	expiresAt := now.Add(30 * 24 * time.Hour)
	item := &DynamoItem{
		ID: "license-1", ProductID: "product-1", Key: "signed.payload.signature",
		LicenseType: string(entity.Subscription), ValidationMode: string(entity.OnlinePeriodic), Status: string(entity.Active),
		ExpiresAt: &expiresAt, MaxActivations: 2, Revision: 3, CreatedAt: now, UpdatedAt: now.Add(time.Hour),
	}

	license := itemToLicense(item)
	if license.ID != item.ID || license.ProductID != item.ProductID || license.Key != item.Key {
		t.Fatalf("mapped license identity = %+v", license)
	}
	if license.Type != entity.Subscription || license.ValidationMode != entity.OnlinePeriodic || license.Status != entity.Active {
		t.Fatalf("mapped license configuration = %+v", license)
	}
	if license.ExpiresAt == nil || !license.ExpiresAt.Equal(expiresAt) || license.MaxActivations != 2 || license.Revision != 3 {
		t.Fatalf("mapped license limits = %+v", license)
	}
	if !license.CreatedAt.Equal(item.CreatedAt) || !license.UpdatedAt.Equal(item.UpdatedAt) {
		t.Fatalf("mapped license timestamps = %s/%s", license.CreatedAt, license.UpdatedAt)
	}
}

func TestLicenseKey(t *testing.T) {
	repo := &LicenseRepository{}
	key := repo.licenseKey("license-1")

	pk, ok := key["PK"].(*types.AttributeValueMemberS)
	if !ok || pk.Value != "LICENSE#license-1" {
		t.Fatalf("PK = %#v", key["PK"])
	}
	sk, ok := key["SK"].(*types.AttributeValueMemberS)
	if !ok || sk.Value != "LICENSE#license-1" {
		t.Fatalf("SK = %#v", key["SK"])
	}
}

func TestActivationItemMappingPreservesDeactivationState(t *testing.T) {
	now := time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)
	activation := &entity.Activation{
		ID: "activation-1", LicenseID: "license-1", Status: entity.ActivationInactive,
		ActivatedAt: now.Add(-time.Hour), LastValidationAt: now.Add(-time.Minute), DeactivatedAt: &now,
	}

	item := activationToItem(activation)
	mapped := itemToActivation(item)
	if mapped.Status != entity.ActivationInactive || mapped.DeactivatedAt == nil || !mapped.DeactivatedAt.Equal(now) {
		t.Fatalf("mapped activation = %+v", mapped)
	}
}

func TestLegacyActivationWithoutStatusIsActive(t *testing.T) {
	mapped := itemToActivation(&DynamoItem{ID: "activation-1"})
	if mapped.Status != entity.ActivationActive {
		t.Fatalf("legacy status = %q", mapped.Status)
	}
}
