package signing

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"

	"keylice-api/internal/domain/entity"
)

func TestEd25519SignerProducesVerifiableCompactJWS(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i + 1)
	}
	signer, err := NewEd25519Signer(base64.StdEncoding.EncodeToString(seed), "key-2026-01")
	if err != nil {
		t.Fatalf("NewEd25519Signer() error = %v", err)
	}

	payload := entity.LicensePayload{
		Version:        1,
		Revision:       2,
		LicenseID:      "license-1",
		ProductID:      "product-1",
		ProductCode:    "pos",
		Type:           entity.Subscription,
		ValidationMode: entity.OnlinePeriodic,
		MaxActivations: 2,
		IssuedAt:       time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC),
		KeyID:          signer.KeyID(),
	}

	token, err := signer.Sign(payload)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("JWS parts = %d, want 3", len(parts))
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("decode header: %v", err)
	}
	var header map[string]string
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		t.Fatalf("unmarshal header: %v", err)
	}
	if header["alg"] != "EdDSA" || header["typ"] != "JWT" || header["kid"] != signer.KeyID() {
		t.Fatalf("header = %#v", header)
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatalf("decode signature: %v", err)
	}
	privateKey := ed25519.NewKeyFromSeed(seed)
	publicKey := privateKey.Public().(ed25519.PublicKey)
	if !ed25519.Verify(publicKey, []byte(parts[0]+"."+parts[1]), signature) {
		t.Fatal("signature is not valid")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	var decoded entity.LicensePayload
	if err := json.Unmarshal(payloadBytes, &decoded); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if decoded.LicenseID != payload.LicenseID || decoded.Revision != payload.Revision || decoded.KeyID != payload.KeyID {
		t.Fatalf("decoded payload = %+v", decoded)
	}
}

func TestSignerLoadsKeyFromSecretsManager(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	secret := `{"privateKey":"` + base64.StdEncoding.EncodeToString(seed) + `","keyID":"primary"}`
	client := &fakeSecretsManager{output: &secretsmanager.GetSecretValueOutput{SecretString: aws.String(secret)}}

	signer, err := NewEd25519SignerFromSecretsManager(context.Background(), client, "secret-arn")
	if err != nil {
		t.Fatalf("NewEd25519SignerFromSecretsManager() error = %v", err)
	}
	if signer.KeyID() != "primary" || client.secretID != "secret-arn" {
		t.Fatalf("signer keyID/client secret = %q/%q", signer.KeyID(), client.secretID)
	}
}

type fakeSecretsManager struct {
	output   *secretsmanager.GetSecretValueOutput
	secretID string
}

func (f *fakeSecretsManager) GetSecretValue(_ context.Context, input *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	f.secretID = aws.ToString(input.SecretId)
	return f.output, nil
}
