// Package crypto handles encryption and decryption compatible with Mini Diary's format.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/sha512"
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/pbkdf2"

	"github.com/hassan/mini-diary-tui/internal/constants"
)

const saltBase64 = "KvAUQORXF8OBYXcYmIwHBpahc7I9Td+qe+H1/eGTaXvI9XfRLngERiC4ufpfx4mqvQgITb0t+ns840lJcRRTKQmF65vje5/Wfb99Nsu6kxDudTiM5pKUcmn36fEJ9/lhFIyBd18Unouh3OiTxO+5xhGugtujNARLijOzkDkYy/8="

// HashPassword replicates the Node.js PBKDF2 password hashing.
// Returns the hex-encoded hash string (matching Node.js Buffer.toString("hex")).
func HashPassword(password string) (string, error) {
	salt, err := base64.StdEncoding.DecodeString(saltBase64)
	if err != nil {
		return "", fmt.Errorf("decode salt: %w", err)
	}

	hash := pbkdf2.Key([]byte(password), salt, constants.PBKDF2Iterations, constants.PBKDF2KeyLen, sha512.New)
	return fmt.Sprintf("%x", hash), nil
}

// evpBytesToKey replicates OpenSSL's EVP_BytesToKey with MD5.
// Node.js crypto.createCipher uses this internally.
// For AES-192-CBC: keyLen=24, ivLen=16.
func evpBytesToKey(password []byte, keyLen, ivLen int) (key, iv []byte) {
	totalLen := keyLen + ivLen
	var derived []byte
	var prev []byte

	for len(derived) < totalLen {
		h := md5.New()
		if prev != nil {
			h.Write(prev)
		}
		h.Write(password)
		prev = h.Sum(nil)
		derived = append(derived, prev...)
	}

	return derived[:keyLen], derived[keyLen : keyLen+ivLen]
}

// Encrypt encrypts plaintext using AES-192-CBC with EVP_BytesToKey derivation,
// matching Node.js crypto.createCipher("aes-192-cbc", hashedPassword).
func Encrypt(plaintext []byte, hashedPassword string) ([]byte, error) {
	key, iv := evpBytesToKey([]byte(hashedPassword), 24, 16)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	// PKCS7 padding
	padLen := aes.BlockSize - (len(plaintext) % aes.BlockSize)
	padded := make([]byte, len(plaintext)+padLen)
	copy(padded, plaintext)
	for i := len(plaintext); i < len(padded); i++ {
		padded[i] = byte(padLen)
	}

	ciphertext := make([]byte, len(padded))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, padded)

	return ciphertext, nil
}

// Decrypt decrypts ciphertext using AES-192-CBC with EVP_BytesToKey derivation,
// matching Node.js crypto.createDecipher("aes-192-cbc", hashedPassword).
func Decrypt(ciphertext []byte, hashedPassword string) ([]byte, error) {
	key, iv := evpBytesToKey([]byte(hashedPassword), 24, 16)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}

	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("ciphertext is not a multiple of block size")
	}

	plaintext := make([]byte, len(ciphertext))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(plaintext, ciphertext)

	// Remove PKCS7 padding
	if len(plaintext) == 0 {
		return nil, fmt.Errorf("empty plaintext")
	}
	padLen := int(plaintext[len(plaintext)-1])
	if padLen < 1 || padLen > aes.BlockSize {
		return nil, fmt.Errorf("invalid padding (wrong password?)")
	}
	for i := len(plaintext) - padLen; i < len(plaintext); i++ {
		if plaintext[i] != byte(padLen) {
			return nil, fmt.Errorf("invalid padding (wrong password?)")
		}
	}

	return plaintext[:len(plaintext)-padLen], nil
}
