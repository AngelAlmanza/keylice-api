package main

import (
	"context"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"keylice-api/internal/application/services"
	"keylice-api/internal/infrastructure/api-gateway/handlers"
	dynamodbRepo "keylice-api/internal/infrastructure/dynamodb"
	"keylice-api/internal/shared/logger"
)

var h *handlers.ProductHandler

func init() {
	logger.Init()

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		logger.Error.Fatalf("unable to load SDK config: %v", err)
	}

	dbClient := dynamodb.NewFromConfig(cfg)
	repo := dynamodbRepo.NewProductRepository(dbClient)
	svc := services.NewProductService(repo)
	h = handlers.NewProductHandler(svc)

	logger.Info.Println("product function initialized")
}

func handleRequest(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return h.Handle(ctx, req)
}

func main() {
	lambda.Start(handleRequest)
}
