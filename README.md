# Seal

Seal is a secure, minimal, local file encryption tool written in Go.

It encrypts and decrypts files on the same machine using AES-256-GCM
and a single master key loaded from an environment variable.

Seal is intentionally limited in scope to demonstrate correct,
defensible cryptographic engineering.
