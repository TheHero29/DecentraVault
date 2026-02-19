package client

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"decentravault/internal/crypto"
	"decentravault/internal/manifest"
)

func DownloadFile(manifestPath, password, mnemonic string, nodes []string) error {
	mf, err := manifest.LoadManifest(manifestPath)
	if err != nil {
		return err
	}

	// Always derive output path from the original filename in the manifest
	outPath := "recovered_" + filepath.Base(mf.FileName)

	var key []byte
	if mnemonic != "" {
		key, err = crypto.DeriveKeyFromMnemonic(mnemonic)
		if err != nil {
			return fmt.Errorf("mnemonic error: %v", err)
		}
	} else {
		saltBytes, _ := hex.DecodeString(mf.Salt)
		key = crypto.DeriveKey(password, saltBytes)
	}

	outFile, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	for _, chunkHash := range mf.Chunks {
		var ciphertext []byte

		// Attempt to download from available nodes (Fallback/High-Availability)
		for _, nodeURL := range nodes {
			url := fmt.Sprintf("%s/chunk/%s", nodeURL, chunkHash)
			resp, err := http.Get(url)
			if err != nil || resp.StatusCode != http.StatusOK {
				if resp != nil {
					resp.Body.Close()
				}
				continue
			}

			ciphertext, err = io.ReadAll(resp.Body)
			resp.Body.Close()
			if err == nil {
				break // Successfully fetched
			}
		}

		if ciphertext == nil {
			return fmt.Errorf("failed to retrieve chunk %s from all nodes", chunkHash)
		}

		hash := sha256.Sum256(ciphertext)
		if hex.EncodeToString(hash[:]) != chunkHash {
			return fmt.Errorf("integrity check failed for chunk %s", chunkHash)
		}

		plaintext, err := crypto.DecryptChunk(key, ciphertext)
		if err != nil {
			return fmt.Errorf("failed to decrypt chunk: %v", err)
		}

		if _, err := outFile.Write(plaintext); err != nil {
			return fmt.Errorf("failed to write output: %v", err)
		}
	}

	return nil
}
