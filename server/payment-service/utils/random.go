package utils

import (
	"crypto/rand"
	"encoding/hex"
)

// RandomHex returns n random bytes as a 2n-character hex string.
func RandomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}
