package signing

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

import "keylice-api/internal/domain/entity"

type Ed25519Signer struct {
	privateKey ed25519.PrivateKey
	keyID      string
}

func NewEd25519Signer(privateKeyBase64, keyID string) (*Ed25519Signer, error) {
	if keyID == "" {
		return nil, fmt.Errorf("signing key ID is required")
	}

	decoded, err := base64.StdEncoding.DecodeString(privateKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("decode Ed25519 private key: %w", err)
	}

	var privateKey ed25519.PrivateKey
	switch len(decoded) {
	case ed25519.SeedSize:
		privateKey = ed25519.NewKeyFromSeed(decoded)
	case ed25519.PrivateKeySize:
		privateKey = ed25519.PrivateKey(decoded)
	default:
		parsed, parseErr := x509.ParsePKCS8PrivateKey(decoded)
		if parseErr != nil {
			return nil, fmt.Errorf("Ed25519 private key must be a raw seed, raw private key, or PKCS#8 DER: %w", parseErr)
		}
		var ok bool
		privateKey, ok = parsed.(ed25519.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("PKCS#8 private key is not Ed25519")
		}
	}

	return &Ed25519Signer{privateKey: privateKey, keyID: keyID}, nil
}

func (s *Ed25519Signer) KeyID() string {
	return s.keyID
}

func (s *Ed25519Signer) Sign(payload entity.LicensePayload) (string, error) {
	header, err := json.Marshal(struct {
		Algorithm string `json:"alg"`
		Type      string `json:"typ"`
		KeyID     string `json:"kid"`
	}{Algorithm: "EdDSA", Type: "JWT", KeyID: s.keyID})
	if err != nil {
		return "", fmt.Errorf("marshal license header: %w", err)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal license payload: %w", err)
	}

	encoding := base64.RawURLEncoding
	signingInput := encoding.EncodeToString(header) + "." + encoding.EncodeToString(body)
	signature := ed25519.Sign(s.privateKey, []byte(signingInput))

	return signingInput + "." + encoding.EncodeToString(signature), nil
}
