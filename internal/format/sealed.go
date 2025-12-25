package format

import "errors"

const (
	MagicString = "SEAL"
	Version     = byte(1)

	MagicSize   = 4
	VersionSize = 1
	NonceSize   = 12
	HeaderSize  = MagicSize + VersionSize + NonceSize
)

var (
	ErrTooSmall           = errors.New("sealed file too small")
	ErrInvalidMagic       = errors.New("invalid magic bytes")
	ErrUnsupportedVersion = errors.New("unsupported sealed file version")
)

// SealedFile represents a parsed encrypted file.
type SealedFile struct {
	Version byte
	Nonce   []byte
	Payload []byte
}

// Encode constructs a sealed file from nonce and ciphertext.
func Encode(nonce, payload []byte) ([]byte, error) {
	if len(nonce) != NonceSize {
		return nil, errors.New("invalid nonce size")
	}

	out := make([]byte, 0, HeaderSize+len(payload))

	out = append(out, []byte(MagicString)...)
	out = append(out, Version)
	out = append(out, nonce...)
	out = append(out, payload...)

	return out, nil
}

// Parse validates and extracts fields from a sealed file.
func Parse(data []byte) (*SealedFile, error) {
	if len(data) < HeaderSize {
		return nil, ErrTooSmall
	}

	if string(data[:MagicSize]) != MagicString {
		return nil, ErrInvalidMagic
	}

	if data[MagicSize] != Version {
		return nil, ErrUnsupportedVersion
	}

	nonceStart := MagicSize + VersionSize
	nonceEnd := nonceStart + NonceSize

	nonce := make([]byte, NonceSize)
	copy(nonce, data[nonceStart:nonceEnd])

	payload := data[nonceEnd:]

	if len(payload) == 0 {
		return nil, errors.New("empty payload")
	}

	return &SealedFile{
		Version: data[MagicSize],
		Nonce:   nonce,
		Payload: payload,
	}, nil
}
