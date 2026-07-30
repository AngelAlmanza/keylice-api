package main

import (
	"context"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"keylice-api/internal/application/services"
	"keylice-api/internal/infrastructure/api-gateway/handlers"
	dynamodbRepo "keylice-api/internal/infrastructure/dynamodb"
	"keylice-api/internal/shared/logger"
)

type productHandlerDependencies struct {
	loadAWSConfig func(context.Context) (aws.Config, error)
}

func defaultProductHandlerDependencies() productHandlerDependencies {
	return productHandlerDependencies{
		loadAWSConfig: func(ctx context.Context) (aws.Config, error) {
			return config.LoadDefaultConfig(ctx)
		},
	}
}

func buildProductHandler(ctx context.Context, deps productHandlerDependencies) (*handlers.ProductHandler, error) {
	cfg, err := deps.loadAWSConfig(ctx)
	if err != nil {
		return nil, err
	}

	dbClient := dynamodb.NewFromConfig(cfg)
	productRepo := dynamodbRepo.NewProductRepository(dbClient)
	licenseRepo := dynamodbRepo.NewLicenseRepository(dbClient)
	svc := services.NewProductService(productRepo, licenseRepo)
	return handlers.NewProductHandler(svc), nil
}

func main() {
	logger.Init()
	handler, err := buildProductHandler(context.Background(), defaultProductHandlerDependencies())
	if err != nil {
		logger.Error.Fatalf("unable to initialize product function: %v", err)
	}
	logger.Info.Println("product function initialized")
	lambda.Start(handler.Handle)
}
