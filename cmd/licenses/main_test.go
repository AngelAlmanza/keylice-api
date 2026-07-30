package main

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"

	"keylice-api/internal/domain/entity"
	domainservice "keylice-api/internal/domain/service"
)

func TestBuildLicenseHandlerWiresDependencies(t *testing.T) {
	originalSecretARN, hadSecretARN := os.LookupEnv("LICENSE_SIGNING_SECRET_ARN")
	t.Cleanup(func() {
		if hadSecretARN {
			_ = os.Setenv("LICENSE_SIGNING_SECRET_ARN", originalSecretARN)
			return
		}
		_ = os.Unsetenv("LICENSE_SIGNING_SECRET_ARN")
	})

	var loadedSecretARN string
	deps := licenseHandlerDependencies{
		loadAWSConfig: func(context.Context) (aws.Config, error) {
			return aws.Config{Region: "mx-central-1"}, nil
		},
		loadLicenseSigner: func(_ context.Context, _ aws.Config, secretARN string) (domainservice.LicenseSigner, error) {
			loadedSecretARN = secretARN
			return mainLicenseSigner{}, nil
		},
	}
	if err := os.Setenv("LICENSE_SIGNING_SECRET_ARN", "secret-arn"); err != nil {
		t.Fatalf("Setenv() error = %v", err)
	}

	handler, err := buildLicenseHandler(context.Background(), deps)
	if err != nil {
		t.Fatalf("buildLicenseHandler() error = %v", err)
	}
	if handler == nil || loadedSecretARN != "secret-arn" {
		t.Fatalf("handler/secret ARN = %v/%q", handler, loadedSecretARN)
	}
}

func TestBuildLicenseHandlerReturnsConfigError(t *testing.T) {
	wantErr := errors.New("config unavailable")
	deps := licenseHandlerDependencies{
		loadAWSConfig: func(context.Context) (aws.Config, error) {
			return aws.Config{}, wantErr
		},
	}

	if _, err := buildLicenseHandler(context.Background(), deps); !errors.Is(err, wantErr) {
		t.Fatalf("buildLicenseHandler() error = %v, want %v", err, wantErr)
	}
}

func TestBuildLicenseHandlerReturnsSignerError(t *testing.T) {
	wantErr := errors.New("secret unavailable")
	deps := licenseHandlerDependencies{
		loadAWSConfig: func(context.Context) (aws.Config, error) {
			return aws.Config{Region: "mx-central-1"}, nil
		},
		loadLicenseSigner: func(context.Context, aws.Config, string) (domainservice.LicenseSigner, error) {
			return nil, wantErr
		},
	}

	if _, err := buildLicenseHandler(context.Background(), deps); !errors.Is(err, wantErr) {
		t.Fatalf("buildLicenseHandler() error = %v, want %v", err, wantErr)
	}
}

type mainLicenseSigner struct{}

func (mainLicenseSigner) KeyID() string { return "test-key" }
func (mainLicenseSigner) Sign(entity.LicensePayload) (string, error) {
	return "signed-key", nil
}
