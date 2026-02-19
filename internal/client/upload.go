package client

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"

	"decentravault/internal/crypto"
	"decentravault/internal/manifest"
)

const ChunkSize = 1024 * 1024 // 1MB unpadded chunks

func UploadFile(filePath, password, mnemonic string, nodes []string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	var key []byte
	var salt []byte

	if mnemonic != "" {
		key, err = crypto.DeriveKeyFromMnemonic(mnemonic)
		if err != nil {
			return fmt.Errorf("mnemonic error: %v", err)
		}
		salt = make([]byte, crypto.SaltSize) // Dummy salt for struct compat
	} else {
		salt = make([]byte, crypto.SaltSize)
		if _, err := io.ReadFull(rand.Reader, salt); err != nil {
			return fmt.Errorf("failed to generate salt: %v", err)
		}
		key = crypto.DeriveKey(password, salt)
	}

	mf := manifest.Manifest{
		FileName: filePath,
		Salt:     hex.EncodeToString(salt),
	}

	buffer := make([]byte, ChunkSize-4) // -4 to leave room for padding metadata
	chunkIndex := 0

	for {
		n, readErr := file.Read(buffer)
		if n > 0 {
			chunkData := buffer[:n]
			ciphertext, encErr := crypto.EncryptChunk(key, chunkData)
			if encErr != nil {
				return encErr
			}

			hash := sha256.Sum256(ciphertext)
			chunkHash := hex.EncodeToString(hash[:])

			// Replication: Upload to min(3, len(nodes))
			replicationFactor := 3
			if len(nodes) < 3 {
				replicationFactor = len(nodes)
			}

			successCount := 0
			for i := 0; i < len(nodes) && successCount < replicationFactor; i++ {
				nodeURL := nodes[i]
				url := fmt.Sprintf("%s/chunk/%s", nodeURL, chunkHash)
				req, reqErr := http.NewRequest(http.MethodPut, url, bytes.NewReader(ciphertext))
				if reqErr != nil {
					continue
				}
				req.Header.Set("Content-Type", "application/octet-stream")
				resp, doErr := http.DefaultClient.Do(req)
				if doErr != nil {
					continue
				}
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					successCount++
				}
			}

			if successCount == 0 {
				return fmt.Errorf("failed to upload chunk %s to any node", chunkHash)
			}

			mf.Chunks = append(mf.Chunks, chunkHash)
			chunkIndex++
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}

	return manifest.SaveManifest(filePath+".manifest", mf)
}
