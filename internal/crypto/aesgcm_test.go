package crypto

import (
	"bytes"
	"testing"
)

func TestEncryptDecrypt_RoundTrip(t *testing.T) {
	key := make([]byte, 32)
	plaintext := []byte("seal is boring and correct")

	nonce, ciphertext, err := Encrypt(key, plaintext)
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	result, err := Decrypt(key, nonce, ciphertext)
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}

	if !bytes.Equal(result, plaintext) {
		t.Fatal("decrypted plaintext does not match original")
	}
}

func TestDecrypt_TamperedCiphertextFails(t *testing.T) {
	key := make([]byte, 32)
	data := []byte("do not touch")

	nonce, ciphertext, _ := Encrypt(key, data)
	ciphertext[0] ^= 0xFF

	_, err := Decrypt(key, nonce, ciphertext)
	if err == nil {
		t.Fatal("expected authentication failure, got nil")
	}
}

func TestDecrypt_WrongKeyFails(t *testing.T) {
	key := make([]byte, 32)
	otherKey := make([]byte, 32)
	otherKey[0] = 1

	data := []byte("same nonce, wrong key")

	nonce, ciphertext, _ := Encrypt(key, data)

	_, err := Decrypt(otherKey, nonce, ciphertext)
	if err == nil {
		t.Fatal("expected failure with wrong key")
	}
}

func TestDecrypt_InvalidNonceFails(t *testing.T) {
	key := make([]byte, 32)
	data := []byte("nonce matters")

	nonce, ciphertext, _ := Encrypt(key, data)

	_, err := Decrypt(key, nonce[:5], ciphertext)
	if err != ErrInvalidNonce {
		t.Fatalf("expected ErrInvalidNonce, got %v", err)
	}
}
