package main

import (
	"context"

	"keylice-api/internal/shared/logger"

	"github.com/aws/aws-lambda-go/lambda"
)

func init() {
	logger.Init()
}

func handleRequest(ctx context.Context) {

}

func main() {
	lambda.Start(handleRequest)
}
