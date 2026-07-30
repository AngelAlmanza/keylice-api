package main

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func TestBuildProductHandlerWiresDependencies(t *testing.T) {
	configLoaded := false
	deps := productHandlerDependencies{
		loadAWSConfig: func(context.Context) (aws.Config, error) {
			configLoaded = true
			return aws.Config{Region: "mx-central-1"}, nil
		},
	}

	handler, err := buildProductHandler(context.Background(), deps)
	if err != nil {
		t.Fatalf("buildProductHandler() error = %v", err)
	}
	if handler == nil || !configLoaded {
		t.Fatalf("handler/config loaded = %v/%t", handler, configLoaded)
	}
}

func TestBuildProductHandlerReturnsDependencyErrors(t *testing.T) {
	wantErr := errors.New("config unavailable")
	deps := productHandlerDependencies{
		loadAWSConfig: func(context.Context) (aws.Config, error) {
			return aws.Config{}, wantErr
		},
	}

	if _, err := buildProductHandler(context.Background(), deps); !errors.Is(err, wantErr) {
		t.Fatalf("buildProductHandler() error = %v, want %v", err, wantErr)
	}
}
