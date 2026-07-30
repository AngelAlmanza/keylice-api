package service

import "keylice-api/internal/domain/entity"

type LicenseSigner interface {
	KeyID() string
	Sign(payload entity.LicensePayload) (string, error)
}
