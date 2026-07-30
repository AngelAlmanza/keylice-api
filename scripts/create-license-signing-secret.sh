#!/usr/bin/env bash

set -euo pipefail

ENVIRONMENT="${1:-dev}"
REGION="${AWS_REGION:-mx-central-1}"
SECRET_NAME="${SECRET_NAME:-keylice/${ENVIRONMENT}/license-signing}"
KEY_ID="${KEY_ID:-primary-$(date +%Y-%m)}"
TMP_DIR="$(mktemp -d)"
PRIVATE_DER="${TMP_DIR}/ed25519-private.der"
PUBLIC_PEM="${TMP_DIR}/ed25519-public.pem"

cleanup() {
  rm -rf "${TMP_DIR}"
}

trap cleanup EXIT

if ! command -v openssl >/dev/null 2>&1; then
  echo "openssl is required" >&2
  exit 1
fi

if ! command -v aws >/dev/null 2>&1; then
  echo "aws CLI is required" >&2
  exit 1
fi

openssl genpkey -algorithm ED25519 -outform DER -out "${PRIVATE_DER}"
openssl pkey -inform DER -in "${PRIVATE_DER}" -pubout -out "${PUBLIC_PEM}"

PRIVATE_KEY_BASE64="$(
  openssl base64 -A -in "${PRIVATE_DER}"
)"

SECRET_JSON="$(
  printf '{"privateKey":"%s","keyID":"%s"}' "${PRIVATE_KEY_BASE64}" "${KEY_ID}"
)"

if aws secretsmanager describe-secret --secret-id "${SECRET_NAME}" --region "${REGION}" >/dev/null 2>&1; then
  SECRET_ARN="$(
    aws secretsmanager update-secret \
      --secret-id "${SECRET_NAME}" \
      --secret-string "${SECRET_JSON}" \
      --region "${REGION}" \
      --query ARN \
      --output text
  )"
  ACTION="updated"
else
  SECRET_ARN="$(
    aws secretsmanager create-secret \
      --name "${SECRET_NAME}" \
      --secret-string "${SECRET_JSON}" \
      --region "${REGION}" \
      --query ARN \
      --output text
  )"
  ACTION="created"
fi

cp "${PUBLIC_PEM}" "./ed25519-public-${ENVIRONMENT}.pem"

echo "Secret ${ACTION}: ${SECRET_ARN}"
echo "Public key saved to: $(pwd)/ed25519-public-${ENVIRONMENT}.pem"
echo "Use this ARN in SAM deploy:"
echo "${SECRET_ARN}"
