package main

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func TestBuildActivationHandlerWiresDependencies(t *testing.T) {
	configLoaded := false
	deps := activationHandlerDependencies{
		loadAWSConfig: func(context.Context) (aws.Config, error) {
			configLoaded = true
			return aws.Config{Region: "mx-central-1"}, nil
		},
	}

	handler, err := buildActivationHandler(context.Background(), deps)
	if err != nil {
		t.Fatalf("buildActivationHandler() error = %v", err)
	}
	if handler == nil || !configLoaded {
		t.Fatalf("handler/config loaded = %v/%t", handler, configLoaded)
	}
}

func TestBuildActivationHandlerReturnsDependencyErrors(t *testing.T) {
	wantErr := errors.New("config unavailable")
	deps := activationHandlerDependencies{
		loadAWSConfig: func(context.Context) (aws.Config, error) {
			return aws.Config{}, wantErr
		},
	}

	if _, err := buildActivationHandler(context.Background(), deps); !errors.Is(err, wantErr) {
		t.Fatalf("buildActivationHandler() error = %v, want %v", err, wantErr)
	}
}
