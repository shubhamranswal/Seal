package util

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileAtomic_Success(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out.txt")

	data := []byte("atomic write")

	if err := WriteFileAtomic(path, data, 0600); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	read, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}

	if string(read) != string(data) {
		t.Fatal("data mismatch")
	}
}

func TestWriteFileAtomic_Exists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "exists.txt")

	if err := os.WriteFile(path, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}

	err := WriteFileAtomic(path, []byte("y"), 0600)
	if err != ErrFileExists {
		t.Fatalf("expected ErrFileExists, got %v", err)
	}
}
