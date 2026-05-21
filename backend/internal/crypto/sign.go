package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// SignData creates an HMAC-SHA256 signature of the data.
// Returns the signature as a hex-encoded string.
func SignData(data []byte, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifySignature verifies an HMAC-SHA256 signature against the data.
// Uses constant-time comparison to prevent timing attacks.
func VerifySignature(data []byte, secret []byte, signature string) bool {
	expected := SignData(data, secret)
	return hmac.Equal([]byte(expected), []byte(signature))
}

// SignString is a convenience wrapper that signs a string payload.
func SignString(payload, secret string) string {
	return SignData([]byte(payload), []byte(secret))
}

// VerifyStringSignature is a convenience wrapper that verifies a string payload.
func VerifyStringSignature(payload, secret, signature string) bool {
	return VerifySignature([]byte(payload), []byte(secret), signature)
}
