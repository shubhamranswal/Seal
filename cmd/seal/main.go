package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"seal/internal/audit"
	"seal/internal/crypto"
	"seal/internal/format"
	"seal/internal/key"
	"seal/internal/util"
)

func main() {
	if len(os.Args) < 3 {
		usage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	input := os.Args[2]

	var output string
	if len(os.Args) == 5 && os.Args[3] == "-o" {
		output = os.Args[4]
	}

	switch cmd {
	case "encrypt":
		fatal(runEncrypt(input, output))
	case "decrypt":
		fatal(runDecrypt(input, output))
	case "info":
		fatal(runInfo(input))
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, "  seal encrypt <input_file> [-o output_file]")
	fmt.Fprintln(os.Stderr, "  seal decrypt <input_file> [-o output_file]")
	fmt.Fprintln(os.Stderr, "  seal info <sealed_file>")
}

func fatal(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func runEncrypt(input, output string) error {
	if output == "" {
		output = input + ".sealed"
	}

	keyBytes, err := key.LoadMasterKey()
	if err != nil {
		return err
	}

	plaintext, err := util.ReadFileFully(input)
	if err != nil {
		return err
	}

	nonce, ciphertext, err := crypto.Encrypt(keyBytes, plaintext)
	if err != nil {
		return err
	}

	sealed, err := format.Encode(nonce, ciphertext)
	if err != nil {
		return err
	}

	if err := util.WriteFileAtomic(output, sealed, 0600); err != nil {
		return err
	}

	// Best-effort audit
	_ = audit.LogOperation("encrypt", plaintext)

	return nil
}

func runDecrypt(input, output string) error {
	keyBytes, err := key.LoadMasterKey()
	if err != nil {
		return err
	}

	data, err := util.ReadFileFully(input)
	if err != nil {
		return err
	}

	sf, err := format.Parse(data)
	if err != nil {
		return err
	}

	plaintext, err := crypto.Decrypt(keyBytes, sf.Nonce, sf.Payload)
	if err != nil {
		return errors.New("decryption failed or data is corrupted")
	}

	if output == "" {
		if filepath.Ext(input) != ".sealed" {
			return errors.New("output file must be specified when input does not end with .sealed")
		}
		output = input[:len(input)-len(".sealed")]
	}

	if err := util.WriteFileAtomic(output, plaintext, 0600); err != nil {
		return err
	}

	// Best-effort audit
	_ = audit.LogOperation("decrypt", plaintext)

	return nil
}

func runInfo(input string) error {
	data, err := util.ReadFileFully(input)
	if err != nil {
		return err
	}

	sf, err := format.Parse(data)
	if err != nil {
		return err
	}

	fmt.Println("Format: SEAL")
	fmt.Println("Version:", sf.Version)
	fmt.Println("Nonce size:", len(sf.Nonce))
	fmt.Println("Payload size:", len(sf.Payload))

	return nil
}
