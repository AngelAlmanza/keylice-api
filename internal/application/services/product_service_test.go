package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"keylice-api/internal/application/dto"
	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
	"keylice-api/internal/shared/logger"
)

func TestProductServiceCreatePersistsProduct(t *testing.T) {
	logger.Init()
	repo := newProductMemoryRepo()
	svc := NewProductService(repo, emptyProductLicenseReader{})

	got, err := svc.Create(context.Background(), dto.CreateProductRequest{
		Name:        "POS",
		Code:        "pos",
		Description: "Point of sale",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if got.ID == "" {
		t.Fatal("Create() ID is empty")
	}
	if got.Name != "POS" || got.Code != "pos" || got.Description != "Point of sale" {
		t.Fatalf("Create() response = %+v", got)
	}

	saved := repo.products[got.ID]
	if saved == nil {
		t.Fatalf("repo does not contain created product %q", got.ID)
	}
	if saved.CreatedAt.IsZero() || saved.UpdatedAt.IsZero() {
		t.Fatalf("saved timestamps were not set: %+v", saved)
	}
	if !saved.CreatedAt.Equal(saved.UpdatedAt) {
		t.Fatalf("created and updated timestamps differ on create: %s != %s", saved.CreatedAt, saved.UpdatedAt)
	}
}

func TestProductServiceCreateReturnsRepositoryError(t *testing.T) {
	logger.Init()
	repo := newProductMemoryRepo()
	repo.createErr = errors.New("dynamodb unavailable")
	svc := NewProductService(repo, emptyProductLicenseReader{})

	_, err := svc.Create(context.Background(), dto.CreateProductRequest{Name: "POS", Code: "pos"})
	if !errors.Is(err, repo.createErr) {
		t.Fatalf("Create() error = %v, want %v", err, repo.createErr)
	}
}

func TestProductServiceGetAllMapsProducts(t *testing.T) {
	repo := newProductMemoryRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	repo.products["product-2"] = &entity.Product{ID: "product-2", Name: "Gym", Code: "gym", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	svc := NewProductService(repo, emptyProductLicenseReader{})

	got, err := svc.GetAll(context.Background())
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("GetAll() len = %d, want 2", len(got))
	}
}

func TestProductServiceGetByIDMapsProduct(t *testing.T) {
	repo := newProductMemoryRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos"}
	svc := NewProductService(repo, emptyProductLicenseReader{})

	result, err := svc.GetByID(context.Background(), "product-1")
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if result.ID != "product-1" || result.Name != "POS" || result.Code != "pos" {
		t.Fatalf("GetByID() result = %+v", result)
	}
}

func TestProductServiceGetsProductWithLicenses(t *testing.T) {
	repo := newProductMemoryRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos"}
	licenses := fixedProductLicenseReader{licenses: []entity.License{{ID: "license-1", ProductID: "product-1"}}}
	svc := NewProductService(repo, licenses)

	result, err := svc.GetWithLicenses(context.Background(), "product-1")
	if err != nil {
		t.Fatalf("GetWithLicenses() error = %v", err)
	}
	if result.Product.ID != "product-1" || len(result.Licenses) != 1 || result.Licenses[0].ID != "license-1" {
		t.Fatalf("result = %+v", result)
	}
}

func TestProductServiceUpdateAppliesNonEmptyFields(t *testing.T) {
	logger.Init()
	createdAt := time.Date(2026, 6, 17, 10, 0, 0, 0, time.UTC)
	repo := newProductMemoryRepo()
	repo.products["product-1"] = &entity.Product{
		ID:          "product-1",
		Name:        "POS",
		Code:        "pos",
		Description: "Point of sale",
		CreatedAt:   createdAt,
		UpdatedAt:   createdAt,
	}
	svc := NewProductService(repo, emptyProductLicenseReader{})

	got, err := svc.Update(context.Background(), "product-1", dto.UpdateProductRequest{
		Name: "New POS",
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if got.Name != "New POS" {
		t.Fatalf("Update() Name = %q, want %q", got.Name, "New POS")
	}
	if got.Code != "pos" || got.Description != "Point of sale" {
		t.Fatalf("Update() changed fields unexpectedly: %+v", got)
	}
	if repo.products["product-1"].UpdatedAt.Equal(createdAt) {
		t.Fatal("Update() did not refresh UpdatedAt")
	}
}

func TestProductServiceUpdateReturnsNotFound(t *testing.T) {
	logger.Init()
	repo := newProductMemoryRepo()
	svc := NewProductService(repo, emptyProductLicenseReader{})

	_, err := svc.Update(context.Background(), "missing", dto.UpdateProductRequest{Name: "POS"})
	if err == nil {
		t.Fatal("Update() error = nil, want not found")
	}

	var notFound *domainerror.NotFoundError
	if !errors.As(err, &notFound) {
		t.Fatalf("Update() error = %T, want NotFoundError", err)
	}
}

func TestProductServiceBlocksCodeChangeAndDeleteWhenLicensesExist(t *testing.T) {
	repo := newProductMemoryRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1", Name: "POS", Code: "pos"}
	licenses := fixedProductLicenseReader{licenses: []entity.License{{ID: "license-1", ProductID: "product-1"}}}
	svc := NewProductService(repo, licenses)

	_, err := svc.Update(context.Background(), "product-1", dto.UpdateProductRequest{Code: "new-pos"})
	assertServiceDomainCode(t, err, "PRODUCT_HAS_LICENSES")
	if repo.products["product-1"].Code != "pos" {
		t.Fatal("blocked update changed product code")
	}

	err = svc.Delete(context.Background(), "product-1")
	assertServiceDomainCode(t, err, "PRODUCT_HAS_LICENSES")
	if _, ok := repo.products["product-1"]; !ok {
		t.Fatal("blocked delete removed product")
	}
}

func TestProductServiceDeleteDelegatesToRepository(t *testing.T) {
	logger.Init()
	repo := newProductMemoryRepo()
	repo.products["product-1"] = &entity.Product{ID: "product-1"}
	svc := NewProductService(repo, emptyProductLicenseReader{})

	if err := svc.Delete(context.Background(), "product-1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, ok := repo.products["product-1"]; ok {
		t.Fatal("Delete() did not remove product")
	}
}

type productMemoryRepo struct {
	products  map[string]*entity.Product
	createErr error
}

type emptyProductLicenseReader struct{}

func (emptyProductLicenseReader) GetByProductID(context.Context, string) ([]entity.License, error) {
	return []entity.License{}, nil
}

type fixedProductLicenseReader struct {
	licenses []entity.License
}

func (r fixedProductLicenseReader) GetByProductID(context.Context, string) ([]entity.License, error) {
	return r.licenses, nil
}

func newProductMemoryRepo() *productMemoryRepo {
	return &productMemoryRepo{products: make(map[string]*entity.Product)}
}

func (r *productMemoryRepo) Create(ctx context.Context, product *entity.Product) error {
	if r.createErr != nil {
		return r.createErr
	}
	copy := *product
	r.products[product.ID] = &copy
	return nil
}

func (r *productMemoryRepo) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	product, ok := r.products[id]
	if !ok {
		return nil, &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
	}
	copy := *product
	return &copy, nil
}

func (r *productMemoryRepo) GetAll(ctx context.Context) ([]entity.Product, error) {
	products := make([]entity.Product, 0, len(r.products))
	for _, product := range r.products {
		products = append(products, *product)
	}
	return products, nil
}

func (r *productMemoryRepo) Update(ctx context.Context, product *entity.Product) error {
	if _, ok := r.products[product.ID]; !ok {
		return &domainerror.NotFoundError{Entity: "PRODUCT", ID: product.ID}
	}
	copy := *product
	r.products[product.ID] = &copy
	return nil
}

func (r *productMemoryRepo) Delete(ctx context.Context, id string) error {
	if _, ok := r.products[id]; !ok {
		return &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
	}
	delete(r.products, id)
	return nil
}
