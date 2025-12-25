package key

import (
	"encoding/base64"
	"errors"
	"os"
)

var (
	ErrKeyMissing   = errors.New("SEAL_MASTER_KEY not set")
	ErrKeyInvalid   = errors.New("SEAL_MASTER_KEY is not valid base64")
	ErrKeyWrongSize = errors.New("SEAL_MASTER_KEY must decode to exactly 32 bytes")
)

// LoadMasterKey loads and validates the master key from the environment.
// The returned key exists only in memory and must never be persisted.
func LoadMasterKey() ([]byte, error) {
	raw := os.Getenv("SEAL_MASTER_KEY")
	if raw == "" {
		return nil, ErrKeyMissing
	}

	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, ErrKeyInvalid
	}

	if len(key) != 32 {
		return nil, ErrKeyWrongSize
	}

	return key, nil
}
