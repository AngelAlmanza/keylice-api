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

type LicenseRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewLicenseRepository(client *dynamodb.Client) *LicenseRepository {
	tableName := os.Getenv("KEYLICE_TABLE")
	if tableName == "" {
		tableName = "keylice"
	}
	return &LicenseRepository{
		client:    client,
		tableName: tableName,
	}
}

func licenseToItem(l *entity.License) *DynamoItem {
	return &DynamoItem{
		PK:             fmt.Sprintf("%s#%s", EntityPrefixLicense, l.ID),
		SK:             fmt.Sprintf("%s#%s", EntityPrefixLicense, l.ID),
		Type:           EntityTypeLicense,
		ID:             l.ID,
		ProductID:      l.ProductID,
		Key:            l.Key,
		LicenseType:    string(l.Type),
		ValidationMode: string(l.ValidationMode),
		Status:         string(l.Status),
		ExpiresAt:      l.ExpiresAt,
		MaxActivations: l.MaxActivations,
		Revision:       l.Revision,
		CreatedAt:      l.CreatedAt,
		UpdatedAt:      l.UpdatedAt,
		GSI1PK:         fmt.Sprintf("%s#%s", KeyPrefixLicense, l.Key),
		GSI1SK:         fmt.Sprintf("%s#%s", EntityPrefixLicense, l.ID),
		GSI2PK:         fmt.Sprintf("%s#%s", EntityPrefixProduct, l.ProductID),
		GSI2SK:         fmt.Sprintf("%s#%s", EntityPrefixLicense, l.ID),
	}
}

func itemToLicense(item *DynamoItem) *entity.License {
	return &entity.License{
		ID:             item.ID,
		ProductID:      item.ProductID,
		Key:            item.Key,
		Type:           entity.LicenseType(item.LicenseType),
		ValidationMode: entity.ValidationMode(item.ValidationMode),
		Status:         entity.LicenseStatus(item.Status),
		ExpiresAt:      item.ExpiresAt,
		MaxActivations: item.MaxActivations,
		Revision:       item.Revision,
		CreatedAt:      item.CreatedAt,
		UpdatedAt:      item.UpdatedAt,
	}
}

func (r *LicenseRepository) licenseKey(id string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("%s#%s", EntityPrefixLicense, id)},
		"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("%s#%s", EntityPrefixLicense, id)},
	}
}

func (r *LicenseRepository) Create(ctx context.Context, license *entity.License) error {
	item, err := attributevalue.MarshalMap(licenseToItem(license))
	if err != nil {
		logger.Error.Printf("failed to marshal license: %v", err)
		return fmt.Errorf("marshal license: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			logger.Warn.Printf("license already exists: %s", license.ID)
			return &domainerror.AlreadyExistsError{Entity: "LICENSE", ID: license.ID}
		}
		logger.Error.Printf("failed to create license: %v", err)
		return fmt.Errorf("create license: %w", err)
	}

	logger.Info.Printf("license created: %s (%s)", license.ID, license.Key)
	return nil
}

func (r *LicenseRepository) GetByID(ctx context.Context, id string) (*entity.License, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key:       r.licenseKey(id),
	})
	if err != nil {
		logger.Error.Printf("failed to get license %s: %v", id, err)
		return nil, fmt.Errorf("get license: %w", err)
	}

	if result.Item == nil {
		logger.Warn.Printf("license not found: %s", id)
		return nil, &domainerror.NotFoundError{Entity: "LICENSE", ID: id}
	}

	var item DynamoItem
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		logger.Error.Printf("failed to unmarshal license: %v", err)
		return nil, fmt.Errorf("unmarshal license: %w", err)
	}

	return itemToLicense(&item), nil
}

func (r *LicenseRepository) GetByKey(ctx context.Context, key string) (*entity.License, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("KeyIndex"),
		KeyConditionExpression: aws.String("GSI1PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("%s#%s", KeyPrefixLicense, key)},
		},
		Limit: aws.Int32(1),
	})
	if err != nil {
		logger.Error.Printf("failed to get license by key %s: %v", key, err)
		return nil, fmt.Errorf("get license by key: %w", err)
	}

	if len(result.Items) == 0 {
		logger.Warn.Printf("license not found by key: %s", key)
		return nil, &domainerror.NotFoundError{Entity: "LICENSE", ID: key}
	}

	var item DynamoItem
	if err := attributevalue.UnmarshalMap(result.Items[0], &item); err != nil {
		logger.Error.Printf("failed to unmarshal license: %v", err)
		return nil, fmt.Errorf("unmarshal license: %w", err)
	}

	return itemToLicense(&item), nil
}

func (r *LicenseRepository) GetByProductID(ctx context.Context, productID string) ([]entity.License, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("RelationIndex"),
		KeyConditionExpression: aws.String("GSI2PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("%s#%s", EntityPrefixProduct, productID)},
		},
	})
	if err != nil {
		logger.Error.Printf("failed to query licenses by product %s: %v", productID, err)
		return nil, fmt.Errorf("query licenses by product: %w", err)
	}

	var items []DynamoItem
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		logger.Error.Printf("failed to unmarshal licenses: %v", err)
		return nil, fmt.Errorf("unmarshal licenses: %w", err)
	}

	licenses := make([]entity.License, 0, len(items))
	for i := range items {
		licenses = append(licenses, *itemToLicense(&items[i]))
	}

	logger.Info.Printf("licenses by product %s: %d items", productID, len(licenses))
	return licenses, nil
}

func (r *LicenseRepository) GetAll(ctx context.Context) ([]entity.License, error) {
	result, err := r.client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(r.tableName),
		FilterExpression: aws.String("#type = :type"),
		ExpressionAttributeNames: map[string]string{
			"#type": "Type",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":type": &types.AttributeValueMemberS{Value: EntityTypeLicense},
		},
	})
	if err != nil {
		logger.Error.Printf("failed to scan licenses: %v", err)
		return nil, fmt.Errorf("scan licenses: %w", err)
	}

	var items []DynamoItem
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		logger.Error.Printf("failed to unmarshal licenses: %v", err)
		return nil, fmt.Errorf("unmarshal licenses: %w", err)
	}

	licenses := make([]entity.License, 0, len(items))
	for i := range items {
		licenses = append(licenses, *itemToLicense(&items[i]))
	}

	logger.Info.Printf("licenses listed: %d items", len(licenses))
	return licenses, nil
}

func (r *LicenseRepository) Update(ctx context.Context, license *entity.License) error {
	item, err := attributevalue.MarshalMap(licenseToItem(license))
	if err != nil {
		logger.Error.Printf("failed to marshal license: %v", err)
		return fmt.Errorf("marshal license: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_exists(PK)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			logger.Warn.Printf("license not found for update: %s", license.ID)
			return &domainerror.NotFoundError{Entity: "LICENSE", ID: license.ID}
		}
		logger.Error.Printf("failed to update license: %v", err)
		return fmt.Errorf("update license: %w", err)
	}

	logger.Info.Printf("license updated: %s", license.ID)
	return nil
}

func (r *LicenseRepository) Delete(ctx context.Context, id string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName:           aws.String(r.tableName),
		Key:                 r.licenseKey(id),
		ConditionExpression: aws.String("attribute_exists(PK)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			logger.Warn.Printf("license not found for deletion: %s", id)
			return &domainerror.NotFoundError{Entity: "LICENSE", ID: id}
		}
		logger.Error.Printf("failed to delete license %s: %v", id, err)
		return fmt.Errorf("delete license: %w", err)
	}

	logger.Info.Printf("license deleted: %s", id)
	return nil
}
