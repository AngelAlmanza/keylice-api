package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"keylice-api/internal/application/dto"
	"keylice-api/internal/application/services"
	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
	"keylice-api/internal/shared/logger"
	"keylice-api/internal/shared/response"
)

func TestProductHandlerCreate(t *testing.T) {
	logger.Init()
	handler := newTestProductHandler(newHandlerProductRepo())

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/products",
		Body:       `{"name":"POS","code":"pos","description":"Point of sale"}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("StatusCode = %d, want %d; body=%s", resp.StatusCode, http.StatusCreated, resp.Body)
	}

	var envelope struct {
		Data dto.ProductResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if envelope.Data.ID == "" {
		t.Fatal("created product ID is empty")
	}
	if envelope.Data.Name != "POS" || envelope.Data.Code != "pos" {
		t.Fatalf("created product = %+v", envelope.Data)
	}
}

func TestProductHandlerCreateRejectsInvalidBody(t *testing.T) {
	logger.Init()
	handler := newTestProductHandler(newHandlerProductRepo())

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/products",
		Body:       `{`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	assertErrorResponse(t, resp, http.StatusBadRequest, "VALIDATION_ERROR")
}

func TestProductHandlerCreateRejectsMissingFields(t *testing.T) {
	logger.Init()
	handler := newTestProductHandler(newHandlerProductRepo())

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Path:       "/products",
		Body:       `{"name":"POS"}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	assertErrorResponse(t, resp, http.StatusBadRequest, "PRODUCT_CODE_INVALID")
}

func TestProductHandlerList(t *testing.T) {
	logger.Init()
	repo := newHandlerProductRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	handler := newTestProductHandler(repo)

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodGet,
		Path:       "/products/",
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want %d; body=%s", resp.StatusCode, http.StatusOK, resp.Body)
	}

	var envelope struct {
		Data []dto.ProductResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if len(envelope.Data) != 1 {
		t.Fatalf("products len = %d, want 1", len(envelope.Data))
	}
}

func TestProductHandlerGetByIDReturnsNotFound(t *testing.T) {
	logger.Init()
	handler := newTestProductHandler(newHandlerProductRepo())

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodGet,
		Path:       "/products/missing",
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	assertErrorResponse(t, resp, http.StatusNotFound, "PRODUCT_NOT_FOUND")
}

func TestProductHandlerGetByID(t *testing.T) {
	logger.Init()
	repo := newHandlerProductRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos"}
	handler := newTestProductHandler(repo)

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: http.MethodGet, Path: "/products/product-1"})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, body=%s", resp.StatusCode, resp.Body)
	}
	var envelope struct {
		Data dto.ProductResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if envelope.Data.ID != "product-1" {
		t.Fatalf("response = %+v", envelope.Data)
	}
}

func TestProductHandlerGetWithLicenses(t *testing.T) {
	logger.Init()
	repo := newHandlerProductRepo()
	now := time.Now().UTC()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos", CreatedAt: now, UpdatedAt: now}
	licenseReader := handlerProductLicenseReader{licenses: []entity.License{{ID: "license-1", ProductID: "product-1", CreatedAt: now, UpdatedAt: now}}}
	handler := NewProductHandler(services.NewProductService(repo, licenseReader))

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: http.MethodGet, Path: "/products/product-1/licenses"})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, body=%s", resp.StatusCode, resp.Body)
	}
	var envelope struct {
		Data dto.ProductLicensesResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if envelope.Data.Product.ID != "product-1" || len(envelope.Data.Licenses) != 1 {
		t.Fatalf("response = %+v", envelope.Data)
	}
}

