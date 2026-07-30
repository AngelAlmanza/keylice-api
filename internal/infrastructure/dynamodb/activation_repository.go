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

type ActivationRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewActivationRepository(client *dynamodb.Client) *ActivationRepository {
	tableName := os.Getenv("KEYLICE_TABLE")
	if tableName == "" {
		tableName = "keylice"
	}
	return &ActivationRepository{
		client:    client,
		tableName: tableName,
	}
}

func activationToItem(a *entity.Activation) *DynamoItem {
	return &DynamoItem{
		PK:                fmt.Sprintf("%s#%s", EntityPrefixActivation, a.ID),
		SK:                fmt.Sprintf("%s#%s", EntityPrefixActivation, a.ID),
		Type:              EntityTypeActivation,
		ID:                a.ID,
		LicenseID:         a.LicenseID,
		DeviceFingerprint: a.DeviceFingerprint,
		DeviceName:        a.DeviceName,
		Status:            string(a.Status),
		ActivatedAt:       a.ActivatedAt,
		LastValidationAt:  a.LastValidationAt,
		DeactivatedAt:     a.DeactivatedAt,
		CreatedAt:         a.ActivatedAt,
		GSI2PK:            fmt.Sprintf("%s#%s", EntityPrefixLicense, a.LicenseID),
		GSI2SK:            fmt.Sprintf("%s#%s", EntityPrefixActivation, a.ID),
	}
}

func itemToActivation(item *DynamoItem) *entity.Activation {
	status := entity.ActivationStatus(item.Status)
	if status == "" {
		status = entity.ActivationActive
	}
	return &entity.Activation{
		ID:                item.ID,
		LicenseID:         item.LicenseID,
		DeviceFingerprint: item.DeviceFingerprint,
		DeviceName:        item.DeviceName,
		Status:            status,
		ActivatedAt:       item.ActivatedAt,
		LastValidationAt:  item.LastValidationAt,
		DeactivatedAt:     item.DeactivatedAt,
	}
}

func (r *ActivationRepository) Update(ctx context.Context, activation *entity.Activation) error {
	item, err := attributevalue.MarshalMap(activationToItem(activation))
	if err != nil {
		logger.Error.Printf("failed to marshal activation: %v", err)
		return fmt.Errorf("marshal activation: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_exists(PK)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return &domainerror.NotFoundError{Entity: "ACTIVATION", ID: activation.ID}
		}
		return fmt.Errorf("update activation: %w", err)
	}

	logger.Info.Printf("activation updated: %s", activation.ID)
	return nil
}

func (r *ActivationRepository) activationKey(id string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: fmt.Sprintf("%s#%s", EntityPrefixActivation, id)},
		"SK": &types.AttributeValueMemberS{Value: fmt.Sprintf("%s#%s", EntityPrefixActivation, id)},
	}
}

func (r *ActivationRepository) Create(ctx context.Context, activation *entity.Activation) error {
	item, err := attributevalue.MarshalMap(activationToItem(activation))
	if err != nil {
		logger.Error.Printf("failed to marshal activation: %v", err)
		return fmt.Errorf("marshal activation: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			logger.Warn.Printf("activation already exists: %s", activation.ID)
			return &domainerror.AlreadyExistsError{Entity: "ACTIVATION", ID: activation.ID}
		}
		logger.Error.Printf("failed to create activation: %v", err)
		return fmt.Errorf("create activation: %w", err)
	}

	logger.Info.Printf("activation created: %s", activation.ID)
	return nil
}

func (r *ActivationRepository) GetByID(ctx context.Context, id string) (*entity.Activation, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key:       r.activationKey(id),
	})
	if err != nil {
		logger.Error.Printf("failed to get activation %s: %v", id, err)
		return nil, fmt.Errorf("get activation: %w", err)
	}

	if result.Item == nil {
		logger.Warn.Printf("activation not found: %s", id)
		return nil, &domainerror.NotFoundError{Entity: "ACTIVATION", ID: id}
	}

	var item DynamoItem
	if err := attributevalue.UnmarshalMap(result.Item, &item); err != nil {
		logger.Error.Printf("failed to unmarshal activation: %v", err)
		return nil, fmt.Errorf("unmarshal activation: %w", err)
	}

	return itemToActivation(&item), nil
}

func (r *ActivationRepository) GetByLicenseID(ctx context.Context, licenseID string) ([]entity.Activation, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("RelationIndex"),
		KeyConditionExpression: aws.String("GSI2PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("%s#%s", EntityPrefixLicense, licenseID)},
		},
	})
	if err != nil {
		logger.Error.Printf("failed to query activations by license %s: %v", licenseID, err)
		return nil, fmt.Errorf("query activations by license: %w", err)
	}

	var items []DynamoItem
	if err := attributevalue.UnmarshalListOfMaps(result.Items, &items); err != nil {
		logger.Error.Printf("failed to unmarshal activations: %v", err)
		return nil, fmt.Errorf("unmarshal activations: %w", err)
	}

	activations := make([]entity.Activation, 0, len(items))
	for i := range items {
		activations = append(activations, *itemToActivation(&items[i]))
	}

	logger.Info.Printf("activations by license %s: %d items", licenseID, len(activations))
	return activations, nil
}

func (r *ActivationRepository) Delete(ctx context.Context, id string) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName:           aws.String(r.tableName),
		Key:                 r.activationKey(id),
		ConditionExpression: aws.String("attribute_exists(PK)"),
	})
	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			logger.Warn.Printf("activation not found for deletion: %s", id)
			return &domainerror.NotFoundError{Entity: "ACTIVATION", ID: id}
		}
		logger.Error.Printf("failed to delete activation %s: %v", id, err)
		return fmt.Errorf("delete activation: %w", err)
	}

	logger.Info.Printf("activation deleted: %s", id)
	return nil
}
