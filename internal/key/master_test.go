package key

import (
	"encoding/base64"
	"os"
	"testing"
)

func TestLoadMasterKey_Missing(t *testing.T) {
	os.Unsetenv("SEAL_MASTER_KEY")

	_, err := LoadMasterKey()
	if err != ErrKeyMissing {
		t.Fatalf("expected ErrKeyMissing, got %v", err)
	}
}

func TestLoadMasterKey_InvalidBase64(t *testing.T) {
	os.Setenv("SEAL_MASTER_KEY", "%%%notbase64%%%")
	defer os.Unsetenv("SEAL_MASTER_KEY")

	_, err := LoadMasterKey()
	if err != ErrKeyInvalid {
		t.Fatalf("expected ErrKeyInvalid, got %v", err)
	}
}

func TestLoadMasterKey_WrongLength(t *testing.T) {
	shortKey := make([]byte, 16)
	os.Setenv("SEAL_MASTER_KEY", base64.StdEncoding.EncodeToString(shortKey))
	defer os.Unsetenv("SEAL_MASTER_KEY")

	_, err := LoadMasterKey()
	if err != ErrKeyWrongSize {
		t.Fatalf("expected ErrKeyWrongSize, got %v", err)
	}
}

func TestLoadMasterKey_Success(t *testing.T) {
	key := make([]byte, 32)
	os.Setenv("SEAL_MASTER_KEY", base64.StdEncoding.EncodeToString(key))
	defer os.Unsetenv("SEAL_MASTER_KEY")

	result, err := LoadMasterKey()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result) != 32 {
		t.Fatalf("expected key length 32, got %d", len(result))
	}
}
