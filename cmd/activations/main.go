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

type activationHandlerDependencies struct {
	loadAWSConfig func(context.Context) (aws.Config, error)
}

func defaultActivationHandlerDependencies() activationHandlerDependencies {
	return activationHandlerDependencies{
		loadAWSConfig: func(ctx context.Context) (aws.Config, error) {
			return config.LoadDefaultConfig(ctx)
		},
	}
}

func buildActivationHandler(ctx context.Context, deps activationHandlerDependencies) (*handlers.ActivationHandler, error) {
	cfg, err := deps.loadAWSConfig(ctx)
	if err != nil {
		return nil, err
	}

	dbClient := dynamodb.NewFromConfig(cfg)
	licenseRepo := dynamodbRepo.NewLicenseRepository(dbClient)
	activationRepo := dynamodbRepo.NewActivationRepository(dbClient)
	svc := services.NewActivationService(activationRepo, licenseRepo)
	return handlers.NewActivationHandler(svc), nil
}

func main() {
	logger.Init()
	handler, err := buildActivationHandler(context.Background(), defaultActivationHandlerDependencies())
	if err != nil {
		logger.Error.Fatalf("unable to initialize activation function: %v", err)
	}
	logger.Info.Println("activation function initialized")
	lambda.Start(handler.Handle)
}
