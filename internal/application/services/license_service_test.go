package services

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"keylice-api/internal/application/dto"
	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
	"keylice-api/internal/shared/logger"
)

func TestLicenseServiceCreateGeneratesSignedPayload(t *testing.T) {
	fixture := newLicenseServiceFixture()
	fixture.products.products["product-1"] = &entity.Product{ID: "product-1", Code: "pos"}

	result, err := fixture.service.Create(context.Background(), dto.CreateLicenseRequest{
		ProductID:      "product-1",
		Type:           string(entity.Permanent),
		ValidationMode: string(entity.OfflineSigned),
		MaxActivations: 1,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result.Key != "signed-revision-1" || result.Revision != 1 {
		t.Fatalf("created key/revision = %q/%d", result.Key, result.Revision)
	}
	if result.ProductID != "product-1" || result.Status != string(entity.Active) {
		t.Fatalf("created license = %+v", result)
	}
	payload := fixture.signer.lastPayload
	if payload.Version != 1 || payload.Revision != 1 || payload.ProductCode != "pos" || payload.KeyID != "test-key" {
		t.Fatalf("signed payload = %+v", payload)
	}
	if fixture.licenses.licenses[result.ID].Key != result.Key {
		t.Fatal("generated key was not persisted")
	}
}

func TestLicenseServiceCreateRequiresExistingProduct(t *testing.T) {
	fixture := newLicenseServiceFixture()
	_, err := fixture.service.Create(context.Background(), dto.CreateLicenseRequest{
		ProductID:      "missing",
		Type:           string(entity.Permanent),
		ValidationMode: string(entity.OfflineSigned),
		MaxActivations: 1,
	})
	assertServiceDomainCode(t, err, "PRODUCT_NOT_FOUND")
}

func TestLicenseServiceCreateReturnsRepositoryError(t *testing.T) {
	fixture := newLicenseServiceFixture()
	fixture.products.products["product-1"] = &entity.Product{ID: "product-1", Code: "pos"}
	fixture.licenses.createErr = errors.New("dynamodb unavailable")

	_, err := fixture.service.Create(context.Background(), dto.CreateLicenseRequest{
		ProductID: "product-1", Type: string(entity.Permanent),
		ValidationMode: string(entity.OfflineSigned), MaxActivations: 1,
	})
	if !errors.Is(err, fixture.licenses.createErr) {
		t.Fatalf("Create() error = %v, want %v", err, fixture.licenses.createErr)
	}
}

func TestLicenseServiceGetByIDAndKeyMapLicense(t *testing.T) {
	fixture := newLicenseServiceFixtureWithLicense()

	byID, err := fixture.service.GetByID(context.Background(), "license-1")
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	byKey, err := fixture.service.GetByKey(context.Background(), "signed-revision-1")
	if err != nil {
		t.Fatalf("GetByKey() error = %v", err)
	}
	if byID.ID != "license-1" || byKey.ID != byID.ID {
		t.Fatalf("GetByID()/GetByKey() = %+v/%+v", byID, byKey)
	}
}

func TestLicenseServiceGetByIDReturnsNotFound(t *testing.T) {
	fixture := newLicenseServiceFixture()
	_, err := fixture.service.GetByID(context.Background(), "missing")
	assertServiceDomainCode(t, err, "LICENSE_NOT_FOUND")
}

func TestLicenseServiceListsAllAndByProduct(t *testing.T) {
	fixture := newLicenseServiceFixtureWithLicense()
	fixture.licenses.licenses["license-2"] = &entity.License{ID: "license-2", ProductID: "other-product"}

	all, err := fixture.service.GetAll(context.Background())
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	byProduct, err := fixture.service.GetByProductID(context.Background(), "product-1")
	if err != nil {
		t.Fatalf("GetByProductID() error = %v", err)
	}
	if len(all) != 2 || len(byProduct) != 1 || byProduct[0].ID != "license-1" {
		t.Fatalf("GetAll()/GetByProductID() = %d/%+v", len(all), byProduct)
	}
}

func TestLicenseServiceUpdateBlockedByActiveActivation(t *testing.T) {
	fixture := newLicenseServiceFixtureWithLicense()
	fixture.activations.activations["activation-1"] = &entity.Activation{
		ID: "activation-1", LicenseID: "license-1", Status: entity.ActivationActive,
	}
	maxActivations := 2

	_, err := fixture.service.Update(context.Background(), "license-1", dto.UpdateLicenseRequest{MaxActivations: &maxActivations})
	assertServiceDomainCode(t, err, "LICENSE_IN_USE")
	if fixture.licenses.licenses["license-1"].Revision != 1 {
		t.Fatal("blocked update changed the license")
	}
}

func TestLicenseServiceUpdateReturnsNotFound(t *testing.T) {
	fixture := newLicenseServiceFixture()
	maxActivations := 2
	_, err := fixture.service.Update(context.Background(), "missing", dto.UpdateLicenseRequest{MaxActivations: &maxActivations})
	assertServiceDomainCode(t, err, "LICENSE_NOT_FOUND")
}

func TestLicenseServiceUpdateRegeneratesKeyAfterDeactivation(t *testing.T) {
	fixture := newLicenseServiceFixtureWithLicense()
	fixture.activations.activations["activation-1"] = &entity.Activation{
		ID: "activation-1", LicenseID: "license-1", Status: entity.ActivationInactive,
	}
	maxActivations := 3

	result, err := fixture.service.Update(context.Background(), "license-1", dto.UpdateLicenseRequest{MaxActivations: &maxActivations})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if result.Key != "signed-revision-2" || result.Revision != 2 || result.MaxActivations != 3 {
		t.Fatalf("updated license = %+v", result)
	}
	if fixture.signer.lastPayload.Revision != 2 || fixture.signer.lastPayload.MaxActivations != 3 {
		t.Fatalf("updated signed payload = %+v", fixture.signer.lastPayload)
	}
}

func TestLicenseServiceUpdateEnforcesSubscriptionExpiration(t *testing.T) {
	fixture := newLicenseServiceFixtureWithLicense()

	_, err := fixture.service.Update(context.Background(), "license-1", dto.UpdateLicenseRequest{Type: string(entity.Subscription)})
	assertServiceDomainCode(t, err, "LICENSE_EXPIRES_AT_INVALID")
}

func TestLicenseServiceDeactivateAllAllowsUpdateButDeleteStillRequiresRemoval(t *testing.T) {
	fixture := newLicenseServiceFixtureWithLicense()
	fixture.activations.activations["active"] = &entity.Activation{ID: "active", LicenseID: "license-1", Status: entity.ActivationActive}
	fixture.activations.activations["inactive"] = &entity.Activation{ID: "inactive", LicenseID: "license-1", Status: entity.ActivationInactive}

	deactivated, err := fixture.service.DeactivateAll(context.Background(), "license-1")
	if err != nil {
		t.Fatalf("DeactivateAll() error = %v", err)
	}
	if deactivated.Affected != 1 || fixture.activations.activations["active"].Status != entity.ActivationInactive {
		t.Fatalf("deactivation result = %+v, activation = %+v", deactivated, fixture.activations.activations["active"])
	}

	maxActivations := 2
	if _, err := fixture.service.Update(context.Background(), "license-1", dto.UpdateLicenseRequest{MaxActivations: &maxActivations}); err != nil {
		t.Fatalf("Update() after deactivation error = %v", err)
	}
	assertServiceDomainCode(t, fixture.service.Delete(context.Background(), "license-1"), "LICENSE_HAS_ACTIVATIONS")

	deleted, err := fixture.service.DeleteAllActivations(context.Background(), "license-1")
	if err != nil {
		t.Fatalf("DeleteAllActivations() error = %v", err)
	}
	if deleted.Affected != 2 || len(fixture.activations.activations) != 0 {
		t.Fatalf("delete activations result = %+v, remaining = %d", deleted, len(fixture.activations.activations))
	}
	if err := fixture.service.Delete(context.Background(), "license-1"); err != nil {
		t.Fatalf("Delete() after activation removal error = %v", err)
	}
}

func TestLicenseServiceDeleteWithoutActivations(t *testing.T) {
	fixture := newLicenseServiceFixtureWithLicense()
	if err := fixture.service.Delete(context.Background(), "license-1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, ok := fixture.licenses.licenses["license-1"]; ok {
		t.Fatal("Delete() did not remove license")
	}
}

func TestActivationServiceCountsOnlyActiveActivationsAndDeactivatesWithoutDeleting(t *testing.T) {
	licenses := &licenseMemoryRepository{licenses: map[string]*entity.License{
		"license-1": {
			ID: "license-1", Key: "signed-key", Status: entity.Active, Type: entity.Permanent,
			MaxActivations: 1,
		},
	}}
	activations := &licenseActivationMemoryRepository{activations: map[string]*entity.Activation{
		"old": {ID: "old", LicenseID: "license-1", Status: entity.ActivationInactive},
	}}
	service := NewActivationService(activations, licenses)

	created, err := service.Activate(context.Background(), dto.ActivateLicenseRequest{
		LicenseKey: "signed-key", DeviceFingerprint: "fingerprint", DeviceName: "desktop",
	})
	if err != nil {
		t.Fatalf("Activate() error = %v", err)
	}
	if created.Status != string(entity.ActivationActive) {
		t.Fatalf("created activation status = %q", created.Status)
	}
	if err := service.Deactivate(context.Background(), created.ID); err != nil {
		t.Fatalf("Deactivate() error = %v", err)
	}
	if activations.activations[created.ID].Status != entity.ActivationInactive || activations.activations[created.ID].DeactivatedAt == nil {
		t.Fatalf("deactivated activation = %+v", activations.activations[created.ID])
	}
}

type licenseServiceFixture struct {
	service     *LicenseService
	licenses    *licenseMemoryRepository
	products    *licenseProductMemoryRepository
	activations *licenseActivationMemoryRepository
	signer      *capturingLicenseSigner
}

func newLicenseServiceFixture() *licenseServiceFixture {
	logger.Init()
	licenses := &licenseMemoryRepository{licenses: map[string]*entity.License{}}
	products := &licenseProductMemoryRepository{products: map[string]*entity.Product{}}
	activations := &licenseActivationMemoryRepository{activations: map[string]*entity.Activation{}}
	signer := &capturingLicenseSigner{}
	return &licenseServiceFixture{
		service:  NewLicenseService(licenses, products, activations, signer),
		licenses: licenses, products: products, activations: activations, signer: signer,
	}
}

func newLicenseServiceFixtureWithLicense() *licenseServiceFixture {
	fixture := newLicenseServiceFixture()
	now := time.Now().UTC()
	fixture.products.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos", CreatedAt: now, UpdatedAt: now}
	fixture.licenses.licenses["license-1"] = &entity.License{
		ID: "license-1", ProductID: "product-1", Key: "signed-revision-1", Type: entity.Permanent,
		ValidationMode: entity.OfflineSigned, Status: entity.Active, MaxActivations: 1, Revision: 1,
		CreatedAt: now, UpdatedAt: now,
	}
	return fixture
}

type capturingLicenseSigner struct {
	lastPayload entity.LicensePayload
}

func (*capturingLicenseSigner) KeyID() string { return "test-key" }

func (s *capturingLicenseSigner) Sign(payload entity.LicensePayload) (string, error) {
	s.lastPayload = payload
	return fmt.Sprintf("signed-revision-%d", payload.Revision), nil
}

type licenseMemoryRepository struct {
	licenses  map[string]*entity.License
	createErr error
}

func (r *licenseMemoryRepository) Create(_ context.Context, license *entity.License) error {
	if r.createErr != nil {
		return r.createErr
	}
	copy := *license
	r.licenses[license.ID] = &copy
	return nil
}
func (r *licenseMemoryRepository) GetByID(_ context.Context, id string) (*entity.License, error) {
	license, ok := r.licenses[id]
	if !ok {
		return nil, &domainerror.NotFoundError{Entity: "LICENSE", ID: id}
	}
	copy := *license
	return &copy, nil
}
func (r *licenseMemoryRepository) GetByKey(_ context.Context, key string) (*entity.License, error) {
	for _, license := range r.licenses {
		if license.Key == key {
			copy := *license
			return &copy, nil
		}
	}
	return nil, &domainerror.NotFoundError{Entity: "LICENSE", ID: key}
}
func (r *licenseMemoryRepository) GetByProductID(_ context.Context, productID string) ([]entity.License, error) {
	result := []entity.License{}
	for _, license := range r.licenses {
		if license.ProductID == productID {
			result = append(result, *license)
		}
	}
	return result, nil
}
func (r *licenseMemoryRepository) GetAll(context.Context) ([]entity.License, error) {
	result := make([]entity.License, 0, len(r.licenses))
	for _, license := range r.licenses {
		result = append(result, *license)
	}
	return result, nil
}
func (r *licenseMemoryRepository) Update(_ context.Context, license *entity.License) error {
	copy := *license
	r.licenses[license.ID] = &copy
	return nil
}
func (r *licenseMemoryRepository) Delete(_ context.Context, id string) error {
	delete(r.licenses, id)
	return nil
}

type licenseProductMemoryRepository struct {
	products map[string]*entity.Product
}

func (r *licenseProductMemoryRepository) Create(_ context.Context, product *entity.Product) error {
	copy := *product
	r.products[product.ID] = &copy
	return nil
}
func (r *licenseProductMemoryRepository) GetByID(_ context.Context, id string) (*entity.Product, error) {
	product, ok := r.products[id]
	if !ok {
		return nil, &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
	}
	copy := *product
	return &copy, nil
}
func (r *licenseProductMemoryRepository) GetAll(context.Context) ([]entity.Product, error) {
	return nil, nil
}
func (r *licenseProductMemoryRepository) Update(context.Context, *entity.Product) error { return nil }
func (r *licenseProductMemoryRepository) Delete(context.Context, string) error          { return nil }

type licenseActivationMemoryRepository struct {
	activations map[string]*entity.Activation
}

func (r *licenseActivationMemoryRepository) Create(_ context.Context, activation *entity.Activation) error {
	copy := *activation
	r.activations[activation.ID] = &copy
	return nil
}
func (r *licenseActivationMemoryRepository) GetByID(_ context.Context, id string) (*entity.Activation, error) {
	activation, ok := r.activations[id]
	if !ok {
		return nil, &domainerror.NotFoundError{Entity: "ACTIVATION", ID: id}
	}
	copy := *activation
	return &copy, nil
}
func (r *licenseActivationMemoryRepository) GetByLicenseID(_ context.Context, licenseID string) ([]entity.Activation, error) {
	result := []entity.Activation{}
	for _, activation := range r.activations {
		if activation.LicenseID == licenseID {
			result = append(result, *activation)
		}
	}
	return result, nil
}
func (r *licenseActivationMemoryRepository) Update(_ context.Context, activation *entity.Activation) error {
	copy := *activation
	r.activations[activation.ID] = &copy
	return nil
}
func (r *licenseActivationMemoryRepository) Delete(_ context.Context, id string) error {
	delete(r.activations, id)
	return nil
}

func assertServiceDomainCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want %s", code)
	}
	var domainErr domainerror.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code() != code {
		t.Fatalf("error = %T %v, want code %s", err, err, code)
	}
}
