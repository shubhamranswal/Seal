package util

import "testing"

func TestHashSHA256(t *testing.T) {
	data := []byte("seal test data")

	hash1 := HashSHA256(data)
	hash2 := HashSHA256(data)

	if len(hash1) != 32 {
		t.Fatalf("expected hash length 32, got %d", len(hash1))
	}

	for i := range hash1 {
		if hash1[i] != hash2[i] {
			t.Fatal("hashes should be deterministic and equal")
		}
	}
}
