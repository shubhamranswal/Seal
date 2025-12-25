package audit

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"time"

	"seal/internal/util"
)

const (
	logDirName  = ".seal"
	logFileName = "audit.log"
)

// LogOperation appends an audit entry for an operation.
// op must be a short, stable string like "encrypt" or "decrypt".
func LogOperation(op string, fileData []byte) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	logDir := filepath.Join(home, logDirName)
	logPath := filepath.Join(logDir, logFileName)

	if err := os.MkdirAll(logDir, 0700); err != nil {
		return err
	}

	f, err := os.OpenFile(
		logPath,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0600,
	)
	if err != nil {
		return err
	}
	defer f.Close()

	hash := util.HashSHA256(fileData)

	line :=
		time.Now().UTC().Format(time.RFC3339) +
			" " + op +
			" " + hex.EncodeToString(hash) +
			"\n"

	_, err = f.WriteString(line)
	return err
}
