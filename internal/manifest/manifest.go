package manifest

import (
	"encoding/json"
	"os"
)

type Manifest struct {
	FileName string   `json:"file_name"`
	Salt     string   `json:"salt"`
	Chunks   []string `json:"chunks"`
}

func SaveManifest(path string, m Manifest) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func LoadManifest(path string) (Manifest, error) {
	var m Manifest
	data, err := os.ReadFile(path)
	if err != nil {
		return m, err
	}
	err = json.Unmarshal(data, &m)
	return m, err
}
