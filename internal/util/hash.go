package util

import (
	"crypto/sha256"
)

// HashSHA256 returns the SHA-256 hash of data.
func HashSHA256(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}
