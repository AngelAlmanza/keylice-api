package main

import (
	"context"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	"keylice-api/internal/application/services"
	domainservice "keylice-api/internal/domain/service"
	"keylice-api/internal/infrastructure/api-gateway/handlers"
	dynamodbRepo "keylice-api/internal/infrastructure/dynamodb"
	"keylice-api/internal/infrastructure/signing"
	"keylice-api/internal/shared/logger"
)

type licenseHandlerDependencies struct {
	loadAWSConfig     func(context.Context) (aws.Config, error)
	loadLicenseSigner func(context.Context, aws.Config, string) (domainservice.LicenseSigner, error)
}

func defaultLicenseHandlerDependencies() licenseHandlerDependencies {
	return licenseHandlerDependencies{
		loadAWSConfig: func(ctx context.Context) (aws.Config, error) {
			return config.LoadDefaultConfig(ctx)
		},
		loadLicenseSigner: func(ctx context.Context, cfg aws.Config, secretARN string) (domainservice.LicenseSigner, error) {
			return signing.NewEd25519SignerFromSecretsManager(ctx, secretsmanager.NewFromConfig(cfg), secretARN)
		},
	}
}

func buildLicenseHandler(ctx context.Context, deps licenseHandlerDependencies) (*handlers.LicenseHandler, error) {
	cfg, err := deps.loadAWSConfig(ctx)
	if err != nil {
		return nil, err
	}

	dbClient := dynamodb.NewFromConfig(cfg)
	licenseRepo := dynamodbRepo.NewLicenseRepository(dbClient)
	productRepo := dynamodbRepo.NewProductRepository(dbClient)
	activationRepo := dynamodbRepo.NewActivationRepository(dbClient)
	signer, err := deps.loadLicenseSigner(ctx, cfg, os.Getenv("LICENSE_SIGNING_SECRET_ARN"))
	if err != nil {
		return nil, err
	}
	svc := services.NewLicenseService(licenseRepo, productRepo, activationRepo, signer)
	return handlers.NewLicenseHandler(svc), nil
}

func main() {
	logger.Init()
	handler, err := buildLicenseHandler(context.Background(), defaultLicenseHandlerDependencies())
	if err != nil {
		logger.Error.Fatalf("unable to initialize license function: %v", err)
	}
	logger.Info.Println("license function initialized")
	lambda.Start(handler.Handle)
}