func TestProductHandlerUpdateRejectsEmptyPayload(t *testing.T) {
	logger.Init()
	repo := newHandlerProductRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	handler := newTestProductHandler(repo)

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPatch,
		Path:       "/products/product-1",
		Body:       `{}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	assertErrorResponse(t, resp, http.StatusBadRequest, "PRODUCT_UPDATE_INVALID")
}

func TestProductHandlerUpdate(t *testing.T) {
	logger.Init()
	repo := newHandlerProductRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	handler := newTestProductHandler(repo)

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPatch,
		Path:       "/products/product-1",
		Body:       `{"name":"New POS"}`,
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want %d; body=%s", resp.StatusCode, http.StatusOK, resp.Body)
	}

	var envelope struct {
		Data dto.ProductResponse `json:"data"`
	}
	decodeResponse(t, resp.Body, &envelope)
	if envelope.Data.Name != "New POS" {
		t.Fatalf("updated name = %q, want %q", envelope.Data.Name, "New POS")
	}
}

func TestProductHandlerDelete(t *testing.T) {
	logger.Init()
	repo := newHandlerProductRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos"}
	handler := newTestProductHandler(repo)

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodDelete,
		Path:       "/products/product-1",
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("StatusCode = %d, want %d; body=%s", resp.StatusCode, http.StatusNoContent, resp.Body)
	}
	if resp.Body != "" {
		t.Fatalf("Body = %q, want empty body", resp.Body)
	}
	if _, ok := repo.products["product-1"]; ok {
		t.Fatal("product was not deleted")
	}
}

func TestProductHandlerRouteNotFound(t *testing.T) {
	logger.Init()
	handler := newTestProductHandler(newHandlerProductRepo())

	resp, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPut,
		Path:       "/products/product-1",
	})
	if err != nil {
		t.Fatalf("Handle() error = %v", err)
	}

	assertErrorResponse(t, resp, http.StatusNotFound, "ROUTE_NOT_FOUND")
}

func newTestProductHandler(repo *handlerProductRepo) *ProductHandler {
	return NewProductHandler(services.NewProductService(repo, handlerProductLicenseReader{}))
}

type handlerProductLicenseReader struct {
	licenses []entity.License
}

func (r handlerProductLicenseReader) GetByProductID(context.Context, string) ([]entity.License, error) {
	return r.licenses, nil
}

func decodeResponse(t *testing.T, body string, target interface{}) {
	t.Helper()
	if err := json.Unmarshal([]byte(body), target); err != nil {
		t.Fatalf("failed to decode response body %q: %v", body, err)
	}
}

func assertErrorResponse(t *testing.T, resp events.APIGatewayProxyResponse, wantStatus int, wantCode string) {
	t.Helper()

	if resp.StatusCode != wantStatus {
		t.Fatalf("StatusCode = %d, want %d; body=%s", resp.StatusCode, wantStatus, resp.Body)
	}

	var envelope response.Envelope
	decodeResponse(t, resp.Body, &envelope)
	if envelope.Code != wantCode {
		t.Fatalf("Code = %q, want %q; body=%s", envelope.Code, wantCode, resp.Body)
	}
}

type handlerProductRepo struct {
	products map[string]*entity.Product
}

func newHandlerProductRepo() *handlerProductRepo {
	return &handlerProductRepo{products: make(map[string]*entity.Product)}
}

func (r *handlerProductRepo) Create(ctx context.Context, product *entity.Product) error {
	if _, ok := r.products[product.ID]; ok {
		return &domainerror.AlreadyExistsError{Entity: "PRODUCT", ID: product.ID}
	}
	copy := *product
	r.products[product.ID] = &copy
	return nil
}

func (r *handlerProductRepo) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	product, ok := r.products[id]
	if !ok {
		return nil, &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
	}
	copy := *product
	return &copy, nil
}

func (r *handlerProductRepo) GetAll(ctx context.Context) ([]entity.Product, error) {
	products := make([]entity.Product, 0, len(r.products))
	for _, product := range r.products {
		products = append(products, *product)
	}
	return products, nil
}

func (r *handlerProductRepo) Update(ctx context.Context, product *entity.Product) error {
	if _, ok := r.products[product.ID]; !ok {
		return &domainerror.NotFoundError{Entity: "PRODUCT", ID: product.ID}
	}
	copy := *product
	r.products[product.ID] = &copy
	return nil
}

func (r *handlerProductRepo) Delete(ctx context.Context, id string) error {
	if _, ok := r.products[id]; !ok {
		return &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
	}
	delete(r.products, id)
	return nil
}
