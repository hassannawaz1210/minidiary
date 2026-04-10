package tests

import (
	"bytes"
	"testing"

	"github.com/hassan/mini-diary-tui/internal/crypto"
)

func TestHashPassword(t *testing.T) {
	hash, err := crypto.HashPassword("test")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if len(hash) != 128 { // 64 bytes = 128 hex chars
		t.Errorf("hash length = %d, want 128", len(hash))
	}

	// Deterministic
	hash2, _ := crypto.HashPassword("test")
	if hash != hash2 {
		t.Error("same password produced different hashes")
	}

	// Different passwords produce different hashes
	hash3, _ := crypto.HashPassword("other")
	if hash == hash3 {
		t.Error("different passwords produced same hash")
	}
}

func TestEncryptDecryptRoundtrip(t *testing.T) {
	hashedPw, err := crypto.HashPassword("mysecretpassword")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	plaintext := []byte(`{"metadata":{},"entries":{}}`)

	ciphertext, err := crypto.Encrypt(plaintext, hashedPw)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	if bytes.Equal(plaintext, ciphertext) {
		t.Error("ciphertext should differ from plaintext")
	}

	decrypted, err := crypto.Decrypt(ciphertext, hashedPw)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}

	if !bytes.Equal(plaintext, decrypted) {
		t.Errorf("roundtrip failed: got %q, want %q", decrypted, plaintext)
	}
}

func TestDecryptWrongPassword(t *testing.T) {
	hashedPw, _ := crypto.HashPassword("correct")
	wrongPw, _ := crypto.HashPassword("wrong")

	plaintext := []byte("hello world padding!!")
	ciphertext, err := crypto.Encrypt(plaintext, hashedPw)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	_, err = crypto.Decrypt(ciphertext, wrongPw)
	if err == nil {
		t.Error("expected error decrypting with wrong password")
	}
}

func TestEncryptDeterministic(t *testing.T) {
	hashedPw, _ := crypto.HashPassword("test")
	plaintext := []byte("deterministic test")

	ct1, _ := crypto.Encrypt(plaintext, hashedPw)
	ct2, _ := crypto.Encrypt(plaintext, hashedPw)

	if !bytes.Equal(ct1, ct2) {
		t.Error("same input should produce same ciphertext (deterministic IV from EVP_BytesToKey)")
	}
}
