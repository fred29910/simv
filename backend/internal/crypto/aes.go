package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
)

var (
	// ErrInvalidKey is returned when the AES key is not 32 bytes.
	ErrInvalidKey = errors.New("invalid encryption key length (must be 32 bytes for AES-256)")

	// ErrCiphertextTooShort is returned when the ciphertext is too short to contain a nonce.
	ErrCiphertextTooShort = errors.New("ciphertext too short")

	// ErrDecryptionFailed is returned when decryption fails (wrong key or corrupted data).
	ErrDecryptionFailed = errors.New("decryption failed")
)

// resolveKey converts the key interface{} to a 32-byte slice.
// Supported types: string (hex-encoded 64-char), []byte (32-byte).
func resolveKey(key interface{}) ([]byte, error) {
	switch k := key.(type) {
	case string:
		decoded, err := hex.DecodeString(k)
		if err != nil {
			return nil, ErrInvalidKey
		}
		if len(decoded) != 32 {
			return nil, ErrInvalidKey
		}
		return decoded, nil
	case []byte:
		if len(k) != 32 {
			return nil, ErrInvalidKey
		}
		return k, nil
	default:
		return nil, ErrInvalidKey
	}
}

// Encrypt encrypts plaintext using AES-256-GCM.
// The key can be a hex-encoded 64-character string or a 32-byte slice.
// Returns base64-encoded ciphertext (nonce || ciphertext || auth_tag).
func Encrypt(plaintext []byte, key interface{}) (string, error) {
	aesKey, err := resolveKey(key)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Seal appends the encrypted data (ciphertext + auth tag) to nonce
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts a base64-encoded ciphertext using AES-256-GCM.
// The key can be a hex-encoded 64-character string or a 32-byte slice.
// The ciphertext is expected to be in the format: nonce || ciphertext || auth_tag.
func Decrypt(cipherB64 string, key interface{}) ([]byte, error) {
	aesKey, err := resolveKey(key)
	if err != nil {
		return nil, err
	}

	ciphertext, err := base64.StdEncoding.DecodeString(cipherB64)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, ErrCiphertextTooShort
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	return plaintext, nil
}

// EncryptString is a convenience wrapper that encrypts a string.
func EncryptString(plaintext, key string) (string, error) {
	return Encrypt([]byte(plaintext), key)
}

// DecryptString is a convenience wrapper that decrypts to a string.
func DecryptString(cipherB64, key string) (string, error) {
	data, err := Decrypt(cipherB64, key)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
