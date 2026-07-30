package signing

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

type secretsManagerAPI interface {
	GetSecretValue(context.Context, *secretsmanager.GetSecretValueInput, ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error)
}

type signingSecret struct {
	PrivateKey string `json:"privateKey"`
	KeyID      string `json:"keyID"`
}

func NewEd25519SignerFromSecretsManager(ctx context.Context, client secretsManagerAPI, secretARN string) (*Ed25519Signer, error) {
	if secretARN == "" {
		return nil, fmt.Errorf("LICENSE_SIGNING_SECRET_ARN is required")
	}

	result, err := client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{SecretId: aws.String(secretARN)})
	if err != nil {
		return nil, fmt.Errorf("get license signing secret: %w", err)
	}

	var raw []byte
	switch {
	case result.SecretString != nil:
		raw = []byte(*result.SecretString)
	case len(result.SecretBinary) > 0:
		raw = result.SecretBinary
	default:
		return nil, fmt.Errorf("license signing secret is empty")
	}

	var secret signingSecret
	if err := json.Unmarshal(raw, &secret); err != nil {
		return nil, fmt.Errorf("decode license signing secret: %w", err)
	}
	if secret.PrivateKey == "" {
		return nil, fmt.Errorf("license signing secret privateKey is required")
	}
	if secret.KeyID == "" {
		return nil, fmt.Errorf("license signing secret keyID is required")
	}

	return NewEd25519Signer(secret.PrivateKey, secret.KeyID)
}
