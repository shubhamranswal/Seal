package format

import (
	"bytes"
	"testing"
)

func TestEncodeParse_RoundTrip(t *testing.T) {
	nonce := make([]byte, NonceSize)
	payload := []byte("ciphertext-goes-here")

	data, err := Encode(nonce, payload)
	if err != nil {
		t.Fatalf("encode failed: %v", err)
	}

	sf, err := Parse(data)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if sf.Version != Version {
		t.Fatalf("unexpected version: %d", sf.Version)
	}

	if !bytes.Equal(sf.Nonce, nonce) {
		t.Fatal("nonce mismatch")
	}

	if !bytes.Equal(sf.Payload, payload) {
		t.Fatal("payload mismatch")
	}
}

func TestParse_InvalidMagic(t *testing.T) {
	data := []byte("FAIL")       // invalid magic
	data = append(data, Version) // valid version
	data = append(data, make([]byte, NonceSize)...)
	data = append(data, []byte("payload")...)

	_, err := Parse(data)
	if err != ErrInvalidMagic {
		t.Fatalf("expected ErrInvalidMagic, got %v", err)
	}
}

func TestParse_UnsupportedVersion(t *testing.T) {
	data := append([]byte(MagicString), byte(99))
	data = append(data, make([]byte, NonceSize)...)
	data = append(data, []byte("x")...)

	_, err := Parse(data)
	if err != ErrUnsupportedVersion {
		t.Fatalf("expected ErrUnsupportedVersion, got %v", err)
	}
}

func TestParse_TooSmall(t *testing.T) {
	_, err := Parse([]byte("SE"))
	if err != ErrTooSmall {
		t.Fatalf("expected ErrTooSmall, got %v", err)
	}
}

func TestParse_EmptyPayload(t *testing.T) {
	data := append([]byte(MagicString), Version)
	data = append(data, make([]byte, NonceSize)...)

	_, err := Parse(data)
	if err == nil {
		t.Fatal("expected error for empty payload")
	}
}
