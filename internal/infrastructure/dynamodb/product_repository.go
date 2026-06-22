package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"keylice-api/internal/domain/entity"
	domainerror "keylice-api/internal/domain/error"
	"keylice-api/internal/shared/logger"
)

type ProductRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewProductRepository(client *dynamodb.Client) *ProductRepository {
	tableName := os.Getenv("KEYLICE_TABLE")
	if tableName == "" {
		tableName = "keylice"
	}
	return &ProductRepository{
		client:    client,
		tableName: tableName,
	}
}

func productToItem(p *entity.Product) *DynamoItem {
	return &DynamoItem{
		PK:          fmt.Sprintf("%s#%s", EntityPrefixProduct, p.ID),
		SK:          fmt.Sprintf("%s#%s", EntityPrefixProduct, p.ID),
		Type:        EntityTypeProduct,
		ID:          p.ID,
		Name:        p.Name,
		Code:        p.Code,
		Description: p.Description,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func itemToProduct(item *DynamoItem) *entity.Product {
	return &entity.Product{
		ID:          item.ID,
		Name:        item.Name,
		Code:        item.Code,
		Description: item.Description,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}

func (r *ProductRepository) productKey(id string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("%s#%s", EntityPrefixProduct, id)},
		"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("%s#%s", EntityPrefixProduct, id)},
	}
}

func (r *ProductRepository) Create(ctx context.Context, product *entity.Product) error {
	item, err := attributevalue.MarshalMap(productToItem(product))
	if err != nil {
		logger.Error.Printf("failed to marshal product: %v", err)
		return fmt.Errorf("marshal product: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			logger.Warn.Printf("product already exists: %s", product.ID)
			return &domainerror.AlreadyExistsError{Entity: "PRODUCT", ID: product.ID}
		}
		logger.Error.Printf("failed to create product: %v", err)
		return fmt.Errorf("create product: %w", err)
	}

	logger.Info.Printf("product created: %s (%s)", product.ID, product.Code)
	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key:       r.productKey(id),
	})
	if err != nil {
		logger.Error.Printf("failed to get product %s: %v", id, err)
		return nil, fmt.Errorf("get product: %w", err)
	}

	if result.Item == nil {
		logger.Warn.Printf("product not found: %s", id)
		return nil, &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
	}

	var item DynamoItem
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		logger.Error.Printf("failed to unmarshal product: %v", err)
		return nil, fmt.Errorf("unmarshal product: %w", err)
	}

	return itemToProduct(&item), nil
}

func (r *ProductRepository) GetAll(ctx context.Context) ([]entity.Product, error) {
	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tableName),
		FilterExpression: aws.String("#type = :type"),
		ExpressionAttributeNames: map[string]string{
			"#type": "Type",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":type": &types.AttributeValueMemberS{Value: EntityTypeProduct},
		},
	})
	if err != nil {
		logger.Error.Printf("failed to scan products: %v", err)
		return nil, fmt.Errorf("scan products: %w", err)
	}

	var items []DynamoItem
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		logger.Error.Printf("failed to unmarshal products: %v", err)
		return nil, fmt.Errorf("unmarshal products: %w", err)
	}

	products := make([]entity.Product, 0, len(items))
	for i := range items {
		products = append(products, *itemToProduct(&items[i]))
	}

	logger.Info.Printf("products listed: %d items", len(products))
	return products, nil
}

func (r *ProductRepository) Update(ctx context.Context, product *entity.Product) error {
	item, err := attributevalue.MarshalMap(productToItem(product))
	if err != nil {
		logger.Error.Printf("failed to marshal product: %v", err)
		return fmt.Errorf("marshal product: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_exists(PK)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			logger.Warn.Printf("product not found for update: %s", product.ID)
			return &domainerror.NotFoundError{Entity: "PRODUCT", ID: product.ID}
		}
		logger.Error.Printf("failed to update product: %v", err)
		return fmt.Errorf("update product: %w", err)
	}

	logger.Info.Printf("product updated: %s", product.ID)
	return nil
}

func (r *ProductRepository) Delete(ctx context.Context, id string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName:           aws.String(r.tableName),
		Key:                 r.productKey(id),
		ConditionExpression: aws.String("attribute_exists(PK)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			logger.Warn.Printf("product not found for deletion: %s", id)
			return &domainerror.NotFoundError{Entity: "PRODUCT", ID: id}
		}
		logger.Error.Printf("failed to delete product %s: %v", id, err)
		return fmt.Errorf("delete product: %w", err)
	}

	logger.Info.Printf("product deleted: %s", id)
	return nil
}
