package main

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
	"keylice-api/internal/infrastructure/api-gateway/handlers"
)

func TestHandleRequestDelegatesToProductHandler(t *testing.T) {
	repo := &mainProductRepo{
		products: map[string]*entity.Product{
			"product-1": {
				ID:        "product-1",
				Name:      "POS",
				Code:      "pos",
				CreatedAt: time.Now().UTC(),
				UpdatedAt: time.Now().UTC(),
			},
		},
	}
	h = handlers.NewProductHandler(services.NewProductService(repo))

	resp, err := handleRequest(context.Background(), events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodGet,
		Path:       "/products/product-1",
	})
	if err != nil {
		t.Fatalf("handleRequest() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want %d; body=%s", resp.StatusCode, http.StatusOK, resp.Body)
	}

	var envelope struct {
		Data dto.ProductResponse `json:"data"`
	}
	if err := json.Unmarshal([]byte(resp.Body), &envelope); err != nil {
		t.Fatalf("failed to decode response %q: %v", resp.Body, err)
	}
	if envelope.Data.ID != "product-1" {
		t.Fatalf("product ID = %q, want %q", envelope.Data.ID, "product-1")
	}
}

type mainProductRepo struct {
	products map[string]*entity.Product
}

func (r *mainProductRepo) Create(ctx context.Context, product *entity.Product) error {
	copy := *product
	r.products[product.ID] = &copy
	return nil
}

func (r *mainProductRepo) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	product, ok := r.products[id]
	if !ok {
		return nil, &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
	}
	copy := *product
	return &copy, nil
}

func (r *mainProductRepo) GetAll(ctx context.Context) ([]entity.Product, error) {
	products := make([]entity.Product, 0, len(r.products))
	for _, product := range r.products {
		products = append(products, *product)
	}
	return products, nil
}

func (r *mainProductRepo) Update(ctx context.Context, product *entity.Product) error {
	if _, ok := r.products[product.ID]; !ok {
		return &domainerror.NotFoundError{Entity: "PRODUCT", ID: product.ID}
	}
	copy := *product
	r.products[product.ID] = &copy
	return nil
}

func (r *mainProductRepo) Delete(ctx context.Context, id string) error {
	if _, ok := r.products[id]; !ok {
		return &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
	}
	delete(r.products, id)
	return nil
}
