package dynamodb

import (
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"keylice-api/internal/domain/entity"
)

func TestProductToItem(t *testing.T) {
	now := time.Date(2026, 6, 17, 10, 0, 0, 0, time.UTC)
	product := &entity.Product{
		ID:          "product-1",
		Name:        "POS",
		Code:        "pos",
		Description: "Point of sale",
		CreatedAt:   now,
		UpdatedAt:   now.Add(time.Hour),
	}

	item := productToItem(product)

	if item.PK != "PRODUCT#product-1" {
		t.Fatalf("PK = %q, want %q", item.PK, "PRODUCT#product-1")
	}
	if item.SK != "PRODUCT#product-1" {
		t.Fatalf("SK = %q, want %q", item.SK, "PRODUCT#product-1")
	}
	if item.Type != EntityTypeProduct {
		t.Fatalf("Type = %q, want %q", item.Type, EntityTypeProduct)
	}
	if item.ID != product.ID || item.Name != product.Name || item.Code != product.Code || item.Description != product.Description {
		t.Fatalf("mapped item = %+v, want product fields from %+v", item, product)
	}
}

func TestItemToProduct(t *testing.T) {
	now := time.Date(2026, 6, 17, 10, 0, 0, 0, time.UTC)
	item := &DynamoItem{
		ID:          "product-1",
		Name:        "POS",
		Code:        "pos",
		Description: "Point of sale",
		CreatedAt:   now,
		UpdatedAt:   now.Add(time.Hour),
	}

	product := itemToProduct(item)

	if product.ID != item.ID || product.Name != item.Name || product.Code != item.Code || product.Description != item.Description {
		t.Fatalf("mapped product = %+v, want item fields from %+v", product, item)
	}
	if !product.CreatedAt.Equal(item.CreatedAt) || !product.UpdatedAt.Equal(item.UpdatedAt) {
		t.Fatalf("mapped product timestamps = %s/%s, want %s/%s", product.CreatedAt, product.UpdatedAt, item.CreatedAt, item.UpdatedAt)
	}
}

func TestProductKey(t *testing.T) {
	repo := &ProductRepository{}

	key := repo.productKey("product-1")

	pk, ok := key["PK"].(*types.AttributeValueMemberS)
	if !ok {
		t.Fatalf("PK type = %T, want AttributeValueMemberS", key["PK"])
	}
	if pk.Value != "PRODUCT#product-1" {
		t.Fatalf("PK = %q, want %q", pk.Value, "PRODUCT#product-1")
	}

	sk, ok := key["SK"].(*types.AttributeValueMemberS)
	if !ok {
		t.Fatalf("SK type = %T, want AttributeValueMemberS", key["SK"])
	}
	if sk.Value != "PRODUCT#product-1" {
		t.Fatalf("SK = %q, want %q", sk.Value, "PRODUCT#product-1")
	}
}
