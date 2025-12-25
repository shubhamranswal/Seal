package util

import "crypto/sha256"

// Sum returns the SHA-256 digest of the input.
func Sum(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}
