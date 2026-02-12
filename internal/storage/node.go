package storage

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"decentravault/internal/discovery"
)

func StartNode(port string) {
	dataDir := fmt.Sprintf("./data-%s", port)
	os.MkdirAll(dataDir, 0700)

	// Announce this node on the LAN for auto-discovery
	discovery.StartAnnouncer(port)

	mux := http.NewServeMux()
	mux.HandleFunc("/chunk/", makeHandler(dataDir))

	addr := ":" + port
	fmt.Printf("Node running on %s (storage: %s)\n", addr, dataDir)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start node: %v\n", err)
		os.Exit(1)
	}
}

func makeHandler(dataDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hash := filepath.Base(r.URL.Path)
		path := filepath.Join(dataDir, hash)

		switch r.Method {
		case "PUT":
			data, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "Failed to read request body", http.StatusBadRequest)
				return
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				http.Error(w, "Failed to store chunk", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
		case "GET":
			file, err := os.Open(path)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			defer file.Close()
			io.Copy(w, file)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}
