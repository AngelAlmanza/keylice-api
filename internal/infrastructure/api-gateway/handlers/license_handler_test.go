package handlers

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"keylice-api/internal/application/dto"
	"keylice-api/internal/application/services"
	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
	"keylice-api/internal/shared/logger"
)

func TestLicenseHandlerCreateGeneratesKeyInBackend(t *testing.T) {
	handler, repos := newLicenseHandlerFixture()
	repos.products.items["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos"}

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/licenses",
		Body:       `{"productID":"product-1","type":"PERMANENT","validationMode":"OFFLINE_SIGNED","maxActivations":1}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("StatusCode = %d, body=%s", resp.StatusCode, resp.Body)
	}
	var envelope struct {
		Data dto.LicenseResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if envelope.Data.Key != "backend-signed-1" {
		t.Fatalf("license key = %q", envelope.Data.Key)
	}
}

func TestLicenseHandlerCreateRejectsClientProvidedKey(t *testing.T) {
	handler, repos := newLicenseHandlerFixture()
	repos.products.items["product-1"] = &entity.Product{ID: "product-1", Code: "pos"}

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/licenses",
		Body:       `{"productID":"product-1","key":"client-value","type":"PERMANENT","validationMode":"OFFLINE_SIGNED","maxActivations":1}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	assertErrorResponse(t, resp, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestLicenseHandlerCreateRejectsInvalidBody(t *testing.T) {
	handler, _ := newLicenseHandlerFixture()
	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost, Path: "/licenses", Body: `{`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	assertErrorResponse(t, resp, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestLicenseHandlerCreateRejectsMissingFields(t *testing.T) {
	handler, _ := newLicenseHandlerFixture()
	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost, Path: "/licenses", Body: `{}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	assertErrorResponse(t, resp, http.StatusBadRequest, "LICENSE_PRODUCT_ID_INVALID")
}

func TestLicenseHandlerList(t *testing.T) {
	handler, repos := newLicenseHandlerFixture()
	now := time.Now().UTC()
	repos.licenses.items["license-1"] = &entity.License{ID: "license-1", ProductID: "product-1", CreatedAt: now, UpdatedAt: now}
	repos.licenses.items["license-2"] = &entity.License{ID: "license-2", ProductID: "product-2", CreatedAt: now, UpdatedAt: now}

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: http.MethodGet, Path: "/licenses"})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, body=%s", resp.StatusCode, resp.Body)
	}
	var envelope struct {
		Data []dto.LicenseResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if len(envelope.Data) != 2 {
		t.Fatalf("licenses len = %d, want 2", len(envelope.Data))
	}
}

func TestLicenseHandlerGetByID(t *testing.T) {
	handler, repos := newLicenseHandlerFixture()
	now := time.Now().UTC()
	repos.licenses.items["license-1"] = &entity.License{ID: "license-1", ProductID: "product-1", CreatedAt: now, UpdatedAt: now}

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: http.MethodGet, Path: "/licenses/license-1"})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, body=%s", resp.StatusCode, resp.Body)
	}
	var envelope struct {
		Data dto.LicenseResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if envelope.Data.ID != "license-1" {
		t.Fatalf("response = %+v", envelope.Data)
	}
}

func TestLicenseHandlerGetByIDReturnsNotFound(t *testing.T) {
	handler, _ := newLicenseHandlerFixture()
	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: http.MethodGet, Path: "/licenses/missing"})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	assertErrorResponse(t, resp, http.StatusNotFound, "LICENSE_NOT_FOUND")
}

func TestLicenseHandlerGetsLicenseByQueryParameter(t *testing.T) {
	handler, repos := newLicenseHandlerFixture()
	now := time.Now().UTC()
	repos.licenses.items["license-1"] = &entity.License{ID: "license-1", ProductID: "product-1", Key: "signed-key", CreatedAt: now, UpdatedAt: now}

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodGet,
		Path:       "/licenses",
		QueryStringParameters: map[string]string{
			"key": "signed-key",
		},
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, body=%s", resp.StatusCode, resp.Body)
	}
	var envelope struct {
		Data dto.LicenseResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if envelope.Data.ID != "license-1" {
		t.Fatalf("response = %+v", envelope.Data)
	}
}

func TestLicenseHandlerRejectsCombinedListFilters(t *testing.T) {
	handler, _ := newLicenseHandlerFixture()
	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodGet,
		Path:       "/licenses",
		QueryStringParameters: map[string]string{
			"key": "signed-key", "productID": "product-1",
		},
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	assertErrorResponse(t, resp, http.StatusBadRequest, "LICENSE_FILTER_INVALID")
}

func TestLicenseHandlerBulkActivationRoutes(t *testing.T) {
	handler, repos := newLicenseHandlerFixture()
	now := time.Now().UTC()
	repos.licenses.items["license-1"] = &entity.License{ID: "license-1", ProductID: "product-1", CreatedAt: now, UpdatedAt: now}
	repos.activations.items["activation-1"] = &entity.Activation{ID: "activation-1", LicenseID: "license-1", Status: entity.ActivationActive}

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: http.MethodPatch, Path: "/licenses/license-1/activations/deactivate"})
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("deactivate response/error = %+v/%v", resp, err)
	}
	if repos.activations.items["activation-1"].Status != entity.ActivationInactive {
		t.Fatal("activation was not deactivated")
	}

	resp, err = handler.Handle(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: http.MethodDelete, Path: "/licenses/license-1/activations"})
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("delete response/error = %+v/%v", resp, err)
	}
	if len(repos.activations.items) != 0 {
		t.Fatal("activations were not deleted")
	}
}

func TestLicenseHandlerUpdateRejectsEmptyPayload(t *testing.T) {
	handler, repos := newLicenseHandlerFixture()
	now := time.Now().UTC()
	repos.licenses.items["license-1"] = &entity.License{ID: "license-1", ProductID: "product-1", Type: entity.Permanent, MaxActivations: 1, CreatedAt: now, UpdatedAt: now}

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPatch, Path: "/licenses/license-1", Body: `{}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	assertErrorResponse(t, resp, http.StatusBadRequest, "LICENSE_UPDATE_INVALID")
}

func TestLicenseHandlerUpdate(t *testing.T) {
	handler, repos := newLicenseHandlerFixture()
	now := time.Now().UTC()
	repos.products.items["product-1"] = &entity.Product{ID: "product-1", Code: "pos"}
	repos.licenses.items["license-1"] = &entity.License{
		ID: "license-1", ProductID: "product-1", Key: "backend-signed-1",
		Type: entity.Permanent, ValidationMode: entity.OfflineSigned, Status: entity.Active,
		MaxActivations: 1, Revision: 1, CreatedAt: now, UpdatedAt: now,
	}

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPatch, Path: "/licenses/license-1", Body: `{"maxActivations":2}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, body=%s", resp.StatusCode, resp.Body)
	}
	var envelope struct {
		Data dto.LicenseResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if envelope.Data.MaxActivations != 2 || envelope.Data.Revision != 2 {
		t.Fatalf("response = %+v", envelope.Data)
	}
}

func TestLicenseHandlerDelete(t *testing.T) {
	handler, repos := newLicenseHandlerFixture()
	repos.licenses.items["license-1"] = &entity.License{ID: "license-1"}

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: http.MethodDelete, Path: "/licenses/license-1"})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusNoContent || resp.Body != "" {
		t.Fatalf("response = %+v", resp)
	}
	if _, ok := repos.licenses.items["license-1"]; ok {
		t.Fatal("license was not deleted")
	}
}

func TestLicenseHandlerRouteNotFound(t *testing.T) {
	handler, _ := newLicenseHandlerFixture()
	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: http.MethodPut, Path: "/licenses/license-1"})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	assertErrorResponse(t, resp, http.StatusNotFound, "ROUTE_NOT_FOUND")
}

type licenseHandlerRepositories struct {
	licenses    *handlerLicenseRepository
	products    *handlerLicenseProductRepository
	activations *handlerLicenseActivationRepository
}

func newLicenseHandlerFixture() (*LicenseHandler, *licenseHandlerRepositories) {
	logger.Init()
	repos := &licenseHandlerRepositories{
		licenses:    &handlerLicenseRepository{items: map[string]*entity.License{}},
		products:    &handlerLicenseProductRepository{items: map[string]*entity.Product{}},
		activations: &handlerLicenseActivationRepository{items: map[string]*entity.Activation{}},
	}
	service := services.NewLicenseService(repos.licenses, repos.products, repos.activations, handlerLicenseSigner{})
	return NewLicenseHandler(service), repos
}

type handlerLicenseSigner struct{}

func (handlerLicenseSigner) KeyID() string { return "handler-key" }
func (handlerLicenseSigner) Sign(payload entity.LicensePayload) (string, error) {
	return fmt.Sprintf("backend-signed-%d", payload.Revision), nil
}

type handlerLicenseRepository struct {
	items map[string]*entity.License
}

func (r *handlerLicenseRepository) Create(_ context.Context, value *entity.License) error {
	copy := *value
	r.items[value.ID] = &copy
	return nil
}
func (r *handlerLicenseRepository) GetByID(_ context.Context, id string) (*entity.License, error) {
	value, ok := r.items[id]
	if !ok {
		return nil, &domainerror.NotFoundError{Entity: "LICENSE", ID: id}
	}
	copy := *value
	return &copy, nil
}
func (r *handlerLicenseRepository) GetByKey(_ context.Context, key string) (*entity.License, error) {
	for _, value := range r.items {
		if value.Key == key {
			copy := *value
			return &copy, nil
		}
	}
	return nil, &domainerror.NotFoundError{Entity: "LICENSE", ID: key}
}
func (r *handlerLicenseRepository) GetByProductID(_ context.Context, productID string) ([]entity.License, error) {
	values := []entity.License{}
	for _, value := range r.items {
		if value.ProductID == productID {
			values = append(values, *value)
		}
	}
	return values, nil
}
func (r *handlerLicenseRepository) GetAll(context.Context) ([]entity.License, error) {
	values := make([]entity.License, 0, len(r.items))
	for _, value := range r.items {
		values = append(values, *value)
	}
	return values, nil
}
func (r *handlerLicenseRepository) Update(_ context.Context, value *entity.License) error {
	copy := *value
	r.items[value.ID] = &copy
	return nil
}
func (r *handlerLicenseRepository) Delete(_ context.Context, id string) error {
	delete(r.items, id)
	return nil
}

type handlerLicenseProductRepository struct {
	items map[string]*entity.Product
}

func (r *handlerLicenseProductRepository) Create(_ context.Context, value *entity.Product) error {
	copy := *value
	r.items[value.ID] = &copy
	return nil
}
func (r *handlerLicenseProductRepository) GetByID(_ context.Context, id string) (*entity.Product, error) {
	value, ok := r.items[id]
	if !ok {
		return nil, &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
	}
	copy := *value
	return &copy, nil
}
func (*handlerLicenseProductRepository) GetAll(context.Context) ([]entity.Product, error) {
	return nil, nil
}
func (*handlerLicenseProductRepository) Update(context.Context, *entity.Product) error { return nil }
func (*handlerLicenseProductRepository) Delete(context.Context, string) error          { return nil }

type handlerLicenseActivationRepository struct {
	items map[string]*entity.Activation
}

func (r *handlerLicenseActivationRepository) Create(_ context.Context, value *entity.Activation) error {
	copy := *value
	r.items[value.ID] = &copy
	return nil
}
func (r *handlerLicenseActivationRepository) GetByID(_ context.Context, id string) (*entity.Activation, error) {
	value, ok := r.items[id]
	if !ok {
		return nil, &domainerror.NotFoundError{Entity: "ACTIVATION", ID: id}
	}
	copy := *value
	return &copy, nil
}
func (r *handlerLicenseActivationRepository) GetByLicenseID(_ context.Context, licenseID string) ([]entity.Activation, error) {
	values := []entity.Activation{}
	for _, value := range r.items {
		if value.LicenseID == licenseID {
			values = append(values, *value)
		}
	}
	return values, nil
}
func (r *handlerLicenseActivationRepository) Update(_ context.Context, value *entity.Activation) error {
	copy := *value
	r.items[value.ID] = &copy
	return nil
}
func (r *handlerLicenseActivationRepository) Delete(_ context.Context, id string) error {
	delete(r.items, id)
	return nil
}
