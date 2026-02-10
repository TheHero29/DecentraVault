package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"

	"github.com/tyler-smith/go-bip39"
	"golang.org/x/crypto/pbkdf2"
)

const (
	SaltSize       = 16
	KeySize        = 32
	Iterations     = 100000
	FixedChunkSize = 1024 * 1024 // 1MB padding to mitigate traffic analysis
)

// GenerateMnemonic creates a new BIP-39 seed phrase
func GenerateMnemonic() (string, error) {
	entropy, err := bip39.NewEntropy(256)
	if err != nil {
		return "", err
	}
	return bip39.NewMnemonic(entropy)
}

// DeriveKeyFromMnemonic derives a 32-byte key from a BIP-39 phrase
func DeriveKeyFromMnemonic(mnemonic string) ([]byte, error) {
	if !bip39.IsMnemonicValid(mnemonic) {
		return nil, errors.New("invalid mnemonic phrase")
	}
	seed := bip39.NewSeed(mnemonic, "")
	hash := sha256.Sum256(seed)
	return hash[:], nil
}

// DeriveKey generates a 32-byte key from a password and salt using PBKDF2
func DeriveKey(password string, salt []byte) []byte {
	return pbkdf2.Key([]byte(password), salt, Iterations, KeySize, sha256.New)
}

// EncryptChunk pads data to FixedChunkSize and encrypts it using AES-256-GCM
func EncryptChunk(key []byte, data []byte) ([]byte, error) {
	if len(data) > FixedChunkSize-4 {
		return nil, errors.New("chunk size exceeds fixed padding limit")
	}

	// Pad data to FixedChunkSize to mitigate traffic analysis
	// Format: [4 bytes original length] + [actual data] + [zero padding]
	paddedData := make([]byte, FixedChunkSize)
	binary.BigEndian.PutUint32(paddedData[0:4], uint32(len(data)))
	copy(paddedData[4:], data)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, paddedData, nil)
	return ciphertext, nil
}

// DecryptChunk decrypts and unpads the chunk
func DecryptChunk(key []byte, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertextBytes := ciphertext[:nonceSize], ciphertext[nonceSize:]
	paddedData, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return nil, err
	}

	if len(paddedData) < 4 {
		return nil, errors.New("invalid padded data length")
	}

	origLen := binary.BigEndian.Uint32(paddedData[0:4])
	if origLen > uint32(len(paddedData)-4) {
		return nil, errors.New("corrupted padding length metadata")
	}

	return paddedData[4 : 4+origLen], nil
}