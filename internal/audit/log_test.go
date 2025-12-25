package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogOperation_Appends(t *testing.T) {
	tmpHome := t.TempDir()

	// Windows + Unix compatibility
	os.Setenv("HOME", tmpHome)
	os.Setenv("USERPROFILE", tmpHome)
	defer os.Unsetenv("HOME")
	defer os.Unsetenv("USERPROFILE")

	data := []byte("audit me")

	if err := LogOperation("encrypt", data); err != nil {
		t.Fatalf("log failed: %v", err)
	}

	logPath := filepath.Join(tmpHome, ".seal", "audit.log")
	content, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("failed to read log: %v", err)
	}

	line := string(content)

	if !strings.Contains(line, "encrypt") {
		t.Fatal("log does not contain operation")
	}

	if !strings.HasSuffix(line, "\n") {
		t.Fatal("log entry must end with newline")
	}
}
